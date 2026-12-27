// Package identity owns accounts: sign-up, sign-in, sessions, and the emailed
// links that verify an address or reset a password.
package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MyXtreme/MyX/services/core/internal/identity/identitydb"
	mailer "github.com/MyXtreme/MyX/services/core/internal/platform/mail"
)

const (
	sessionTTL     = 30 * 24 * time.Hour
	verifyEmailTTL = 24 * time.Hour
	resetTTL       = time.Hour
	backgroundTTL  = 30 * time.Second

	purposeVerify = "verify-email"
	purposeReset  = "reset-password"

	maxEmailBytes    = 254
	maxNameRunes     = 40
	minPasswordRunes = 10
	// Argon2 takes any length; the cap only stops absurd input.
	maxPasswordRunes = 128

	uniqueViolation = "23505"
)

// What can go wrong for reasons the user can act on.
var (
	ErrInvalidEmail       = errors.New("not a valid email address")
	ErrInvalidName        = fmt.Errorf("a name has 1 to %d printable characters", maxNameRunes)
	ErrInvalidPassword    = fmt.Errorf("a password has %d to %d characters", minPasswordRunes, maxPasswordRunes)
	ErrEmailTaken         = errors.New("this email already has an account")
	ErrInvalidCredentials = errors.New("wrong email or password")
	ErrInvalidToken       = errors.New("this link is invalid or has expired")
	ErrUnauthenticated    = errors.New("not signed in")
)

// User is an account as the rest of the server sees it.
type User struct {
	ID            pgtype.UUID
	Email         string
	Name          string
	EmailVerified bool
}

// Service holds the account rules. HTTP lives in Handler.
type Service struct {
	pool   *pgxpool.Pool
	db     *identitydb.Queries
	hasher *hasher
	mail   mailer.Sender
	appURL string

	background sync.WaitGroup
}

// NewService builds the service; links in its emails point to appURL.
func NewService(pool *pgxpool.Pool, sender mailer.Sender, appURL string) *Service {
	return &Service{pool: pool, db: identitydb.New(pool), hasher: newHasher(), mail: sender, appURL: appURL}
}

// Wait blocks until the emails being sent are done. Call it at shutdown,
// after the last request.
func (s *Service) Wait() { s.background.Wait() }

// SignUp creates an account and signs it in. It returns the session token.
func (s *Service) SignUp(ctx context.Context, email, name, password string) (User, string, error) {
	name = strings.TrimSpace(name)
	if err := errors.Join(checkEmail(email), checkName(name), checkPassword(password)); err != nil {
		return User{}, "", err
	}
	hash, err := s.hasher.hash(ctx, password)
	if err != nil {
		return User{}, "", err
	}

	var user User
	var session, verify string
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		db := s.db.WithTx(tx)
		row, err := db.CreateUser(ctx, identitydb.CreateUserParams{Email: email, Name: name, PasswordHash: hash})
		if err != nil {
			if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == uniqueViolation {
				return ErrEmailTaken
			}
			return err
		}
		user = User{ID: row.ID, Email: row.Email, Name: row.Name}
		if session, err = createSession(ctx, db, user.ID); err != nil {
			return err
		}
		verify, err = createEmailToken(ctx, db, user.ID, purposeVerify, verifyEmailTTL)
		return err
	})
	if err != nil {
		return User{}, "", err
	}
	s.inBackground("verification email", func(ctx context.Context) error {
		return s.mail.Send(ctx, s.verifyMessage(user.Email, verify))
	})
	return user, session, nil
}

