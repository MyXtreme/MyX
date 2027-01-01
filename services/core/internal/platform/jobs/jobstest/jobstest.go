// Package jobstest runs jobs in integration tests.
package jobstest

import (
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MyXtreme/MyX/services/core/internal/platform/jobs"
)

// Queue returns a queue on the test's database.
func Queue(t *testing.T, pool *pgxpool.Pool) jobs.Queue {
	t.Helper()
	queue, err := jobs.NewQueue(pool)
	if err != nil {
		t.Fatal(err)
	}
	return queue
}

// Run runs the modules' jobs until the test ends.
func Run(t *testing.T, pool *pgxpool.Pool, modules ...jobs.Module) {
	t.Helper()
	runner, err := jobs.NewTestRunner(pool, modules...)
	if err != nil {
		t.Fatal(err)
	}
	// The test's context ends just before its cleanups run, which stops it.
	if err := runner.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { <-runner.Stopped() })
}

// Wait returns once every job so far is done. A job that fails, which a test
// run would only retry much later, fails the test.
func Wait(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		var waiting int
		var failure *string
		if err := pool.QueryRow(t.Context(), `
			SELECT count(*) FILTER (WHERE finalized_at IS NULL),
			       max(kind || ': ' || (errors[1] ->> 'error')) FILTER (WHERE state IN ('retryable', 'discarded'))
			FROM platform.river_job`).Scan(&waiting, &failure); err != nil {
			t.Fatal(err)
		}
		if failure != nil {
			t.Fatalf("job failed: %s", *failure)
		}
		if waiting == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d jobs still waiting", waiting)
		}
		time.Sleep(5 * time.Millisecond)
	}
}
