package typing

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MyXtreme/MyX/services/core/internal/platform/jobs/jobstest"
	"github.com/MyXtreme/MyX/services/core/internal/typing/ingest"
	"github.com/MyXtreme/MyX/services/core/internal/typing/ingest/ingesttest"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
)

const settingsPath = "/v1/typing/settings"

// account is the user's id, which a live race knows from the ticket into it.
func (u *user) account() (id pgtype.UUID) {
	u.t.Helper()
	status, answer := u.send("GET", "/v1/me", nil, false)
	if err := id.Scan(decode[struct{ ID string }](u.t, status, answer, 200).ID); err != nil {
		u.t.Fatal(err)
	}
	return id
}

// liveRace types the passage in a live race, which gives the ticket for it.
func (u *user) liveRace(n int, passage string, gapMs int64) (run Run, ticket pgtype.UUID) {
	u.t.Helper()
	ticket = NewTicketID()
	if err := u.f.runs.IssueRaceTickets(u.t.Context(), RaceTickets{
		Mode:    ingest.Mode{Activity: model.Compete, CompleteOn: model.TextEnd, Amount: len(strings.Fields(passage))},
		Text:    passage,
		Tickets: map[pgtype.UUID]pgtype.UUID{u.account(): ticket},
	}); err != nil {
		u.t.Fatal(err)
	}
	u.age(Ticket{ID: ticket.String()}, 2*time.Minute)
	run = u.submitRanked(ingesttest.Run{ID: id(n), Text: passage, GapMs: gapMs}, ticket.String())
	if run.Verdict != Accepted {
		u.t.Fatalf("run %d = %+v, flags %v", n, run, u.f.flags(u.t, run.ID))
	}
	return run, ticket
}

func TestADeletedPlayerCostsNobodyTheTicket(t *testing.T) {
	f := newRankedFixture(t)
	kim := f.user(t, "kim")
	tickets := map[pgtype.UUID]pgtype.UUID{kim.account(): NewTicketID()}
	for range 4 {
		tickets[NewTicketID()] = NewTicketID() // users nobody has
	}
	if err := f.runs.IssueRaceTickets(t.Context(), RaceTickets{
		Mode: ingest.Mode{CompleteOn: model.TextEnd, Amount: 2}, Text: "the fox", Tickets: tickets,
	}); err != nil {
		t.Fatal(err)
	}
	var stored int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM typing.run_tickets").Scan(&stored); err != nil || stored != 1 {
		t.Errorf("%d tickets, %v; want kim's", stored, err)
	}
}

// passages returns two of the length.
func passages(t *testing.T, length text.Length) (a, b *text.Passage) {
	t.Helper()
	a = text.RandomPassage(length, func(string) bool { return false })
	b = text.RandomPassage(length, func(id string) bool { return id == a.ID })
	return a, b
}

func TestARunOnAQuote(t *testing.T) {
	f := newRankedFixture(t)
	kim := f.user(t, "kim")
	// As long as the races that have a leaderboard, which it must not get on.
	quotes := text.Passages()
	quote := quotes[slices.IndexFunc(quotes, func(p *text.Passage) bool { return p.Words == 50 })]
	run, ticket := kim.liveRace(1, quote.Text, 150)
	if run.Source == nil || run.Source.Title != quote.Title || run.Mode.Amount != quote.Words {
		t.Errorf("run = %+v, want it to name %s", run, quote.Title)
	}
	if run.PersonalBest || run.Race != nil {
		t.Errorf("run = %+v; a quote has no bests, and the race is still on", run)
	}

	// Once the race is over, the history says how it ended.
	f.races[ticket] = Placing{Place: 2, Players: 4}
	if got := kim.history("").Items[0]; got.Race == nil || *got.Race != (Placing{Place: 2, Players: 4}) {
		t.Errorf("race = %+v, want second of four", got.Race)
	}

	// On random words it is a race like any other.
	words, _ := kim.liveRace(2, ingesttest.Words(25), 150)
	if words.Source != nil || !words.PersonalBest {
		t.Errorf("run = %+v, want a best on random words", words)
	}
	jobstest.Wait(t, f.pool)
	if got := kim.board(board25 + "all"); got.Players != 1 {
		t.Errorf("board = %+v, want only the run on random words on it", got)
	}
	var entries int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(DISTINCT run_id) FROM leaderboard.entries").Scan(&entries); err != nil || entries != 1 {
		t.Errorf("%d runs on boards, %v; want 1", entries, err)
	}
}