// SignIn checks the password and starts a session. It gives the same answer,
// in the same time, for an unknown email and a wrong password.
func (s *Service) SignIn(ctx context.Context, email, password string) (User, string, error) {
	row, err := s.db.GetUserByEmail(ctx, email)
	found := err == nil
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return User{}, "", err
	}
	hash := s.hasher.dummy
	if found {
		hash = row.PasswordHash
	}
	match, err := s.hasher.verify(ctx, password, hash)
	if err != nil {
		return User{}, "", err
	}
	if !found || !match {
		return User{}, "", ErrInvalidCredentials
	}

	if err := s.db.DeleteExpiredUserSessions(ctx, row.ID); err != nil {
		return User{}, "", err
	}
	session, err := createSession(ctx, s.db, row.ID)
	if err != nil {
		return User{}, "", err
	}
	// Sign-in is the only time the plain password is here to hash again. The
	// user is signed in either way: on failure the next sign-in retries.
	if needsUpgrade(row.PasswordHash) {
		if err := s.upgradeHash(ctx, row.ID, password, row.PasswordHash); err != nil {
			slog.WarnContext(ctx, "upgrade password hash", "err", err)
		}
	}
	return User{ID: row.ID, Email: row.Email, Name: row.Name, EmailVerified: row.EmailVerifiedAt.Valid}, session, nil
}

// upgradeHash replaces old with a hash made with today's settings. If the
// password changed since old was read, it does nothing.
func (s *Service) upgradeHash(ctx context.Context, userID pgtype.UUID, password, old string) error {
	hash, err := s.hasher.hash(ctx, password)
	if err != nil {
		return err
	}
	return s.db.UpgradePasswordHash(ctx, identitydb.UpgradePasswordHashParams{ID: userID, NewHash: hash, OldHash: old})
}

// SignOut ends the session. An unknown token is fine: it is signed out.
func (s *Service) SignOut(ctx context.Context, session string) error {
	return s.db.DeleteSession(ctx, hashToken(session))
}

// UserBySession returns the session's user, or ErrUnauthenticated.
func (s *Service) UserBySession(ctx context.Context, session string) (User, error) {
	row, err := s.db.GetSessionUser(ctx, hashToken(session))
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrUnauthenticated
	}
	if err != nil {
		return User{}, err
	}
	return User{ID: row.ID, Email: row.Email, Name: row.Name, EmailVerified: row.EmailVerifiedAt.Valid}, nil
}

// SendVerification emails a new verification link, which replaces older ones.
func (s *Service) SendVerification(ctx context.Context, user User) error {
	if user.EmailVerified {
		return nil
	}
	token, err := s.replaceEmailToken(ctx, user.ID, purposeVerify, verifyEmailTTL)
	if err != nil {
		return err
	}
	s.inBackground("verification email", func(ctx context.Context) error {
		return s.mail.Send(ctx, s.verifyMessage(user.Email, token))
	})
	return nil
}

// VerifyEmail redeems a verification link.
func (s *Service) VerifyEmail(ctx context.Context, token string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		db := s.db.WithTx(tx)
		userID, err := consumeEmailToken(ctx, db, token, purposeVerify)
		if err != nil {
			return err
		}
		return db.MarkEmailVerified(ctx, userID)
	})
}

// RequestPasswordReset emails a reset link if the account exists. All of it
// runs in the background, so neither the answer nor its timing tells whether
// it does.
func (s *Service) RequestPasswordReset(email string) {
	s.inBackground("password reset email", func(ctx context.Context) error {
		user, err := s.db.GetUserByEmail(ctx, email)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		token, err := s.replaceEmailToken(ctx, user.ID, purposeReset, resetTTL)
		if err != nil {
			return err
		}
		return s.mail.Send(ctx, mailer.Message{
			To:      user.Email,
			Subject: "Reset your MyX password",
			Body: "Open this link to choose a new password. It works once, for one hour:\n\n" +
				s.link(purposeReset, token) + "\n\nIf you did not ask for it, ignore this email.",
		})
	})
}

// ResetPassword redeems a reset link: it sets the password and ends every
// session, so whoever knew the old one is out. The link also proves the
// address belongs to the user.
func (s *Service) ResetPassword(ctx context.Context, token, password string) error {
	if err := checkPassword(password); err != nil {
		return err
	}
	hash, err := s.hasher.hash(ctx, password)
	if err != nil {
		return err
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		db := s.db.WithTx(tx)
		userID, err := consumeEmailToken(ctx, db, token, purposeReset)
		if err != nil {
			return err
		}
		if err := db.SetPasswordHash(ctx, identitydb.SetPasswordHashParams{ID: userID, PasswordHash: hash}); err != nil {
			return err
		}
		if err := db.MarkEmailVerified(ctx, userID); err != nil {
			return err
		}
		return db.DeleteUserSessions(ctx, userID)
	})
}

