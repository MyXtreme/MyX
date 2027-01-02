package competition

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MyXtreme/MyX/services/core/internal/competition/room"
	"github.com/MyXtreme/MyX/services/core/internal/identity"
	"github.com/MyXtreme/MyX/services/core/internal/platform/dbtest"
	"github.com/MyXtreme/MyX/services/core/internal/platform/httpx"
	"github.com/MyXtreme/MyX/services/core/internal/platform/jobs/jobstest"
	"github.com/MyXtreme/MyX/services/core/internal/platform/mail"
	"github.com/MyXtreme/MyX/services/core/internal/platform/ratelimit"
	"github.com/MyXtreme/MyX/services/core/internal/platform/redistest"
	"github.com/MyXtreme/MyX/services/core/internal/typing"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
)

const realtimeURL = "wss://realtime.example/rt"

// fixture is the module behind real accounts.
type fixture struct {
	pool  *pgxpool.Pool
	races *Service
	url   string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	t.Parallel()
	client, prefix := redistest.New(t)
	pool := dbtest.New(t)
	accounts := identity.NewService(pool, jobstest.Queue(t, pool), mail.LogSender{}, "https://app.example")
	guard := identity.NewHandler(accounts, ratelimit.InProcess(), false, false)
	races := NewService(pool, client, prefix, realtimeURL)
	mux := http.NewServeMux()
	guard.Routes(mux)
	NewHandler(races, ratelimit.InProcess(), guard.OptionalUser, false).Routes(mux)
	server := httptest.NewServer(httpx.Guard(mux))
	t.Cleanup(server.Close)
	return &fixture{pool: pool, races: races, url: server.URL}
}

// browser is signed in when it has a name, and a guest's otherwise.
type browser struct {
	t      *testing.T
	f      *fixture
	client *http.Client
}

func (f *fixture) browser(t *testing.T, username string) *browser {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	b := &browser{t, f, &http.Client{Jar: jar}}
	if username != "" {
		body := fmt.Sprintf(`{"email": "%s@myx.example", "username": "%s", "password": "correct horse battery"}`, username, username)
		if res, answer := b.post("/v1/auth/sign-up", body); res.StatusCode != 201 {
			t.Fatalf("sign up = %d %s", res.StatusCode, answer)
		}
	}
	return b
}

func (b *browser) post(path, body string) (*http.Response, []byte) {
	b.t.Helper()
	req, err := http.NewRequest("POST", b.f.url+path, bytes.NewReader([]byte(body)))
	if err != nil {
		b.t.Fatal(err)
	}
	req.Header.Set(httpx.CSRFHeader, "1")
	res, err := b.client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer func() { _ = res.Body.Close() }()
	answer, err := io.ReadAll(res.Body)
	if err != nil {
		b.t.Fatal(err)
	}
	return res, answer
}

const ticketsPath = "/v1/typing/race-tickets"

// ticket asks for one, to a friend's room or to a new one.
func (b *browser) ticket(code string) (ticket Ticket) {
	b.t.Helper()
	body := "{}"
	if code != "" {
		body = fmt.Sprintf(`{"room": %q}`, code)
	}
	res, answer := b.post(ticketsPath, body)
	if res.StatusCode != 201 {
		b.t.Fatalf("ticket = %d %s", res.StatusCode, answer)
	}
	if err := json.Unmarshal(answer, &ticket); err != nil {
		b.t.Fatal(err)
	}
	return ticket
}

// enter uses a new ticket, as the realtime server will.
func (b *browser) enter(code string) Entry {
	b.t.Helper()
	ticket := b.ticket(code)
	entry, err := b.f.races.RedeemTicket(b.t.Context(), ticket.Ticket)
	if err != nil {
		b.t.Fatal(err)
	}
	if entry.Room != ticket.Room {
		b.t.Errorf("the ticket to %s opens %s", ticket.Room, entry.Room)
	}
	return entry
}

var (
	codePattern  = regexp.MustCompile(`^[2-9BCDFGHJKMNPQRSTVWXYZ]{6}$`) // as in openapi.yaml
	guestPattern = regexp.MustCompile(`^guest-\d{4}$`)
)

