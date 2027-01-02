package live

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MyXtreme/MyX/services/core/internal/competition"
	"github.com/MyXtreme/MyX/services/core/internal/competition/room"
	"github.com/MyXtreme/MyX/services/core/internal/platform/ratelimit"
	"github.com/MyXtreme/MyX/services/core/internal/typing"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
)

// core stands in for the rest of the server.
type core struct {
	mu      sync.Mutex
	entries map[string]competition.Entry // by ticket
	issued  []typing.RaceTickets
	saved   []room.Result
	broken  int // how many calls fail before the database is back

	passage    *text.Passage // to race alone
	recordings []typing.Recording
}

var errDatabase = errors.New("the database is away")

func (c *core) works(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if c.broken > 0 {
		c.broken--
		return errDatabase
	}
	return nil
}

func (c *core) RedeemTicket(_ context.Context, ticket string) (competition.Entry, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[ticket]
	delete(c.entries, ticket)
	if !ok {
		return entry, competition.ErrInvalidTicket
	}
	return entry, nil
}

func (c *core) SaveRace(ctx context.Context, race room.Result) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.works(ctx); err != nil {
		return err
	}
	c.saved = append(c.saved, race)
	return nil
}

func (c *core) IssueRaceTickets(ctx context.Context, race typing.RaceTickets) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if err := c.works(ctx); err != nil {
		return err
	}
	c.issued = append(c.issued, race)
	return nil
}

func (c *core) Opponents(ctx context.Context, _ pgtype.UUID, _ text.Length) (*text.Passage, []typing.Recording, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.passage, c.recordings, c.works(ctx)
}

func (c *core) Usernames(_ context.Context, ids []pgtype.UUID) (map[pgtype.UUID]string, error) {
	names := map[pgtype.UUID]string{}
	for _, id := range ids {
		names[id] = "user" + id.String()[:2]
	}
	return names, nil
}

func user(n byte) pgtype.UUID { return pgtype.UUID{Bytes: [16]byte{n}, Valid: true} }

var (
	ada   = room.Player{ID: "ada", Name: "ada", UserID: user(1)}
	guest = room.Player{ID: "g1", Name: "guest-1234"}
	eve   = room.Player{ID: "g2", Name: "guest-5678"}
)

// --- The hub, with a fake clock and without a network.

func onHub(t *testing.T, test func(hub *Hub, core *core, stop func())) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		core := &core{}
		ctx, stop := context.WithCancel(t.Context())
		hub := NewHub(ctx, core, core, core)
		test(hub, core, stop)
		stop()
		hub.Wait() // a room that stays ends in a "deadlock" panic
	})
}

// newest returns the last state that came. The visit must still be open.
func newest(t *testing.T, v visit) (state room.State) {
	t.Helper()
	synctest.Wait()
	state, _ = v.first.(room.State)
	for {
		select {
		case message, ok := <-v.out:
			if !ok {
				t.Fatalf("%s was hung up on", v.player.Name)
			}
			if next, ok := message.(room.State); ok {
				state = next
			}
		default:
			return state
		}
	}
}

func mustEnter(t *testing.T, hub *Hub, entry competition.Entry) visit {
	t.Helper()
	v, ok := hub.enter(entry)
	if !ok {
		t.Fatalf("%+v can't come in", entry)
	}
	return v
}

func TestACodeIsARoom(t *testing.T) {
	onHub(t, func(hub *Hub, _ *core, _ func()) {
		a := mustEnter(t, hub, competition.Entry{Room: "K7M2QX", Player: ada})
		g := mustEnter(t, hub, competition.Entry{Room: "K7M2QX", Player: guest})
		other := mustEnter(t, hub, competition.Entry{Room: "BBBBBB", Player: eve})
		if a.room != g.room || a.room == other.room {
			t.Error("the same code has to open the same room, another one another")
		}
		if got := newest(t, g); len(got.Players) != 2 || got.Host != "ada" || got.You != "g1" {
			t.Errorf("state = %+v, want ada's room", got)
		}
	})
}

