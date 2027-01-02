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
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MyXtreme/MyX/services/core/internal/identity/identitydb"
	"github.com/MyXtreme/MyX/services/core/internal/platform/jobs"
	mailer "github.com/MyXtreme/MyX/services/core/internal/platform/mail"
)

const (
	sessionTTL     = 30 * 24 * time.Hour
	verifyEmailTTL = 24 * time.Hour
	resetTTL       = time.Hour

	purposeVerify = "verify-email"
	purposeReset  = "reset-password"

	maxEmailBytes    = 254
	maxNameRunes     = 40
	minPasswordRunes = 10
	// Argon2 takes any length; the cap only stops absurd input.
	maxPasswordRunes = 128

	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
	// usernameIndex is the index that refuses a username someone has.
	usernameIndex = "users_username_lower_key"
)

// What can go wrong for reasons the user can act on.
var (
	ErrInvalidEmail       = errors.New("not a valid email address")
	ErrInvalidUsername    = errors.New("a username has 3 to 20 letters, digits or underscores")
	ErrInvalidName        = fmt.Errorf("a name has at most %d printable characters", maxNameRunes)
	ErrInvalidPassword    = fmt.Errorf("a password has %d to %d characters", minPasswordRunes, maxPasswordRunes)
	ErrEmailTaken         = errors.New("this email already has an account")
	ErrUsernameTaken      = errors.New("this username is taken")
	ErrInvalidCredentials = errors.New("wrong email or password")
	ErrWrongPassword      = errors.New("wrong password")
	ErrInvalidToken       = errors.New("this link is invalid or has expired")
	ErrUnauthenticated    = errors.New("not signed in")
)

// User is an account as the rest of the server sees it.
type User struct {
	ID            pgtype.UUID
	Username      string // the only name others see
	Name          string // for the user alone; empty when they gave none
	Email         string
	EmailVerified bool
}

// Service holds the account rules. HTTP lives in Handler.
type Service struct {
	pool   *pgxpool.Pool
	db     *identitydb.Queries
	queue  jobs.Queue
	hasher *hasher
	mail   mailer.Sender
	appURL string
}

// NewService builds the service. Its emails are jobs on the queue; the links in
// them point to appURL.
func NewService(pool *pgxpool.Pool, queue jobs.Queue, sender mailer.Sender, appURL string) *Service {
	return &Service{pool: pool, db: identitydb.New(pool), queue: queue, hasher: newHasher(), mail: sender, appURL: appURL}
}

// SignUp creates an account and signs it in. It returns the session token.
func (s *Service) SignUp(ctx context.Context, email, username, password string) (User, string, error) {
	if err := errors.Join(checkEmail(email), checkUsername(username), checkPassword(password)); err != nil {
		return User{}, "", err
	}
	hash, err := s.hasher.hash(ctx, password)
	if err != nil {
		return User{}, "", err
	}

	var user User
	var session string
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		db := s.db.WithTx(tx)
		id, err := db.CreateUser(ctx, identitydb.CreateUserParams{Email: email, Username: username, PasswordHash: hash})
		if err != nil {
			return takenError(err)
		}
		user = User{ID: id, Username: username, Email: email}
		if session, err = createSession(ctx, db, user.ID); err != nil {
			return err
		}
		_, err = s.queue.InsertTx(ctx, tx, verificationEmail{UserID: user.ID}, nil)
		return err
	})
	if err != nil {
		return User{}, "", err
	}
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
	return User{
		ID: row.ID, Username: row.Username, Name: row.Name, Email: row.Email, EmailVerified: row.EmailVerifiedAt.Valid,
	}, session, nil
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
	return User{
		ID: row.ID, Username: row.Username, Name: row.Name, Email: row.Email, EmailVerified: row.EmailVerifiedAt.Valid,
	}, nil
}

// Rename sets the user's username and name, and returns the user with them.
func (s *Service) Rename(ctx context.Context, user User, username, name string) (User, error) {
	name = strings.TrimSpace(name)
	// The username they have may have been reserved since, or given to them.
	if username != user.Username {
		if err := checkUsername(username); err != nil {
			return User{}, err
		}
	}
	if err := checkName(name); err != nil {
		return User{}, err
	}
	err := s.db.RenameUser(ctx, identitydb.RenameUserParams{ID: user.ID, Username: username, Name: name})
	if err != nil {
		return User{}, takenError(err)
	}
	user.Username, user.Name = username, name
	return user, nil
}

// Delete removes the account and everything stored about it, for good. It asks
// for the password: a session alone could be a computer left unlocked.
func (s *Service) Delete(ctx context.Context, user User, password string) error {
	row, err := s.db.GetUserByEmail(ctx, user.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrUnauthenticated // deleted a moment ago, from elsewhere
	}
	if err != nil {
		return err
	}
	match, err := s.hasher.verify(ctx, password, row.PasswordHash)
	if err != nil {
		return err
	}
	if !match {
		return ErrWrongPassword
	}
	return s.db.DeleteUser(ctx, user.ID)
}

// SendVerification emails a new verification link, which replaces older ones.
func (s *Service) SendVerification(ctx context.Context, user User) error {
	if user.EmailVerified {
		return nil
	}
	_, err := s.queue.Insert(ctx, verificationEmail{UserID: user.ID}, nil)
	return err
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

// RequestPasswordReset emails a reset link if the account exists. Only the job
// looks it up, so neither the answer nor its timing tells whether it does.
func (s *Service) RequestPasswordReset(ctx context.Context, email string) error {
	_, err := s.queue.Insert(ctx, resetEmail{Email: email}, nil)
	return err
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

// Usernames returns the usernames of the users that exist, by id.
func (s *Service) Usernames(ctx context.Context, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
	rows, err := s.db.GetUsernames(ctx, ids)
	if err != nil {
		return nil, err
	}
	usernames := make(map[pgtype.UUID]string, len(rows))
	for _, row := range rows {
		usernames[row.ID] = row.Username
	}
	return usernames, nil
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

// IsGone reports whether a row could not be stored because its user has been
// deleted meanwhile.
func IsGone(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pgErr.Code == foreignKeyViolation && strings.HasSuffix(pgErr.ConstraintName, "_user_id_fkey")
}

// takenError says what is taken when a unique index refused the query, and
// returns any other error as it is.
func takenError(err error) error {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	switch {
	case !ok || pgErr.Code != uniqueViolation:
		return err
	case pgErr.ConstraintName == usernameIndex:
		return ErrUsernameTaken
	default:
		return ErrEmailTaken
	}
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
	if utf8.RuneCountInString(name) > maxNameRunes {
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
