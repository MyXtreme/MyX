// Package jobs is the queue for work that outlives a request. It is River,
// whose jobs are rows in Postgres. A job added in the transaction that made it
// necessary exists exactly when the change does, so River's table is also our
// transactional outbox (docs/BACKEND.md §2.3).
//
// A job can run twice: a worker that dies after the work but before saying so
// leaves it to another. Every worker has to survive that.
package jobs

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
)

const (
	schema = "platform"

	maxWorkers = 10
	// How long running jobs get to finish at shutdown; less than hosts wait
	// before they kill the process.
	softStop = 10 * time.Second
)

// Queue takes jobs. Use InsertTx whenever the job follows from a change.
type Queue interface {
	Insert(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error)
	InsertTx(ctx context.Context, tx pgx.Tx, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error)
}

// Module is a part of the server with work of its own to do.
type Module interface {
	// AddWorkers registers what runs the module's jobs.
	AddWorkers(workers *river.Workers)
	// PeriodicJobs are the jobs that nothing but the clock starts.
	PeriodicJobs() []*river.PeriodicJob
}

// NewQueue returns a queue that only takes jobs. Another client, in this
// process or not, runs them.
func NewQueue(pool *pgxpool.Pool) (Queue, error) {
	return river.NewClient(riverpgxv5.New(pool), &river.Config{Schema: schema, Logger: slog.Default()})
}

// Runner runs jobs. Cancel the context given to Start to stop it, then wait
// for Stopped.
type Runner = river.Client[pgx.Tx]

// NewRunner returns the client that runs the modules' jobs. Any number of
// processes can have one: each job goes to one of them, and the periodic jobs
// are started by whichever is the leader.
func NewRunner(pool *pgxpool.Pool, modules ...Module) (*Runner, error) {
	return newRunner(pool, river.Config{Logger: slog.Default(), SoftStopTimeout: softStop}, modules)
}

// NewTestRunner is a runner for tests: it picks up jobs at once, without the
// extra connection a listener takes, and leaves out the periodic ones.
func NewTestRunner(pool *pgxpool.Pool, modules ...Module) (*Runner, error) {
	return newRunner(pool, river.Config{
		Logger:            slog.New(slog.DiscardHandler),
		FetchCooldown:     5 * time.Millisecond,
		FetchPollInterval: 20 * time.Millisecond,
		PollOnly:          true,
		TestOnly:          true,
	}, modules)
}

func newRunner(pool *pgxpool.Pool, config river.Config, modules []Module) (*Runner, error) {
	config.Schema = schema
	config.Queues = map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: maxWorkers}}
	config.Workers = river.NewWorkers()
	for _, module := range modules {
		module.AddWorkers(config.Workers)
		if !config.TestOnly {
			config.PeriodicJobs = append(config.PeriodicJobs, module.PeriodicJobs()...)
		}
	}
	return river.NewClient(riverpgxv5.New(pool), &config)
}

// Every starts a job at each interval, and once when a leader takes over: a
// process that sleeps when idle may never see a full interval.
func Every(interval time.Duration, args river.JobArgs) *river.PeriodicJob {
	return river.NewPeriodicJob(
		river.PeriodicInterval(interval),
		func() (river.JobArgs, *river.InsertOpts) { return args, nil },
		&river.PeriodicJobOpts{RunOnStart: true},
	)
}