func TestAnOldCodeOpensANewRoom(t *testing.T) {
	onHub(t, func(hub *Hub, _ *core, _ func()) {
		entry := competition.Entry{Room: "K7M2QX", Player: ada}
		first := mustEnter(t, hub, entry)
		first.room.Post(room.Leave{Player: "ada", Out: first.out})
		time.Sleep(2 * room.EmptyLimit)
		if _, ok := hub.resume(first.token); ok {
			t.Error("resumed a room that is gone")
		}
		if len(hub.private) != 0 || len(hub.seats) != 0 {
			t.Errorf("still holds %d rooms and %d seats", len(hub.private), len(hub.seats))
		}
		if again := mustEnter(t, hub, entry); again.room == first.room {
			t.Error("came into the room that has ended")
		}
	})
}

func TestResume(t *testing.T) {
	onHub(t, func(hub *Hub, _ *core, _ func()) {
		a := mustEnter(t, hub, competition.Entry{Room: "K7M2QX", Player: ada})
		g := mustEnter(t, hub, competition.Entry{Room: "K7M2QX", Player: guest})
		g.room.Post(room.Drop{Player: "g1", Out: g.out})
		back, ok := hub.resume(g.token)
		if !ok || back.token != g.token || back.player != guest {
			t.Fatalf("resumed = %+v, %t", back, ok)
		}
		if got := newest(t, a); len(got.Players) != 2 || got.Players[1].Away {
			t.Errorf("players = %+v, want the guest back", got.Players)
		}
		if _, ok := hub.resume("made up"); ok {
			t.Error("resumed with a token nobody has")
		}
	})
}

func TestQuickMatchesFillUp(t *testing.T) {
	onHub(t, func(hub *Hub, core *core, _ func()) {
		quick := func(p room.Player) competition.Entry { return competition.Entry{Quick: true, Player: p} }
		a, g := mustEnter(t, hub, quick(ada)), mustEnter(t, hub, quick(guest))
		if a.room != g.room {
			t.Fatal("two who wait for an opponent have to find each other")
		}
		time.Sleep(room.CompanyWait + room.ProgressEvery)
		race := newest(t, a).Race
		if race == nil || race.Source == nil || race.Mode.Amount != len(strings.Fields(race.Text)) {
			t.Fatalf("race = %+v, want one on a quote, as many words long as it has", race)
		}
		// It has started: whoever comes now waits for the next one.
		late := mustEnter(t, hub, quick(eve))
		if state := newest(t, late); late.room == a.room || state.Phase != room.Lobby || len(state.Players) != 1 {
			t.Errorf("state = %+v, want another match", state)
		}
		if len(core.issued) != 1 || len(core.issued[0].Tickets) != 1 || core.issued[0].Text != race.Text {
			t.Errorf("issued %+v, want a ticket for ada only", core.issued)
		}
		if got, want := newest(t, a).Ticket, core.issued[0].Tickets[ada.UserID].String(); got != "" && got != want {
			t.Errorf("ada's ticket = %s, stored as %s", got, want)
		}
	})
}

func TestAloneAgainstRecordings(t *testing.T) {
	onHub(t, func(hub *Hub, core *core, _ func()) {
		core.passage = text.RandomPassage(text.Medium, func(string) bool { return false })
		keys := []model.KeyStroke{{Key: "x", ElapsedMs: 100, Action: model.ActionInsert}, {Key: "Tab", ElapsedMs: 200, Action: model.ActionShortcut}}
		core.recordings = []typing.Recording{{UserID: user(0xaa), Keys: keys}, {UserID: user(0xbb), Keys: keys}}
		core.broken = 1 // and the database takes a moment

		v := mustEnter(t, hub, competition.Entry{Quick: true, Player: guest})
		time.Sleep(room.AloneWait + room.ProgressEvery)
		race := newest(t, v).Race
		if race == nil || race.Text != core.passage.Text || len(race.Racers) != 3 {
			t.Fatalf("race = %+v, want two recordings in it", race)
		}
		if a, b := race.Racers[1], race.Racers[2]; a.Name != "useraa" || b.Name != "userbb" || !a.Recorded || a.ID == b.ID {
			t.Errorf("racers = %+v", race.Racers)
		}
	})
}

func TestARecordingLeavesOutShortcuts(t *testing.T) {
	keys := keysOf(typing.Recording{Keys: []model.KeyStroke{
		{Key: "a", ElapsedMs: 100, Action: model.ActionInsert},
		{Key: "c", ElapsedMs: 200, Action: model.ActionShortcut}, // with Ctrl
		{Key: "Backspace", ElapsedMs: 300, Action: model.ActionDelete},
	}})
	if want := []room.Key{{Key: "a", At: 100}, {Key: "Backspace", At: 300}}; !slices.Equal(keys, want) {
		t.Errorf("keys = %v, want %v", keys, want)
	}
}

