// Package leaderboard ranks users by the speed of their best run, per board
// and period. What a board is, is up to the module that submits to it.
//
// Postgres keeps every entry; Redis keeps only the order, as one sorted set
// per board and period, because finding a rank there takes no scan. A set that
// is missing is rebuilt by whoever reads it next, so losing Redis loses
// nothing.
package leaderboard

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/riverqueue/river"

	"github.com/MyXtreme/MyX/services/core/internal/leaderboard/leaderboarddb"
	"github.com/MyXtreme/MyX/services/core/internal/platform/jobs"
)

const (
	// topSize is how many entries a board shows.
	topSize = 50
	// keepDays is how long the entries of an ended day or week stay.
	keepDays = 14

	foreignKeyViolation = "23503"
)

// Run is a ranked run, and also the job that puts it on the boards.
type Run struct {
	Board    string      `json:"board"`
	UserID   pgtype.UUID `json:"userId"`
	RunID    pgtype.UUID `json:"runId"`
	WPM      float64     `json:"wpm"`
	Accuracy float64     `json:"accuracy"`
	// When the server took the run: a client's clock could pick its day.
	At time.Time `json:"at"`
}

// Kind names the job.
func (Run) Kind() string { return "leaderboard.run" }

type cleanup struct{}

func (cleanup) Kind() string { return "leaderboard.cleanup" }

// Entry is a user's place on a board.
type Entry struct {
	Rank     int     `json:"rank"` // from 1
	Username string  `json:"username"`
	WPM      float64 `json:"wpm"`
	Accuracy float64 `json:"accuracy"`
}

// Standings is a board as one user sees it.
type Standings struct {
	Entries []Entry `json:"entries"` // the best, in order
	You     *Entry  `json:"you"`     // null until the user is on the board
	Players int     `json:"players"`
}

// Accounts finds the usernames of users; identity does.
type Accounts interface {
	Usernames(ctx context.Context, ids []pgtype.UUID) (map[pgtype.UUID]string, error)
}

// Service keeps and reads the boards.
type Service struct {
	pool     *pgxpool.Pool
	db       *leaderboarddb.Queries
	queue    jobs.Queue
	accounts Accounts
	order    order
}

// NewService builds the service. Its keys in Redis start with prefix.
func NewService(pool *pgxpool.Pool, queue jobs.Queue, client *redis.Client, prefix string, accounts Accounts) *Service {
	return &Service{
		pool: pool, db: leaderboarddb.New(pool), queue: queue, accounts: accounts,
		order: order{redis: client, prefix: prefix + "leaderboard:"},
	}
}

// Submit puts a run on its boards soon after tx commits, and never if it
// doesn't.
func (s *Service) Submit(ctx context.Context, tx pgx.Tx, run Run) error {
	_, err := s.queue.InsertTx(ctx, tx, run, nil)
	return err
}

// AddWorkers registers what runs the module's jobs.
func (s *Service) AddWorkers(workers *river.Workers) {
	river.AddWorker(workers, river.WorkFunc(func(ctx context.Context, job *river.Job[Run]) error {
		return s.enter(ctx, job.Args)
	}))
	river.AddWorker(workers, river.WorkFunc(func(ctx context.Context, _ *river.Job[cleanup]) error {
		_, err := s.db.DeleteEndedEntries(ctx, keepDays)
		return err
	}))
}

// PeriodicJobs drops the entries of days and weeks long over.
func (s *Service) PeriodicJobs() []*river.PeriodicJob {
	return []*river.PeriodicJob{jobs.Every(24*time.Hour, cleanup{})}
}

// enter records a run in every period. Postgres goes first: an entry missing
// from Redis is found again, one missing from Postgres is not. Doing it twice
// changes nothing, as both only ever raise a user's speed.
func (s *Service) enter(ctx context.Context, run Run) error {
	// Compared as shown, to the hundredth, so a tie on screen is a tie.
	run.WPM = math.Round(run.WPM*100) / 100
	// What Postgres keeps of a time.
	run.At = run.At.Truncate(time.Microsecond)

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		db := s.db.WithTx(tx)
		for _, period := range Periods {
			span := period.spanAt(run.At)
			if err := db.RaiseEntry(ctx, leaderboarddb.RaiseEntryParams{
				Board:      run.Board,
				Period:     span.key,
				UserID:     run.UserID,
				Wpm:        run.WPM,
				Accuracy:   run.Accuracy,
				RunID:      run.RunID,
				AchievedAt: pgtype.Timestamptz{Time: run.At, Valid: true},
				EndsAt:     pgtype.Timestamptz{Time: span.ends, Valid: !span.ends.IsZero()},
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && pgErr.Code == foreignKeyViolation {
		return river.JobCancel(err) // the account is gone, and trying again won't help
	}
	if err != nil {
		return err
	}
	for _, period := range Periods {
		if err := s.order.raise(ctx, run.Board, period.spanAt(run.At).key, scored{run.UserID, run.WPM, run.At}); err != nil {
			return err
		}
	}
	return nil
}

// Standings returns the board's current day, week or all time.
func (s *Service) Standings(ctx context.Context, board string, period Period, userID pgtype.UUID) (Standings, error) {
	key := period.spanAt(time.Now()).key
	top, err := s.order.read(ctx, board, key, userID)
	if errors.Is(err, errIncomplete) {
		if err := s.rebuild(ctx, board, key); err != nil {
			return Standings{}, err
		}
		top, err = s.order.read(ctx, board, key, userID)
	}
	if err != nil {
		return Standings{}, err
	}
	return s.describe(ctx, board, key, userID, top)
}

// rebuild fills the sorted set from Postgres. A run entered meanwhile isn't
// lost: it reached Postgres before this read, or reaches Redis on its own.
func (s *Service) rebuild(ctx context.Context, board, period string) error {
	rows, err := s.db.ListScores(ctx, leaderboarddb.ListScoresParams{Board: board, Period: period})
	if err != nil {
		return err
	}
	scores := make([]scored, len(rows))
	for i, row := range rows {
		scores[i] = scored{row.UserID, row.Wpm, row.AchievedAt.Time}
	}
	return s.order.complete(ctx, board, period, scores)
}

// describe adds what the order leaves out: usernames and results.
func (s *Service) describe(ctx context.Context, board, period string, userID pgtype.UUID, top ranking) (Standings, error) {
	standings := Standings{Entries: []Entry{}, Players: top.players}
	ids := top.users
	if top.rank > 0 {
		ids = append(ids[:len(ids):len(ids)], userID)
	}
	if len(ids) == 0 {
		return standings, nil
	}
	usernames, err := s.accounts.Usernames(ctx, ids)
	if err != nil {
		return Standings{}, err
	}
	rows, err := s.db.GetEntries(ctx, leaderboarddb.GetEntriesParams{Board: board, Period: period, UserIds: ids})
	if err != nil {
		return Standings{}, err
	}
	results := make(map[pgtype.UUID]Entry, len(rows))
	for _, row := range rows {
		results[row.UserID] = Entry{Username: usernames[row.UserID], WPM: row.Wpm, Accuracy: row.Accuracy}
	}
	for i, id := range top.users {
		// A user deleted since the set was built is still in it.
		if entry, ok := results[id]; ok {
			entry.Rank = i + 1
			standings.Entries = append(standings.Entries, entry)
		}
	}
	if you, ok := results[userID]; ok && top.rank > 0 {
		you.Rank = top.rank
		standings.You = &you
	}
	return standings, nil
}
