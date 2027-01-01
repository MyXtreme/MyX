package identity

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	mailer "github.com/MyXtreme/MyX/services/core/internal/platform/mail"
)

// emailAttempts spreads over about an hour. After that nobody waits for the
// email any more, and can ask for another.
const emailAttempts = 8

// The links in our emails are secrets, so a job only says which email to send:
// its token is made when the email is, and no job holds one.

// verificationEmail asks the user to confirm their address.
type verificationEmail struct {
	UserID pgtype.UUID `json:"userId"`
}

func (verificationEmail) Kind() string { return "identity.verification_email" }

func (verificationEmail) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: emailAttempts}
}

// resetEmail sends a reset link, if there is such an account.
type resetEmail struct {
	Email string `json:"email"`
}

func (resetEmail) Kind() string { return "identity.reset_email" }

func (resetEmail) InsertOpts() river.InsertOpts {
	return river.InsertOpts{MaxAttempts: emailAttempts}
}

// AddWorkers registers what sends the emails.
func (s *Service) AddWorkers(workers *river.Workers) {
	river.AddWorker(workers, river.WorkFunc(func(ctx context.Context, job *river.Job[verificationEmail]) error {
		return s.sendVerification(ctx, job.Args.UserID)
	}))
	river.AddWorker(workers, river.WorkFunc(func(ctx context.Context, job *river.Job[resetEmail]) error {
		return s.sendReset(ctx, job.Args.Email)
	}))
}

// PeriodicJobs is none: every email follows from a request.
func (s *Service) PeriodicJobs() []*river.PeriodicJob { return nil }

func (s *Service) sendVerification(ctx context.Context, userID pgtype.UUID) error {
	user, err := s.db.GetUser(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil // the account was deleted meanwhile
	}
	if err != nil || user.EmailVerifiedAt.Valid {
		return err
	}
	token, err := s.replaceEmailToken(ctx, user.ID, purposeVerify, verifyEmailTTL)
	if err != nil {
		return err
	}
	return s.mail.Send(ctx, mailer.Message{
		To:      user.Email,
		Subject: "Confirm your MyX email",
		Body: "Open this link to confirm your email. It works once, for 24 hours:\n\n" +
			s.link(purposeVerify, token) + "\n\nIf you did not create a MyX account, ignore this email.",
	})
}

func (s *Service) sendReset(ctx context.Context, email string) error {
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
}

// link puts the token in the URL fragment, which browsers send to no server,
// so it stays out of access logs and Referer headers.
func (s *Service) link(purpose, token string) string {
	return s.appURL + "/#" + purpose + "=" + token
}