func TestARoomHasEveryQuoteOnce(t *testing.T) {
	b := NewHub(t.Context(), nil, nil, nil).newBackend()
	seen := map[string]bool{}
	for range 10 {
		script := b.Script(room.Setup{Quote: text.ExtraLong})
		if seen[script.Text] || script.Passage.Length() != text.ExtraLong {
			t.Fatalf("again, or not extra long: %s", script.Passage.ID)
		}
		seen[script.Text] = true
	}
	mode := room.Mode{Activity: model.Compete, CompleteOn: model.TextEnd, Amount: 12}
	if script := b.Script(room.Setup{Mode: mode}); script.Passage != nil || script.Mode != mode || len(strings.Fields(script.Text)) != 12 {
		t.Errorf("script = %+v, want 12 random words", script)
	}
}

func TestASlowDatabaseLosesNoRace(t *testing.T) {
	onHub(t, func(hub *Hub, core *core, stop func()) {
		core.broken = 3
		hub.newBackend().Save(room.Result{Script: room.Script{Text: "the fox"}})
		stop() // the server is going down, and waits for this
		hub.Wait()
		if len(core.saved) != 1 {
			t.Errorf("saved %d races", len(core.saved))
		}
		// But not for ever.
		core.broken = 1000
		hub.newBackend().Save(room.Result{})
		hub.Wait()
		if len(core.saved) != 1 {
			t.Error("saved without a database")
		}
	})
}

// --- The connections, over a real network.

// site is a realtime server.
type site struct {
	t    *testing.T
	core *core
	url  string
	hub  *Hub
	stop func()
}

func newSite(t *testing.T) *site {
	t.Helper()
	t.Parallel()
	core := &core{entries: map[string]competition.Entry{}}
	ctx, stop := context.WithCancel(context.Background())
	hub := NewHub(ctx, core, core, core)
	mux := http.NewServeMux()
	NewHandler(hub, ratelimit.InProcess(), "myx.example", false).Routes(mux)
	server := httptest.NewServer(mux)
	t.Cleanup(func() { stop(); hub.Wait(); server.Close() })
	return &site{t, core, "ws" + strings.TrimPrefix(server.URL, "http") + "/rt", hub, stop}
}

// browser is a page with an open connection.
type browser struct {
	t     *testing.T
	conn  *websocket.Conn
	token string
}

type received struct {
	Type string
	Data json.RawMessage
}

func (s *site) connect() *browser {
	s.t.Helper()
	conn, _, err := websocket.Dial(s.t.Context(), s.url, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {"https://myx.example"}}})
	if err != nil {
		s.t.Fatal(err)
	}
	s.t.Cleanup(func() { _ = conn.CloseNow() })
	return &browser{t: s.t, conn: conn}
}

// enter opens a page with a ticket of its own.
func (s *site) enter(entry competition.Entry) *browser {
	s.t.Helper()
	ticket := entry.Player.ID + "'s ticket"
	s.core.mu.Lock()
	s.core.entries[ticket] = entry
	s.core.mu.Unlock()
	b := s.connect()
	b.say(map[string]any{"type": "enter", "ticket": ticket})
	b.token = hear[welcome](b, "welcome").Token
	return b
}

func (b *browser) say(message any) {
	b.t.Helper()
	if err := wsjson.Write(b.t.Context(), b.conn, message); err != nil {
		b.t.Fatal(err)
	}
}

// hear reads on until a message of the type comes, and gives up after a while.
func hear[T any](b *browser, kind string) (data T) {
	b.t.Helper()
	ctx, cancel := context.WithTimeout(b.t.Context(), 8*time.Second)
	defer cancel()
	for {
		var message received
		if err := wsjson.Read(ctx, b.conn, &message); err != nil {
			b.t.Fatalf("waiting for %s: %v", kind, err)
		}
		if message.Type == kind {
			if err := json.Unmarshal(message.Data, &data); err != nil {
				b.t.Fatal(err)
			}
			return data
		}
	}
}

// waitFor reads states until one will do.
func (b *browser) waitFor(what string, ok func(room.State) bool) room.State {
	b.t.Helper()
	for range 50 {
		if state := hear[room.State](b, "state"); ok(state) {
			return state
		}
	}
	b.t.Fatalf("never saw %s", what)
	return room.State{}
}

