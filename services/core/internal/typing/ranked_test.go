package typing

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/MyXtreme/MyX/services/core/internal/leaderboard"
	"github.com/MyXtreme/MyX/services/core/internal/platform/jobs/jobstest"
	"github.com/MyXtreme/MyX/services/core/internal/platform/redistest"
	"github.com/MyXtreme/MyX/services/core/internal/typing/ingest/ingesttest"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

const (
	ticketsPath = "/v1/typing/tickets"
	boardPath   = "/v1/typing/leaderboard"

	words25 = `{"completeOn": "textEnd", "amount": 25, "difficulty": {"punctuation": false, "numbers": false, "uppercase": false}}`
	board25 = boardPath + "?completeOn=textEnd&amount=25&period="
)

func (u *user) ticket(mode string) Ticket {
	u.t.Helper()
	status, answer := u.send("POST", ticketsPath, []byte(mode), false)
	return decode[Ticket](u.t, status, answer, 201)
}

// age moves the ticket into the past, as if the run had taken its time.
func (u *user) age(ticket Ticket, by time.Duration) {
	u.t.Helper()
	tag, err := u.f.pool.Exec(u.t.Context(), `UPDATE typing.run_tickets
		SET issued_at = issued_at - $2::interval, expires_at = expires_at - $2::interval WHERE id = $1`, ticket.ID, by)
	if err != nil || tag.RowsAffected() != 1 {
		u.t.Fatalf("age ticket: %v, %v", tag, err)
	}
}

func (u *user) submitRanked(run ingesttest.Run, ticketID string) Run {
	u.t.Helper()
	run.Activity = model.Compete
	body, err := json.Marshal(map[string]any{"session": ingesttest.Record(run), "ticket": ticketID})
	if err != nil {
		u.t.Fatal(err)
	}
	status, answer := u.send("POST", path, body, true)
	return decode[Run](u.t, status, answer, 201)
}

// race gets a ticket and types its passage, a minute after it was issued.
func (u *user) race(n int, gapMs int64) Run {
	u.t.Helper()
	ticket := u.ticket(words25)
	u.age(ticket, time.Minute)
	return u.submitRanked(ingesttest.Run{ID: id(n), Text: ticket.Text, GapMs: gapMs}, ticket.ID)
}

func (u *user) board(path string) leaderboard.Standings {
	u.t.Helper()
	status, answer := u.send("GET", path, nil, false)
	return decode[leaderboard.Standings](u.t, status, answer, 200)
}

func names(standings leaderboard.Standings) string {
	var out []string
	for _, entry := range standings.Entries {
		out = append(out, fmt.Sprint(entry.Rank, entry.Username))
	}
	return strings.Join(out, " ")
}

// flags returns why the run was flagged, which the API never tells.
func (f *fixture) flags(t *testing.T, runID string) (flags []string) {
	t.Helper()
	if err := f.pool.QueryRow(t.Context(), "SELECT flags FROM typing.sessions WHERE id = $1", runID).Scan(&flags); err != nil {
		t.Fatal(err)
	}
	return flags
}

func TestRankedSignedOut(t *testing.T) {
	u := newFixture(t).user(t, "")
	u.wantError(401, "unauthenticated", "POST", ticketsPath, []byte(words25))
	u.wantError(401, "unauthenticated", "GET", board25+"all", nil)
}

func TestARankedRunReachesTheBoard(t *testing.T) {
	f := newRankedFixture(t)
	kim, ada, bob := f.user(t, "kim"), f.user(t, "ada"), f.user(t, "bob")
	if got := kim.board(board25 + "all"); got.Players != 0 || got.You != nil || got.Entries == nil {
		t.Errorf("empty board = %+v", got)
	}

	run := kim.race(1, 150)
	if run.Verdict != Accepted || !run.PersonalBest {
		t.Fatalf("run = %+v, flags %v", run, f.flags(t, run.ID))
	}
	fastest := ada.race(2, 100)
	ada.race(3, 200) // slower than her best, so it changes nothing
	jobstest.Wait(t, f.pool)

	for _, period := range leaderboard.Periods {
		got := kim.board(board25 + string(period))
		if names(got) != "1ada 2kim" || got.Players != 2 || got.You == nil || *got.You != got.Entries[1] {
			t.Errorf("%s: %+v", period, got)
		}
		if diff := got.Entries[0].WPM - fastest.Metrics.Summary.WPM; diff > 0.005 || diff < -0.005 || got.Entries[0].Accuracy != 100 {
			t.Errorf("%s: %+v, want %+v", period, got.Entries[0], fastest.Metrics.Summary)
		}
	}
	if got := bob.board(board25 + "all"); got.You != nil || names(got) != "1ada 2kim" {
		t.Errorf("seen by bob: %+v", got)
	}
	// Another mode is another board.
	if got := kim.board(board25 + "all&numbers=true"); got.Players != 0 {
		t.Errorf("with numbers: %+v", got)
	}

	// Done when: Redis is wiped and nothing is lost, not even a run that
	// arrives before anyone has looked at the board.
	redistest.Wipe(t.Context(), t, f.redis, f.prefix)
	bob.race(4, 120)
	jobstest.Wait(t, f.pool)
	if got := bob.board(board25 + "all"); names(got) != "1ada 2bob 3kim" || got.You.Rank != 2 {
		t.Errorf("after the wipe: %+v", got)
	}
}