// inBackground runs work that outlives the request. Phase 5 moves it to the
// outbox, which also retries; until then a failure is only logged.
func (s *Service) inBackground(what string, work func(context.Context) error) {
	s.background.Go(func() {
		ctx, cancel := context.WithTimeout(context.Background(), backgroundTTL)
		defer cancel()
		if err := work(ctx); err != nil {
			slog.Error(what, "err", err)
		}
	})
}

func (s *Service) verifyMessage(to, token string) mailer.Message {
	return mailer.Message{
		To:      to,
		Subject: "Confirm your MyX email",
		Body: "Open this link to confirm your email. It works once, for 24 hours:\n\n" +
			s.link(purposeVerify, token) + "\n\nIf you did not create a MyX account, ignore this email.",
	}
}

// link puts the token in the URL fragment, which browsers send to no server,
// so it stays out of access logs and Referer headers.
func (s *Service) link(purpose, token string) string {
	return s.appURL + "/#" + purpose + "=" + token
}

func (s *Service) replaceEmailToken(ctx context.Context, userID pgtype.UUID, purpose string, ttl time.Duration) (token string, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		db := s.db.WithTx(tx)
		if err := db.DeleteEmailTokens(ctx, identitydb.DeleteEmailTokensParams{UserID: userID, Purpose: purpose}); err != nil {
			return err
		}
		token, err = createEmailToken(ctx, db, userID, purpose, ttl)
		return err
	})
	return token, err
}

func createSession(ctx context.Context, db *identitydb.Queries, userID pgtype.UUID) (string, error) {
	token := rand.Text()
	return token, db.CreateSession(ctx, identitydb.CreateSessionParams{
		TokenHash: hashToken(token), UserID: userID, ExpiresAt: expiresIn(sessionTTL),
	})
}

func createEmailToken(ctx context.Context, db *identitydb.Queries, userID pgtype.UUID, purpose string, ttl time.Duration) (string, error) {
	token := rand.Text()
	return token, db.CreateEmailToken(ctx, identitydb.CreateEmailTokenParams{
		TokenHash: hashToken(token), UserID: userID, Purpose: purpose, ExpiresAt: expiresIn(ttl),
	})
}

// consumeEmailToken deletes the token as it reads it, so it works only once
// even when two requests race.
func consumeEmailToken(ctx context.Context, db *identitydb.Queries, token, purpose string) (pgtype.UUID, error) {
	userID, err := db.ConsumeEmailToken(ctx, identitydb.ConsumeEmailTokenParams{TokenHash: hashToken(token), Purpose: purpose})
	if errors.Is(err, pgx.ErrNoRows) {
		return userID, ErrInvalidToken
	}
	return userID, err
}

// hashToken is what the database keeps. A fast hash is enough here: tokens
// are 130 random bits, so unlike passwords they cannot be guessed.
func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

func expiresIn(ttl time.Duration) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: time.Now().Add(ttl), Valid: true}
}

// checkEmail accepts a bare ASCII address. ASCII keeps lower-casing the same
// in Go and Postgres, so an account has one rate-limit key.
func checkEmail(email string) error {
	for _, c := range []byte(email) {
		if c <= ' ' || c > '~' {
			return ErrInvalidEmail
		}
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email || len(email) > maxEmailBytes {
		return ErrInvalidEmail
	}
	return nil
}

func checkName(name string) error {
	if n := utf8.RuneCountInString(name); n < 1 || n > maxNameRunes {
		return ErrInvalidName
	}
	// IsPrint leaves out control characters and the invisible ones that
	// reorder or hide text.
	if strings.ContainsFunc(name, func(r rune) bool { return !unicode.IsPrint(r) }) {
		return ErrInvalidName
	}
	return nil
}

func checkPassword(password string) error {
	if n := utf8.RuneCountInString(password); n < minPasswordRunes || n > maxPasswordRunes {
		return ErrInvalidPassword
	}
	return nil
}