func players(n int) func(room.State) bool {
	return func(s room.State) bool { return len(s.Players) == n }
}
func phase(p room.Phase) func(room.State) bool {
	return func(s room.State) bool { return s.Phase == p }
}

// ended reads on until the server hangs up, and returns how.
func (b *browser) ended() websocket.StatusCode {
	b.t.Helper()
	ctx, cancel := context.WithTimeout(b.t.Context(), 8*time.Second)
	defer cancel()
	for {
		if _, _, err := b.conn.Read(ctx); err != nil {
			return websocket.CloseStatus(err)
		}
	}
}

var fiveWords = map[string]any{"quote": "", "mode": map[string]any{
	"activity": "measure", "completeOn": "textEnd", "amount": 5,
	"difficulty": map[string]bool{"punctuation": false, "numbers": false, "uppercase": false},
}}

func TestTwoBrowsersRace(t *testing.T) {
	s := newSite(t)
	a := s.enter(competition.Entry{Room: "K7M2QX", Player: ada})
	g := s.enter(competition.Entry{Room: "K7M2QX", Player: guest})
	a.waitFor("the guest", players(2))

	before := timeNow()
	a.say(map[string]any{"type": "ping", "at": 12.5})
	if answer := hear[pong](a, "pong"); answer.At != 12.5 || answer.Now < before || answer.Now > timeNow() {
		t.Errorf("pong = %+v", answer)
	}

	a.say(map[string]any{"type": "setup", "setup": fiveWords})
	g.waitFor("the setup", func(s room.State) bool { return s.Setup.Mode.Amount == 5 })
	a.say(map[string]any{"type": "start"})
	ready := g.waitFor("the countdown", phase(room.Countdown))
	mine := a.waitFor("the countdown", phase(room.Countdown))
	if ready.Ticket != "" || mine.Ticket == "" || mine.Race.Mode.Activity != model.Compete {
		t.Errorf("tickets = %q and %q, race = %+v", ready.Ticket, mine.Ticket, mine.Race)
	}

	// Both type the text, a key every 40 ms; the guest stops in the middle.
	half, all := len(ready.Race.Text)/2, len(ready.Race.Text)
	typing := time.Duration(all) * 40 * time.Millisecond
	time.Sleep(time.Until(ready.Race.StartAt) + typing)
	keys := func(from, to int, at int64) (keys []map[string]any) {
		for i, char := range []rune(ready.Race.Text)[from:to] {
			keys = append(keys, map[string]any{"key": string(char), "at": at + int64(40*i)})
		}
		return keys
	}
	g.say(map[string]any{"type": "keys", "batch": map[string]any{"seq": 1, "keys": keys(0, half, 0)}})
	a.say(map[string]any{"type": "keys", "batch": map[string]any{"seq": 1, "keys": keys(0, all, 0)}})
	if progress := hear[room.Progress](a, "progress"); len(progress.Lanes) != 2 {
		t.Errorf("progress = %+v", progress)
	}
	time.Sleep(typing)
	g.say(map[string]any{"type": "keys", "batch": map[string]any{"seq": 2, "keys": keys(half, all, typing.Milliseconds())}})
	over := g.waitFor("the results", func(s room.State) bool { return len(s.Places) > 0 })
	if over.Phase != room.Lobby || over.Places[0].Name != "ada" || over.Places[1].Place != 2 || over.Places[1].WPM >= over.Places[0].WPM {
		t.Errorf("places = %+v, want ada first", over.Places)
	}

	s.stop()
	s.hub.Wait()
	if len(s.core.saved) != 1 || len(s.core.issued) != 1 || s.core.issued[0].Tickets[ada.UserID].String() != mine.Ticket {
		t.Errorf("saved %d races; issued %+v, want the ticket ada got", len(s.core.saved), s.core.issued)
	}
}

func TestAConnectionThatBreaksMayComeBack(t *testing.T) {
	s := newSite(t)
	a := s.enter(competition.Entry{Room: "K7M2QX", Player: ada})
	g := s.enter(competition.Entry{Room: "K7M2QX", Player: guest})
	a.waitFor("the guest", players(2))

	_ = g.conn.CloseNow() // without a word
	a.waitFor("the guest away", func(s room.State) bool { return len(s.Players) == 2 && s.Players[1].Away })
	back := s.connect()
	back.say(map[string]any{"type": "resume", "token": g.token})
	if state := hear[room.State](back, "state"); state.You != "g1" {
		t.Errorf("came back as %q", state.You)
	}
	a.waitFor("the guest back", func(s room.State) bool { return len(s.Players) == 2 && !s.Players[1].Away })

	// A second tab takes over, and the first must not try again.
	second := s.connect()
	second.say(map[string]any{"type": "resume", "token": g.token})
	hear[room.State](second, "state")
	hear[room.Replaced](back, "replaced")
	back.ended()

	_ = second.conn.Close(websocket.StatusGoingAway, "") // as a browser does when the tab closes
	a.waitFor("the guest gone", players(1))
}