func TestOpponentsForSomebodyAlone(t *testing.T) {
	f := newFixture(t)
	ada, kim, lee, max := f.user(t, "ada"), f.user(t, "kim"), f.user(t, "lee"), f.user(t, "max")
	first, second := passages(t, text.Medium)
	short, _ := passages(t, text.Short)

	// find describes who there is to race for a user, or for a guest (nil).
	find := func(u *user) string {
		t.Helper()
		var account pgtype.UUID
		if u != nil {
			account = u.account()
		}
		passage, recordings, err := f.runs.Opponents(t.Context(), account, text.Medium)
		if err != nil {
			t.Fatal(err)
		}
		if passage == nil {
			return "nobody"
		}
		found := map[*text.Passage]string{first: "first:", second: "second:"}[passage]
		for _, recording := range recordings {
			for _, other := range []struct {
				name string
				user *user
			}{{"ada", ada}, {"kim", kim}, {"lee", lee}, {"max", max}} {
				if other.user.account() == recording.UserID {
					found += fmt.Sprintf(" %s %d", other.name, len(recording.Keys))
				}
			}
		}
		return strings.ReplaceAll(found, fmt.Sprint(" ", len([]rune(passage.Text))), "") // every key of it
	}

	kim.liveRace(1, short.Text, 150)
	if got := find(ada); got != "nobody" {
		t.Errorf("found %s, but the only quote is a short one", got)
	}
	kim.liveRace(2, first.Text, 100) // 120 WPM
	kim.liveRace(3, first.Text, 280) // 43 WPM
	lee.liveRace(4, first.Text, 200) // 60 WPM
	// Nothing is known of ada, and 40 WPM is usual. Of kim's two runs the slower one counts.
	if got := find(ada); got != "first: kim lee" {
		t.Errorf("found %s, want kim's slower run, then lee's", got)
	}
	if got := find(nil); got != "first: kim lee" {
		t.Errorf("a guest finds %s", got)
	}
	if got := find(lee); got != "first: kim" {
		t.Errorf("lee finds %s, want nobody's run but kim's", got)
	}

	// Ada's own speed decides once it is known.
	ada.submit(ingesttest.Run{ID: id(5), GapMs: 190})
	if got := find(ada); got != "first: lee kim" {
		t.Errorf("found %s, want lee first, who is as fast", got)
	}
	// What ada knows already comes last.
	ada.liveRace(6, first.Text, 200)
	max.liveRace(7, second.Text, 200)
	if got := find(ada); got != "second: max" {
		t.Errorf("found %s, want the quote that is new to ada", got)
	}

	// Whoever doesn't want to be raced isn't.
	if status, answer := max.send("PUT", settingsPath, []byte(`{"recordings": false}`), false); status != 204 {
		t.Fatalf("%d %s", status, answer)
	}
	if got := find(ada); got != "first: lee kim" {
		t.Errorf("found %s, want nothing of max", got)
	}
}

func TestSettings(t *testing.T) {
	f := newFixture(t)
	u := f.user(t, "kim")
	shares := func() bool {
		t.Helper()
		status, answer := u.send("GET", settingsPath, nil, false)
		return decode[Settings](t, status, answer, 200).Recordings
	}
	if !shares() {
		t.Error("recordings are on until a user says otherwise")
	}
	for _, want := range []bool{false, false, true} {
		body := fmt.Appendf(nil, `{"recordings": %t}`, want)
		if status, answer := u.send("PUT", settingsPath, body, false); status != 204 {
			t.Fatalf("%d %s", status, answer)
		}
		if shares() != want {
			t.Errorf("recordings = %t, want %t", !want, want)
		}
	}
	u.wantError(400, "invalid-request", "PUT", settingsPath, []byte(`{}`))
	f.user(t, "").wantError(401, "unauthenticated", "GET", settingsPath, nil)
	f.user(t, "").wantError(401, "unauthenticated", "PUT", settingsPath, []byte(`{"recordings": false}`))
}
