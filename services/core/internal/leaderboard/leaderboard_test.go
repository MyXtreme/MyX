package leaderboard

import (
	"context"
	"fmt"
	"math/rand/v2"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MyXtreme/MyX/services/core/internal/platform/dbtest"
	"github.com/MyXtreme/MyX/services/core/internal/platform/jobs/jobstest"
	"github.com/MyXtreme/MyX/services/core/internal/platform/redistest"
)

func TestSpans(t *testing.T) {
	tests := []struct {
		at, day, week, weekEnds string
	}{
		{"2027-01-01T00:00:00Z", "day:2027-01-01", "week:2026-12-28", "2027-01-04T00:00:00Z"}, // a Friday
		{"2027-01-03T23:59:59Z", "day:2027-01-03", "week:2026-12-28", "2027-01-04T00:00:00Z"}, // Sunday
		{"2027-01-04T00:00:00Z", "day:2027-01-04", "week:2027-01-04", "2027-01-11T00:00:00Z"}, // Monday
		{"2027-01-04T02:00:00+05:00", "day:2027-01-03", "week:2026-12-28", "2027-01-04T00:00:00Z"},
	}
	for _, tt := range tests {
		at, err := time.Parse(time.RFC3339, tt.at)
		if err != nil {
			t.Fatal(err)
		}
		day, week := Day.spanAt(at), Week.spanAt(at)
		if day.key != tt.day || week.key != tt.week || week.ends.Format(time.RFC3339) != tt.weekEnds {
			t.Errorf("%s: %v, %v", tt.at, day, week)
		}
		if all := AllTime.spanAt(at); all.key != "all" || !all.ends.IsZero() {
			t.Errorf("all time = %v", all)
		}
	}
}

func TestScoresOrderBySpeedThenAge(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	// From the best down.
	runs := []scored{
		{wpm: 350, at: now},
		{wpm: 100.01, at: now.AddDate(50, 0, 0)},
		{wpm: 100, at: now.Add(-time.Second)},
		{wpm: 100, at: now},
		{wpm: 99.99, at: now.AddDate(-50, 0, 0)},
		{wpm: 0, at: now},
	}
	for i := 1; i < len(runs); i++ {
		if runs[i-1].score() <= runs[i].score() {
			t.Errorf("%v does not beat %v", runs[i-1], runs[i])
		}
	}
	if last := runs[len(runs)-1].score(); last <= 0 {
		t.Errorf("a run with score %v is below the mark", last)
	}
}

// fakeAccounts calls everyone by their id.
type fakeAccounts struct{}

func (fakeAccounts) Usernames(_ context.Context, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
	usernames := map[pgtype.UUID]string{}
	for _, id := range ids {
		usernames[id] = id.String()
	}
	return usernames, nil
}

type fixture struct {
	*Service
	t     *testing.T
	users []pgtype.UUID
	wipe  func()
}

func newFixture(t *testing.T, users int) *fixture {
	t.Helper()
	t.Parallel()
	client, prefix := redistest.New(t)
	pool := dbtest.New(t)
	f := &fixture{t: t, Service: NewService(pool, jobstest.Queue(t, pool), client, prefix, fakeAccounts{})}
	f.wipe = func() { redistest.Wipe(t.Context(), t, client, prefix) }
	rows, err := pool.Query(t.Context(), `
		INSERT INTO identity.users (email, username, password_hash)
		SELECT n || '@myx.example', n, '' FROM generate_series(1, $1::integer) n RETURNING id`, users)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var id pgtype.UUID
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		f.users = append(f.users, id)
	}
	return f
}

func (f *fixture) run(user int, wpm float64, at time.Time) {
	f.t.Helper()
	run := Run{Board: "b", UserID: f.users[user], RunID: f.users[user], WPM: wpm, Accuracy: 97.5, At: at}
	if err := f.enter(f.t.Context(), run); err != nil {
		f.t.Error(err)
	}
}

func (f *fixture) standings(period Period, user int) Standings {
	f.t.Helper()
	standings, err := f.Standings(f.t.Context(), "b", period, f.users[user])
	if err != nil {
		f.t.Fatal(err)
	}
	return standings
}

func TestTiesGoToTheOlderRun(t *testing.T) {
	f := newFixture(t, 3)
	now := time.Now()
	f.run(0, 80.004, now)
	f.run(1, 79.996, now.Add(-time.Minute)) // also 80.00
	f.run(1, 80, now)                       // the same again: the older one stays
	f.run(2, 79, now.Add(-time.Hour))
	check := func(when string) {
		t.Helper()
		got := f.standings(AllTime, 0)
		want := []string{f.users[1].String(), f.users[0].String(), f.users[2].String()}
		for i, entry := range got.Entries {
			if entry.Username != want[i] || entry.Rank != i+1 {
				t.Errorf("%s: %+v", when, got.Entries)
				break
			}
		}
		if len(got.Entries) != 3 || got.You.Rank != 2 || got.You.WPM != 80 || got.You.Accuracy != 97.5 {
			t.Errorf("%s: %+v, you %+v", when, got, got.You)
		}
	}
	check("as entered")
	f.wipe()
	check("rebuilt")
}