func TestATimedRankedRun(t *testing.T) {
	f := newRankedFixture(t)
	u := f.user(t, "kim")
	ticket := u.ticket(`{"completeOn": "timeEnd", "amount": 15, "difficulty": {"numbers": true}}`)
	if got := len(strings.Fields(ticket.Text)); got != 150 {
		t.Errorf("%d words, want 150", got)
	}
	u.age(ticket, time.Minute)
	// The client shows the passage in parts, and sends what it showed.
	shown := strings.Join(strings.Fields(ticket.Text)[:60], " ") + " "
	session := ingesttest.Record(ingesttest.Run{ID: id(1), Text: shown, Duration: 15, Activity: model.Compete})
	session.Header.Configuration.Difficulty.Numbers = true
	body, _ := json.Marshal(map[string]any{"session": session, "ticket": ticket.ID})
	status, answer := u.send("POST", path, body, true)
	if run := decode[Run](t, status, answer, 201); run.Verdict != Accepted {
		t.Fatalf("run = %+v, flags %v", run, f.flags(t, run.ID))
	}
	jobstest.Wait(t, f.pool)
	if got := u.board(boardPath + "?completeOn=timeEnd&amount=15&numbers=true&period=day"); got.Players != 1 {
		t.Errorf("board = %+v", got)
	}
}

func TestRunsThatMustNotRank(t *testing.T) {
	f := newRankedFixture(t)
	u, other := f.user(t, "kim"), f.user(t, "ada")
	passage := ingesttest.Words(25)
	old := func(u *user, mode string, by time.Duration) Ticket {
		ticket := u.ticket(mode)
		u.age(ticket, by)
		return ticket
	}
	// At this pace a passage of long words takes more than a minute.
	used := old(u, words25, 3*time.Minute)
	u.submitRanked(ingesttest.Run{ID: id(1), Text: used.Text, GapMs: 300}, used.ID)
	fresh, late, theirs := u.ticket(words25), old(u, words25, time.Hour), old(other, words25, time.Minute)
	swapped, easier := old(u, words25, time.Minute),
		old(u, `{"completeOn": "textEnd", "amount": 25, "difficulty": {"numbers": true}}`, time.Minute)
	scripted := old(u, words25, time.Minute)

	tests := []struct {
		name, text, ticket, flag string
		even                     bool
	}{
		{"no ticket", passage, "", "no-ticket", false},
		{"not a ticket", passage, "mine", "no-ticket", false},
		{"someone else's", theirs.Text, theirs.ID, "no-ticket", false},
		{"used twice", used.Text, used.ID, "no-ticket", false},
		{"its own passage", passage, swapped.ID, "wrong-ticket", false},
		{"another mode", easier.Text, easier.ID, "wrong-ticket", false},
		{"rehearsed", late.Text, late.ID, "late", false},
		{"typed before it was issued", fresh.Text, fresh.ID, "too-soon", false},
		{"scripted", scripted.Text, scripted.ID, "too-even", true},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			run := (&user{t, f, u.client}).submitRanked(ingesttest.Run{ID: id(10 + i), Text: tt.text, Even: tt.even}, tt.ticket)
			if run.Verdict != Flagged || run.PersonalBest {
				t.Errorf("run = %+v", run)
			}
			if diff := cmp.Diff([]string{tt.flag}, f.flags(t, run.ID)); diff != "" {
				t.Errorf("flags (-want +got):\n%s", diff)
			}
		})
	}

	// Nor does a practice run, or one cut short.
	u.submit(ingesttest.Run{ID: id(30), GapMs: 60})
	cut := old(u, words25, time.Minute)
	session := ingesttest.Record(ingesttest.Run{
		ID: id(31), Text: cut.Text, Typed: cut.Text[:40], GapMs: 60, Activity: model.Compete,
	})
	session.Header.Reason = model.EndExit
	body, _ := json.Marshal(map[string]any{"session": session, "ticket": cut.ID})
	if status, answer := u.send("POST", path, body, true); status != 201 {
		t.Fatalf("%d %s", status, answer)
	}

	jobstest.Wait(t, f.pool)
	got := u.board(board25 + "all")
	if got.Players != 1 || got.You.WPM > 60 { // the one honest run, at 300 ms a key
		t.Errorf("board = %+v", got)
	}
}