func TestAGuestOpensARoom(t *testing.T) {
	guest := newFixture(t).browser(t, "")
	ticket := guest.ticket("")
	if !codePattern.MatchString(ticket.Room) || ticket.URL != realtimeURL {
		t.Errorf("ticket = %+v", ticket)
	}
	entry, err := guest.f.races.RedeemTicket(t.Context(), ticket.Ticket)
	if err != nil {
		t.Fatal(err)
	}
	if entry.Room != ticket.Room || !guestPattern.MatchString(entry.Player.Name) || entry.Player.ID == "" || entry.Player.UserID.Valid {
		t.Errorf("entry = %+v", entry)
	}
	if other := guest.ticket(""); other.Room == ticket.Room || other.Ticket == ticket.Ticket {
		t.Errorf("another new room is the same one: %+v", other)
	}
}

func TestATicketCountsOnce(t *testing.T) {
	f := newFixture(t)
	ticket := f.browser(t, "").ticket("")
	if ttl := f.races.redis.TTL(t.Context(), f.races.prefix+ticket.Ticket).Val(); ttl <= 0 || ttl > ticketTTL {
		t.Errorf("lasts %v, want at most %v", ttl, ticketTTL)
	}
	if _, err := f.races.RedeemTicket(t.Context(), ticket.Ticket); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{ticket.Ticket, "", "*", ticket.Room} {
		if _, err := f.races.RedeemTicket(t.Context(), bad); !errors.Is(err, ErrInvalidTicket) {
			t.Errorf("%q: %v, want ErrInvalidTicket", bad, err)
		}
	}
}

func TestFriendsMeetByCode(t *testing.T) {
	f := newFixture(t)
	ada, guest := f.browser(t, "ada"), f.browser(t, "")
	first := ada.enter("")
	if first.Player.Name != "ada" || !first.Player.UserID.Valid {
		t.Fatalf("entry = %+v, want ada's account", first)
	}
	friend := guest.enter(strings.ToLower(first.Room)) // typed by hand
	if friend.Room != first.Room || friend.Player.ID == first.Player.ID {
		t.Errorf("entry = %+v, want another player in %s", friend, first.Room)
	}
	if again := guest.enter(first.Room); again.Player.ID == friend.Player.ID {
		t.Error("nobody can know that it's the same guest")
	}

	// The id is the seat in a room, so a second tab of ada's gets the same.
	if again := ada.enter(first.Room); again != first {
		t.Errorf("entry = %+v, want %+v", again, first)
	}
	// The others see it: it must not say whose account it is.
	if elsewhere := ada.enter(""); elsewhere.Player.ID == first.Player.ID {
		t.Error("the same id in another room")
	}
	if id := strings.ReplaceAll(first.Player.UserID.String(), "-", ""); strings.Contains(id, first.Player.ID) {
		t.Errorf("%s is part of the user's id, %s", first.Player.ID, id)
	}
}

func TestAnEndedSessionIsAGuest(t *testing.T) {
	f := newFixture(t)
	ada := f.browser(t, "ada")
	if _, err := f.pool.Exec(t.Context(), "DELETE FROM identity.auth_sessions"); err != nil {
		t.Fatal(err)
	}
	if entry := ada.enter(""); !guestPattern.MatchString(entry.Player.Name) || entry.Player.UserID.Valid {
		t.Errorf("entry = %+v, want a guest", entry)
	}
}

func TestRoomsNobodyCanHave(t *testing.T) {
	guest := newFixture(t).browser(t, "")
	for body, want := range map[string]string{
		`{"room": "K7M2Q"}`:    "422 invalid-room",
		`{"room": "K7M2QXX"}`:  "422 invalid-room",
		`{"room": "K7M0QX"}`:   "422 invalid-room", // no 0 in any code
		`{"room": "K7M-QX"}`:   "422 invalid-room",
		`{"room": "K7M2Qé"}`:   "422 invalid-room",
		`{"room": 7}`:          "400 invalid-request",
		`{"rooms": "K7M2QX"}`:  "400 invalid-request",
		``:                     "400 invalid-request",
		`{"room": "k7m2qx"} x`: "400 invalid-request",
	} {
		res, answer := guest.post(ticketsPath, body)
		var failure httpx.Error
		_ = json.Unmarshal(answer, &failure)
		if got := fmt.Sprint(res.StatusCode, " ", failure.Code); got != want {
			t.Errorf("%s: %s, want %s", body, got, want)
		}
	}
}

