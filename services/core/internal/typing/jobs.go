package typing

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/MyXtreme/MyX/services/core/internal/platform/jobs"
	"github.com/MyXtreme/MyX/services/core/internal/typing/typingdb"
)

// recountDay brings a user's daily_progress up to date after a run.
type recountDay struct {
	UserID pgtype.UUID `json:"userId"`
	Day    string      `json:"day"` // in UTC, as 2027-01-01
}

func (recountDay) Kind() string { return "typing.recount_day" }

type ticketCleanup struct{}

func (ticketCleanup) Kind() string { return "typing.ticket_cleanup" }

// AddWorkers registers what runs the module's jobs.
func (s *Service) AddWorkers(workers *river.Workers) {
	river.AddWorker(workers, river.WorkFunc(func(ctx context.Context, job *river.Job[recountDay]) error {
		return s.recount(ctx, job.Args)
	}))
	river.AddWorker(workers, river.WorkFunc(func(ctx context.Context, _ *river.Job[ticketCleanup]) error {
		_, err := s.db.DeleteExpiredTickets(ctx)
		return err
	}))
}

// PeriodicJobs clears out the tickets nobody used.
func (s *Service) PeriodicJobs() []*river.PeriodicJob {
	return []*river.PeriodicJob{jobs.Every(time.Hour, ticketCleanup{})}
}

func (s *Service) recount(ctx context.Context, job recountDay) error {
	var day pgtype.Date
	if err := day.Scan(job.Day); err != nil {
		return river.JobCancel(err)
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		db := s.db.WithTx(tx)
		if err := db.LockDailyProgress(ctx, typingdb.LockDailyProgressParams{UserID: job.UserID, Day: day}); err != nil {
			return err
		}
		return db.RecountDailyProgress(ctx, typingdb.RecountDailyProgressParams{UserID: job.UserID, Day: day})
	})
}