func TestARetriedRankedRunStaysRanked(t *testing.T) {
	f := newRankedFixture(t)
	u := f.user(t, "kim")
	ticket := u.ticket(words25)
	u.age(ticket, time.Minute)
	verdicts := make([]Verdict, 6)
	var wg sync.WaitGroup
	for i := range verdicts {
		wg.Go(func() {
			verdicts[i] = u.submitRanked(ingesttest.Run{ID: id(1), Text: ticket.Text}, ticket.ID).Verdict
		})
	}
	wg.Wait()
	for _, verdict := range verdicts {
		if verdict != Accepted {
			t.Fatalf("verdicts = %v", verdicts)
		}
	}
	jobstest.Wait(t, f.pool)
	if got := u.board(board25 + "day"); got.Players != 1 {
		t.Errorf("board = %+v", got)
	}
}

func TestModesNobodyOffers(t *testing.T) {
	u := newFixture(t).user(t, "kim")
	for _, mode := range []string{
		`{}`, `{"completeOn": "textEnd", "amount": 1}`, `{"completeOn": "textEnd", "amount": 501}`, `{"completeOn": "never", "amount": 15}`, `{"activity": "measure"}`,
	} {
		u.wantError(400, "invalid-request", "POST", ticketsPath, []byte(mode))
	}
	for _, query := range []string{
		"", "?period=day", "?period=day&amount=25", "?period=year&amount=25&completeOn=textEnd",
		"?period=day&amount=26&completeOn=textEnd",
	} {
		u.wantError(400, "invalid-request", "GET", boardPath+query, nil)
	}
}

// A length that a user made up is as good as any other, but has no board.
func TestACustomLength(t *testing.T) {
	f := newRankedFixture(t)
	u := f.user(t, "kim")
	ticket := u.ticket(`{"completeOn": "textEnd", "amount": 40, "difficulty": {}}`)
	if got := len(strings.Fields(ticket.Text)); got != 40 {
		t.Fatalf("%d words, want 40", got)
	}
	u.age(ticket, 2*time.Minute)
	run := u.submitRanked(ingesttest.Run{ID: id(1), Text: ticket.Text}, ticket.ID)
	if run.Verdict != Accepted || !run.PersonalBest || run.Mode.Amount != 40 {
		t.Errorf("run = %+v, flags %v", run, f.flags(t, run.ID))
	}
	jobstest.Wait(t, f.pool)
	var entries int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM leaderboard.entries").Scan(&entries); err != nil || entries != 0 {
		t.Errorf("%d entries, %v; want none", entries, err)
	}
	u.wantError(400, "invalid-request", "GET", boardPath+"?completeOn=textEnd&amount=40&period=day", nil)
}

func TestTicketCleanup(t *testing.T) {
	f := newFixture(t)
	u := f.user(t, "kim")
	u.age(u.ticket(words25), time.Hour)
	kept := u.ticket(words25)
	if _, err := f.runs.db.DeleteExpiredTickets(t.Context()); err != nil {
		t.Fatal(err)
	}
	var left string
	if err := f.pool.QueryRow(t.Context(), "SELECT string_agg(id::text, ' ') FROM typing.run_tickets").Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != kept.ID {
		t.Errorf("left %s, want %s", left, kept.ID)
	}
}

func TestDailyProgress(t *testing.T) {
	f := newRankedFixture(t)
	u := f.user(t, "kim")
	midnight := time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC)
	slow := u.submit(ingesttest.Run{ID: id(1), EndedAt: midnight.Add(-time.Millisecond).UnixMilli(), GapMs: 200})
	fast := u.submit(ingesttest.Run{ID: id(2), EndedAt: midnight.Add(-time.Hour).UnixMilli(), GapMs: 100})
	u.submit(ingesttest.Run{ID: id(3), EndedAt: midnight.UnixMilli()})
	u.submit(ingesttest.Run{ID: id(4), EndedAt: midnight.UnixMilli(), Even: true}) // flagged: doesn't count
	jobstest.Wait(t, f.pool)

	type day struct {
		Runs, TypedMs int64
		WPM, Best     float64
	}
	read := func(date string) (d day) {
		t.Helper()
		if err := f.pool.QueryRow(t.Context(), `SELECT runs, typed_ms, wpm, best_wpm FROM typing.daily_progress WHERE day = $1::text::date`, date).
			Scan(&d.Runs, &d.TypedMs, &d.WPM, &d.Best); err != nil {
			t.Fatal(err)
		}
		return d
	}
	a, b := slow.Metrics, fast.Metrics
	got := read("2026-12-27")
	if mean := (a.Summary.WPM + b.Summary.WPM) / 2; got.Runs != 2 || got.Best != b.Summary.WPM || got.WPM-mean > 1e-9 || mean-got.WPM > 1e-9 {
		t.Errorf("27 December = %+v, want %v and %v", got, a.Summary, b.Summary)
	}
	if want := a.Details.DurationMs + b.Details.DurationMs; got.TypedMs != int64(want) {
		t.Errorf("typed for %d ms, want %d", got.TypedMs, want)
	}
	if got := read("2026-12-28"); got.Runs != 1 {
		t.Errorf("28 December = %+v", got)
	}
}