func TestAQuickMatchNeedsNoCode(t *testing.T) {
	f := newFixture(t)
	ada := f.browser(t, "ada")
	res, answer := ada.post(ticketsPath, `{"quick": true}`)
	var ticket Ticket
	if err := json.Unmarshal(answer, &ticket); res.StatusCode != 201 || err != nil || ticket.Room != "" {
		t.Fatalf("ticket = %d %s, want one without a room", res.StatusCode, answer)
	}
	entry, err := f.races.RedeemTicket(t.Context(), ticket.Ticket)
	if err != nil || !entry.Quick || entry.Room != "" || entry.Player.Name != "ada" {
		t.Errorf("entry = %+v, %v", entry, err)
	}
	// Two tabs are one player, or ada would race herself.
	_, answer = ada.post(ticketsPath, `{"quick": true}`)
	_ = json.Unmarshal(answer, &ticket)
	if again, _ := f.races.RedeemTicket(t.Context(), ticket.Ticket); again != entry {
		t.Errorf("entry = %+v, want %+v", again, entry)
	}
}

func TestTicketsAreLimited(t *testing.T) {
	guest := newFixture(t).browser(t, "")
	for range 40 { // a class that joins at once
		guest.ticket("")
	}
	res, answer := guest.post(ticketsPath, "{}")
	if res.StatusCode != 429 || res.Header.Get("Retry-After") == "" {
		t.Errorf("= %d %s, want 429 with Retry-After", res.StatusCode, answer)
	}
}

// --- Races that are over.

var threeWords = room.Mode{
	Activity: model.Compete, CompleteOn: model.TextEnd, Amount: 3,
	Difficulty: model.Difficulty{Numbers: true},
}

// race is one that took until the end: every player types a share of the text.
// Users have a ticket for their run.
func race(typed map[room.Player]string, order ...room.Player) room.Result {
	const words, end = "a b c", 30 * time.Second
	result := room.Result{
		Script:    room.Script{Mode: threeWords, Text: words},
		StartedAt: time.Date(2027, 1, 2, 15, 0, 0, 0, time.UTC), Tickets: map[string]pgtype.UUID{},
	}
	for i, player := range order {
		if player.UserID.Valid {
			result.Tickets[player.ID] = typing.NewTicketID()
		}
		lane := room.NewLane(player, words, threeWords)
		now := time.Duration(i+1) * time.Second
		batch := room.Batch{Seq: 1}
		for _, char := range typed[player] {
			batch.Keys = append(batch.Keys, room.Key{Key: string(char), At: now.Milliseconds()})
		}
		if err := lane.Type(batch, now); err != nil {
			panic(err)
		}
		result.Lanes = append(result.Lanes, lane)
	}
	result.Places = room.Standings(result.Lanes, end)
	return result
}

// participant is a stored row; Place is -1 for none.
type participant struct {
	User     string
	Place    int32
	WPM      float64
	Accuracy float64
}

func (f *fixture) participants(t *testing.T) []participant {
	t.Helper()
	rows, err := f.pool.Query(t.Context(), `SELECT u.username, coalesce(p.place, -1), p.wpm, p.accuracy
		FROM competition.race_participants p JOIN identity.users u ON u.id = p.user_id ORDER BY u.username`)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := pgx.CollectRows(rows, pgx.RowToStructByPos[participant])
	if err != nil {
		t.Fatal(err)
	}
	return stored
}