func TestLeavingAndTheNextQuickMatch(t *testing.T) {
	s := newSite(t)
	a := s.enter(competition.Entry{Quick: true, Player: ada})
	g := s.enter(competition.Entry{Quick: true, Player: guest})
	a.waitFor("the guest", players(2))
	g.say(map[string]any{"type": "next"})
	if token := hear[welcome](g, "welcome").Token; token == g.token {
		t.Error("the next match has to have a token of its own")
	}
	// ada's match still waits for players, so that's where the guest comes again.
	g.waitFor("ada", players(2))
	_ = g.conn.Close(websocket.StatusNormalClosure, "") // as the client does on Leave
	a.waitFor("the guest gone", players(1))

	// There is no next one after a private room.
	p := s.enter(competition.Entry{Room: "K7M2QX", Player: eve})
	p.say(map[string]any{"type": "next"})
	if status := p.ended(); status != websocket.StatusPolicyViolation {
		t.Errorf("ended with %v", status)
	}
}

func TestWhoIsNotLetIn(t *testing.T) {
	s := newSite(t)
	for message, want := range map[string]string{
		`{"type": "enter", "ticket": "made up"}`: codeInvalidTicket,
		`{"type": "enter"}`:                      codeInvalidTicket,
		`{"type": "resume", "token": "made up"}`: codeRoomGone,
	} {
		b := s.connect()
		b.say(json.RawMessage(message))
		if got := hear[refused](b, "refused").Code; got != want {
			t.Errorf("%s: %s, want %s", message, got, want)
		}
		if status := b.ended(); status != websocket.StatusNormalClosure {
			t.Errorf("%s: ended with %v", message, status)
		}
	}
	b := s.connect()
	b.say(map[string]any{"type": "start"})
	if status := b.ended(); status != websocket.StatusPolicyViolation {
		t.Errorf("started without a hello, and ended with %v", status)
	}

	_, answer, err := websocket.Dial(t.Context(), s.url, &websocket.DialOptions{HTTPHeader: http.Header{"Origin": {"https://evil.example"}}})
	if err == nil || answer.StatusCode != http.StatusForbidden {
		t.Errorf("a page from elsewhere got %v, %v", answer, err)
	}
}

func TestNobodyFloodsTheServer(t *testing.T) {
	s := newSite(t)
	b := s.enter(competition.Entry{Room: "K7M2QX", Player: ada})
	go func() {
		for wsjson.Write(t.Context(), b.conn, map[string]any{"type": "ping"}) == nil { //nolint:revive // until it is cut off
		}
	}()
	if status := b.ended(); status != websocket.StatusPolicyViolation {
		t.Errorf("ended with %v", status)
	}
	b = s.enter(competition.Entry{Room: "K7M2QX", Player: ada})
	_ = wsjson.Write(t.Context(), b.conn, map[string]any{"type": strings.Repeat("x", maxMessageBytes)})
	if status := b.ended(); status != websocket.StatusMessageTooBig {
		t.Errorf("a huge message ended with %v", status)
	}
}

func TestTheServerStops(t *testing.T) {
	s := newSite(t)
	b := s.enter(competition.Entry{Room: "K7M2QX", Player: ada})
	s.stop()
	b.ended()
	s.hub.Wait()
	if _, ok := s.hub.enter(competition.Entry{Room: "K7M2QX", Player: ada}); ok {
		t.Error("let somebody in who can't stay")
	}
}

func TestArrivalsAreLimited(t *testing.T) {
	s := newSite(t)
	for range 100 {
		answer, err := http.Get("http" + strings.TrimPrefix(s.url, "ws")) // not even a WebSocket
		if err != nil {
			t.Fatal(err)
		}
		_ = answer.Body.Close()
		if answer.StatusCode == http.StatusTooManyRequests {
			return
		}
	}
	t.Error("nothing stops an address from trying for ever")
}