func TestPeriodsStartOver(t *testing.T) {
	f := newFixture(t, 2)
	now := time.Now()
	f.run(0, 90, now.AddDate(0, 0, -7))
	f.run(0, 60, now)
	f.run(1, 70, now)
	for _, period := range []Period{Day, Week} {
		if got := f.standings(period, 0); got.You.Rank != 2 || got.You.WPM != 60 {
			t.Errorf("%s: %+v", period, got.You)
		}
	}
	if got := f.standings(AllTime, 0); got.You.Rank != 1 || got.You.WPM != 90 {
		t.Errorf("all time: %+v", got.You)
	}

	// Only what ended long ago is dropped.
	f.run(1, 50, now.AddDate(0, 0, -60))
	deleted, err := f.db.DeleteEndedEntries(t.Context(), keepDays)
	if err != nil || deleted != 2 {
		t.Errorf("deleted %d, %v; want the day and the week of one run", deleted, err)
	}
}

func TestTheUserIsRankedBelowTheTop(t *testing.T) {
	const users = topSize + 10
	f := newFixture(t, users)
	now := time.Now()
	for i := range users {
		f.run(i, 200-float64(i), now)
	}
	got := f.standings(Day, users-1)
	if len(got.Entries) != topSize || got.Players != users || got.You == nil || got.You.Rank != users {
		t.Errorf("%d entries, %d players, you %+v", len(got.Entries), got.Players, got.You)
	}
}

// Runs that arrive while the board is being rebuilt must not get lost, nor be
// undone by the older numbers the rebuild has read.
func TestRebuildingLosesNoRun(t *testing.T) {
	const users = 8
	f := newFixture(t, users)
	now := time.Now()
	for round := range 10 {
		f.wipe()
		var wg sync.WaitGroup
		for i := range users {
			wg.Go(func() {
				time.Sleep(time.Duration(rand.IntN(3000)) * time.Microsecond)
				f.run(i, float64(50+10*round+i), now)
			})
		}
		for range 3 {
			wg.Go(func() {
				if _, err := f.Standings(f.t.Context(), "b", AllTime, f.users[0]); err != nil {
					t.Error(err)
				}
			})
		}
		wg.Wait()
		got := f.standings(AllTime, 0)
		if got.Players != users || got.You.Rank != users || got.Entries[0].WPM != float64(50+10*round+users-1) {
			t.Fatalf("round %d: %+v", round, got)
		}
		for i, entry := range got.Entries {
			if entry.Username != f.users[users-1-i].String() {
				t.Fatalf("round %d: %+v", round, got.Entries)
			}
		}
	}
}

// The case the test above only meets by luck: a run is entered after a rebuild
// has read Postgres, and before it writes what it read to Redis.
func TestARebuildDoesNotUndoANewerRun(t *testing.T) {
	f := newFixture(t, 2)
	now := time.Now()
	f.run(0, 80, now)
	f.run(1, 90, now)
	stale := []scored{{f.users[0], 80, now}, {f.users[1], 90, now}}
	f.run(0, 95, now)
	if err := f.order.complete(t.Context(), "b", AllTime.spanAt(now).key, stale); err != nil {
		t.Fatal(err)
	}
	if got := f.standings(AllTime, 0); got.You.Rank != 1 {
		t.Errorf("the 95 WPM run is at rank %d, below the 90: %+v", got.You.Rank, got.Entries)
	}
}

func TestDeletedUsersLeaveTheBoard(t *testing.T) {
	f := newFixture(t, 3)
	now := time.Now()
	for i := range 3 {
		f.run(i, float64(70+i), now)
	}
	f.standings(AllTime, 0)
	if _, err := f.pool.Exec(t.Context(), "DELETE FROM identity.users WHERE id = $1", f.users[2]); err != nil {
		t.Fatal(err)
	}
	if got := f.standings(AllTime, 0); len(got.Entries) != 2 {
		t.Errorf("entries = %+v", got.Entries)
	}
	f.wipe()
	if got := f.standings(AllTime, 0); got.Players != 2 || got.You.Rank != 2 {
		t.Errorf("rebuilt: %+v, you %+v", got, got.You)
	}

	// A run of theirs that was still queued is given up, not retried.
	err := f.enter(t.Context(), Run{Board: "b", UserID: f.users[2], RunID: f.users[2], WPM: 1, At: now})
	if err == nil || fmt.Sprintf("%T", err) != "*rivertype.JobCancelError" {
		t.Errorf("err = %T %v", err, err)
	}
}