func TestSaveRace(t *testing.T) {
	f := newFixture(t)
	ada, bob, guest := f.browser(t, "ada").enter("").Player, f.browser(t, "bob").enter("").Player, f.browser(t, "").enter("").Player
	result := race(map[room.Player]string{ada: "a b c", bob: "a b", guest: "a b c"}, ada, guest, bob)
	if err := f.races.SaveRace(t.Context(), result); err != nil {
		t.Fatal(err)
	}

	type stored struct {
		StartedAt  pgtype.Timestamptz
		CompleteOn string
		Amount     int32
		Numbers    bool
		Uppercase  bool
		PassageID  pgtype.Text
		Players    int32
	}
	rows, err := f.pool.Query(t.Context(), "SELECT started_at, complete_on, amount, numbers, uppercase, passage_id, players FROM competition.races")
	if err != nil {
		t.Fatal(err)
	}
	got, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[stored])
	if err != nil {
		t.Fatal(err)
	}
	want := stored{CompleteOn: "textEnd", Amount: 3, Numbers: true, Players: 3}
	if !got.StartedAt.Time.Equal(result.StartedAt) {
		t.Errorf("started at %v, want %v", got.StartedAt.Time, result.StartedAt)
	}
	if got.StartedAt = want.StartedAt; got != want {
		t.Errorf("race = %+v, want %+v", got, want)
	}

	// The guest was second, and only counts. Bob didn't finish.
	places := f.participants(t)
	if diff := cmp.Diff([]participant{
		{User: "ada", Place: 1, WPM: 60, Accuracy: 100},
		{User: "bob", Place: -1, WPM: 1.2, Accuracy: 100},
	}, places, cmp.Comparer(func(a, b float64) bool { return max(a-b, b-a) < 1e-9 })); diff != "" {
		t.Errorf("participants (-want +got):\n%s", diff)
	}

	// The ticket leads to the place. Bob has none.
	adas, bobs := result.Tickets[ada.ID], result.Tickets[bob.ID]
	placings, err := f.races.Placings(t.Context(), []pgtype.UUID{adas, bobs, typing.NewTicketID()})
	if err != nil {
		t.Fatal(err)
	}
	if want := map[pgtype.UUID]typing.Placing{adas: {Place: 1, Players: 3}}; !maps.Equal(placings, want) {
		t.Errorf("placings = %v, want %v", placings, want)
	}

	// An account that goes takes its results along.
	if _, err := f.pool.Exec(t.Context(), "DELETE FROM identity.users WHERE username = 'ada'"); err != nil {
		t.Fatal(err)
	}
	if left := f.participants(t); len(left) != 1 || left[0].User != "bob" {
		t.Errorf("left = %+v, want only bob", left)
	}
}

func TestADeletedPlayerCostsNobodyTheRace(t *testing.T) {
	f := newFixture(t)
	gone := f.browser(t, "ada")
	ada, bob := gone.enter("").Player, f.browser(t, "bob").enter("").Player
	if res, answer := gone.post("/v1/me/delete", `{"password": "correct horse battery"}`); res.StatusCode != 204 {
		t.Fatalf("delete = %d %s", res.StatusCode, answer)
	}
	if err := f.races.SaveRace(t.Context(), race(map[room.Player]string{ada: "a b c", bob: "a b c"}, ada, bob)); err != nil {
		t.Fatal(err)
	}
	if got := f.participants(t); len(got) != 1 || got[0].User != "bob" || got[0].Place != 2 {
		t.Errorf("participants = %+v, want bob, second", got)
	}
}

func TestARaceOnAQuoteNamesIt(t *testing.T) {
	f := newFixture(t)
	ada := f.browser(t, "ada").enter("").Player
	result := race(map[room.Player]string{ada: "a b c"}, ada)
	result.Script.Passage = &text.Passage{ID: "moby-dick-sea"}
	if err := f.races.SaveRace(t.Context(), result); err != nil {
		t.Fatal(err)
	}
	var id string
	if err := f.pool.QueryRow(t.Context(), "SELECT passage_id FROM competition.races").Scan(&id); err != nil || id != "moby-dick-sea" {
		t.Errorf("passage = %q, %v", id, err)
	}
}

func TestARaceAmongGuestsIsNotStored(t *testing.T) {
	f := newFixture(t)
	guest := f.browser(t, "").enter("").Player
	if err := f.races.SaveRace(t.Context(), race(map[room.Player]string{guest: "a b c"}, guest)); err != nil {
		t.Fatal(err)
	}
	var races int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM competition.races").Scan(&races); err != nil || races != 0 {
		t.Errorf("%d races stored, %v; want none", races, err)
	}
}
