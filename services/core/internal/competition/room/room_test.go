package room

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

// These tests are the specification of Run, easiest first. Each runs in a
// bubble with a fake clock (testing/synctest): time.Sleep in a test takes no
// real time, and the clock only moves once the room has nothing left to do.
//
// A bubble waits for all its goroutines. A Run that doesn't return when its
// context ends therefore stops the tests with a panic: "deadlock: main bubble
// goroutine has exited but blocked goroutines remain". Look for room.go in the
// trace below it: that is the line where Run waits.

// bench is a running room and what it asked for.
type bench struct {
	t     *testing.T
	room  *Room
	modes []Mode      // a text was made for each
	saved chan Result // the races that are over
}

// inRoom runs a test on a new room. When the test ends, so does the room's
// context.
func inRoom(t *testing.T, test func(b *bench)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) {
		b := &bench{t: t, saved: make(chan Result, 10)}
		texts := []string{"the fox", "a dog", "one cat"}
		b.room = New(
			func(mode Mode) string {
				b.modes = append(b.modes, mode)
				return texts[len(b.modes)-1]
			},
			func(result Result) { b.saved <- result },
		)
		go b.room.Run(t.Context())
		test(b)
	})
}

// post puts an event in the inbox and waits until the room has dealt with it.
func (b *bench) post(event Event) {
	b.t.Helper()
	taken := make(chan bool, 1)
	go func() { taken <- b.room.Post(event) }()
	select {
	case ok := <-taken:
		if !ok {
			b.t.Fatalf("the room has ended, so it can't take a %T", event)
		}
	case <-time.After(time.Second):
		b.t.Fatalf("the room doesn't take a %T: Run is still waiting for something else", event)
	}
	synctest.Wait()
}

// guest is a player in a test.
type guest struct {
	b  *bench
	id string
	*line
}

// line is one connection of a guest. What came over it is known after read.
type line struct {
	out    chan Message
	log    []Message
	hungUp bool // the room closed out
}

func (b *bench) join(id string) *guest {
	b.t.Helper()
	g := &guest{b: b, id: id}
	g.connect()
	return g
}

// connect joins over a new line. It has room for everything a test lets happen.
func (g *guest) connect() {
	g.b.t.Helper()
	g.line = &line{out: make(chan Message, 10_000)}
	g.b.post(Join{Player: g.player(), Out: g.out})
}

func (g *guest) player() Player { return Player{ID: g.id, Name: "the " + g.id} }

// read returns everything that came over the line so far.
func (l *line) read() []Message {
	synctest.Wait()
	for !l.hungUp {
		select {
		case message, open := <-l.out:
			if l.hungUp = !open; open {
				l.log = append(l.log, message)
			}
		default:
			return l.log
		}
	}
	return l.log
}

// forget drops everything that came so far.
func (l *line) forget() { l.read(); l.log = nil }

// last returns the newest message of one kind, and how many there were.
func last[M Message](g *guest) (newest M, count int) {
	g.b.t.Helper()
	for _, message := range g.read() {
		if m, ok := message.(M); ok {
			newest, count = m, count+1
		}
	}
	if count == 0 {
		g.b.t.Fatalf("%s never got a %T, only: %s", g.id, newest, kinds(g.log))
	}
	return newest, count
}

// kinds lists what came, as "state x3, progress x31, state".
func kinds(log []Message) string {
	text := ""
	for i := 0; i < len(log); {
		n := i
		for n < len(log) && log[n].Kind() == log[i].Kind() {
			n++
		}
		if text += log[i].Kind(); n-i > 1 {
			text += fmt.Sprint(" x", n-i)
		}
		if i = n; i < len(log) {
			text += ", "
		}
	}
	return text
}

func (g *guest) wantState(want State) {
	g.b.t.Helper()
	got, _ := last[State](g)
	if diff := cmp.Diff(want, got); diff != "" {
		g.b.t.Errorf("%s's newest state (-want +got):\n%s", g.id, diff)
	}
}

// seats lists the players as "ada bob(away)".
func (g *guest) seats() string {
	g.b.t.Helper()
	state, _ := last[State](g)
	text := ""
	for i, seat := range state.Players {
		if i > 0 {
			text += " "
		}
		text += seat.ID
		if seat.Away {
			text += "(away)"
		}
	}
	return text
}

func (g *guest) leave() { g.b.t.Helper(); g.b.post(Leave{Player: g.id, Out: g.out}) }
func (g *guest) drop()  { g.b.t.Helper(); g.b.post(Drop{Player: g.id, Out: g.out}) }

// types sends the text as one batch, its last key typed just now.
func (g *guest) types(seq int, text string, startedAt time.Time) {
	g.b.t.Helper()
	now := time.Since(startedAt).Milliseconds()
	g.b.post(Typed{Player: g.id, Batch: batch(seq, text, now-int64(len(text)-1), 1)})
}

// race starts one and waits for the first moment to type.
func (b *bench) race(host *guest) (startedAt time.Time) {
	b.t.Helper()
	b.post(Start{Player: host.id})
	state, _ := last[State](host)
	if state.Race == nil {
		b.t.Fatalf("%s pressed start, but the newest state has no race: %+v", host.id, state)
	}
	time.Sleep(time.Until(state.Race.StartAt))
	synctest.Wait()
	return state.Race.StartAt
}

// places is how the last race ended.
func (g *guest) places() []Place {
	g.b.t.Helper()
	state, _ := last[State](g)
	if state.Phase != Lobby || len(state.Places) == 0 {
		g.b.t.Fatalf("%s sees no results: the phase is %s, the places are %+v", g.id, state.Phase, state.Places)
	}
	return state.Places
}

// result is the race that was just saved.
func (b *bench) result() Result {
	b.t.Helper()
	synctest.Wait()
	select {
	case result := <-b.saved:
		return result
	default:
		b.t.Fatal("the race was not saved")
		return Result{}
	}
}

var words25 = Mode{Activity: model.Compete, CompleteOn: model.TextEnd, Amount: 25}

// --- 1. People come and go.

func TestPlayersSeeEachOther(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada := b.join("ada")
		want := State{You: "ada", Host: "ada", Phase: Lobby, Mode: DefaultMode, Players: []Seat{{ID: "ada", Name: "the ada"}}}
		ada.wantState(want)

		bob := b.join("bob")
		want.Players = append(want.Players, Seat{ID: "bob", Name: "the bob"})
		ada.wantState(want)
		want.You = "bob"
		bob.wantState(want)
	})
}

func TestWhoLeavesIsGone(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada, bob, eve := b.join("ada"), b.join("bob"), b.join("eve")
		bob.leave()
		if got := eve.seats(); got != "ada eve" {
			t.Errorf("seats = %s, want ada eve", got)
		}
		if bob.read(); !bob.hungUp {
			t.Error("bob's Out is still open")
		}
		ada.leave()
		if state, _ := last[State](eve); state.Host != "eve" {
			t.Errorf("host = %q; when the host leaves it's whoever has been here longest", state.Host)
		}
	})
}

func TestAFullRoomTurnsPeopleAway(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada := b.join("ada")
		for i := 1; i < MaxPlayers; i++ {
			b.join(fmt.Sprint("friend", i))
		}
		_, before := last[State](ada)
		late := b.join("late")
		last[Full](late)
		if !late.hungUp {
			t.Error("the Out of somebody turned away has to be closed")
		}
		if _, after := last[State](ada); after != before {
			t.Error("the others don't need to hear about it")
		}
	})
}

// --- 2. The host decides.

func TestTheHostChooses(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada, bob := b.join("ada"), b.join("bob")
		mode := func() Mode { state, _ := last[State](bob); return state.Mode }

		b.post(Choose{Player: "bob", Mode: words25})
		if mode() != DefaultMode {
			t.Error("bob isn't the host, but changed the mode")
		}
		b.post(Choose{Player: "ada", Mode: Mode{Activity: model.Compete, CompleteOn: model.TextEnd, Amount: 7}})
		if mode() != DefaultMode {
			t.Error("no app offers 7 words (Mode.Offered)")
		}
		b.post(Choose{Player: "ada", Mode: words25})
		if mode() != words25 {
			t.Errorf("mode = %+v, want ada's choice", mode())
		}
		ada.leave()
		b.post(Choose{Player: "bob", Mode: DefaultMode})
		if mode() != DefaultMode {
			t.Error("bob is the host now")
		}
	})
}

func TestTheCountdown(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada, bob := b.join("ada"), b.join("bob")
		b.post(Choose{Player: "ada", Mode: words25})
		b.post(Start{Player: "bob"})
		if len(b.modes) > 0 {
			t.Fatal("bob isn't the host, but started a race")
		}

		want := State{
			Host: "ada", Phase: Countdown, Mode: words25,
			Players: []Seat{{ID: "ada", Name: "the ada"}, {ID: "bob", Name: "the bob"}},
			Race:    &Race{Text: "the fox", StartAt: time.Now().Add(CountdownTime)},
		}
		b.post(Start{Player: "ada"})
		for _, g := range []*guest{ada, bob} {
			want.You = g.id
			g.wantState(want)
		}
		if !slices.Equal(b.modes, []Mode{words25}) {
			t.Errorf("made texts for %+v, want the chosen mode once", b.modes)
		}

		// A race that is on its way can't be changed.
		b.post(Start{Player: "ada"})
		b.post(Choose{Player: "ada", Mode: DefaultMode})
		time.Sleep(CountdownTime + ProgressEvery)
		want.Phase = Racing
		bob.wantState(want)
	})
}

// --- 3. The race.

func TestProgressGoesToEverybody(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada, bob := b.join("ada"), b.join("bob")
		startedAt := b.race(ada)
		bob.forget()
		time.Sleep(time.Second)
		ada.types(1, "the", startedAt)
		time.Sleep(time.Second)

		progress, count := last[Progress](bob)
		if count < 19 || count > 21 {
			t.Errorf("%d reports in 2 seconds, want one every %v", count, ProgressEvery)
		}
		if len(progress.Lanes) != 2 || progress.Lanes[0].Player != "ada" || progress.Lanes[0].Position != 3 || progress.Lanes[1].Position != 0 {
			t.Errorf("lanes = %+v, want ada at 3 and bob at 0", progress.Lanes)
		}
	})
}

func TestTheFastestWins(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada, bob := b.join("ada"), b.join("bob")
		startedAt := b.race(ada)
		time.Sleep(2 * time.Second)
		bob.types(1, "the fox", startedAt)
		time.Sleep(time.Second)
		ada.types(1, "the fo", startedAt)
		ada.types(2, "x", startedAt)
		time.Sleep(ProgressEvery)

		for _, g := range []*guest{ada, bob} {
			places := g.places()
			if len(places) != 2 || places[0].Player != "bob" || places[0].Place != 1 || places[0].WPM != 42 || places[1].Player != "ada" || places[1].Place != 2 {
				t.Errorf("%s sees %+v, want bob first with 42 WPM and ada second", g.id, places)
			}
			if state, _ := last[State](g); state.Race != nil {
				t.Errorf("%s still sees the race: %+v", g.id, state.Race)
			}
		}

		result := b.result()
		if result.Text != "the fox" || !result.StartedAt.Equal(startedAt) || result.Mode != DefaultMode ||
			len(result.Lanes) != 2 || len(result.Places) != 2 || result.Places[0].Player != "bob" {
			t.Fatalf("saved %+v", result)
		}
		seq := result.Lanes[0].Seq()
		ada.types(seq+1, "x", startedAt)
		if result.Lanes[0].Seq() != seq {
			t.Error("the room still types in lanes that belong to whoever saves them")
		}
	})
}

func TestATimedRaceEndsByItself(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada := b.join("ada")
		b.post(Choose{Player: "ada", Mode: Mode{Activity: model.Compete, CompleteOn: model.TimeEnd, Amount: 15}})
		startedAt := b.race(ada)
		time.Sleep(5 * time.Second)
		ada.types(1, "the", startedAt)
		time.Sleep(9 * time.Second)
		if state, _ := last[State](ada); state.Phase != Racing {
			t.Fatal("over after 14 of 15 seconds")
		}
		time.Sleep(3 * time.Second)
		if places := ada.places(); places[0].Place != 1 {
			t.Errorf("places = %+v; whoever types until the time is up finishes", places)
		}
	})
}

func TestARematchHasAnotherText(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada := b.join("ada")
		ada.types(1, "the fox", b.race(ada))
		time.Sleep(ProgressEvery)
		ada.places()

		startedAt := b.race(ada)
		if state, _ := last[State](ada); state.Race.Text != "a dog" || state.Places != nil || state.Seq != 0 {
			t.Errorf("state = %+v, want the next text and nothing of the last race", state)
		}
		time.Sleep(time.Second)
		ada.types(1, "a dog", startedAt) // batches count from 1 again
		time.Sleep(ProgressEvery)
		if places := ada.places(); places[0].Place != 1 {
			t.Errorf("places = %+v", places)
		}
	})
}

func TestWhoComesDuringARaceWatches(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada := b.join("ada")
		startedAt := b.race(ada)
		eve := b.join("eve")
		if state, _ := last[State](eve); state.Race == nil || state.Race.Text != "the fox" {
			t.Errorf("race = %+v; eve can't follow it without the text", state.Race)
		}
		eve.types(1, "the fox", startedAt) // has no lane, so this means nothing
		time.Sleep(time.Second)
		if progress, _ := last[Progress](eve); len(progress.Lanes) != 1 || progress.Lanes[0].Player != "ada" {
			t.Errorf("lanes = %+v, want only ada's", progress.Lanes)
		}
		ada.types(1, "the fox", startedAt)
		time.Sleep(ProgressEvery)
		if places := eve.places(); len(places) != 1 {
			t.Errorf("places = %+v, want only ada's", places)
		}
		b.race(ada)
		time.Sleep(ProgressEvery)
		if progress, _ := last[Progress](eve); len(progress.Lanes) != 2 {
			t.Errorf("lanes = %+v, want eve in the next race", progress.Lanes)
		}
	})
}

func TestWhoLeavesARaceIsOut(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada, bob := b.join("ada"), b.join("bob")
		startedAt := b.race(ada)
		time.Sleep(time.Second)
		bob.leave()
		ada.types(1, "the fox", startedAt)
		time.Sleep(ProgressEvery) // nobody is left to wait for (Lane.Stop)
		if places := ada.places(); len(places) != 2 || places[1].Name != "the bob" || places[1].Place != 0 {
			t.Errorf("places = %+v, want bob without a place", places)
		}
	})
}

// --- 4. Connections break.

func TestComingBackInTime(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada, bob := b.join("ada"), b.join("bob")
		startedAt := b.race(ada)
		time.Sleep(time.Second)
		bob.types(1, "the", startedAt)
		dead := bob.out
		bob.drop()
		if got := ada.seats(); got != "ada bob(away)" {
			t.Errorf("seats = %s, want ada bob(away)", got)
		}

		time.Sleep(AwayLimit - time.Second)
		bob.connect()
		if state, _ := last[State](bob); state.Seq != 1 || state.Phase != Racing {
			t.Errorf("state = %+v; seq tells bob what to send again", state)
		}
		b.post(Drop{Player: "bob", Out: dead}) // about the old connection, and late
		if got := ada.seats(); got != "ada bob" {
			t.Errorf("seats = %s, want ada bob", got)
		}

		// bob typed on while away, so these keys are older than usual.
		b.post(Typed{Player: "bob", Batch: batch(2, " fox", 1500, 100)})
		ada.types(1, "the fox", startedAt)
		time.Sleep(ProgressEvery)
		if places := bob.places(); len(places) != 2 || places[0].Player != "bob" || places[0].WPM < 40 {
			t.Fatalf("places = %+v, want bob first at the speed they typed", places)
		}
		if result := b.result(); !result.Lanes[1].Returned() || result.Lanes[0].Returned() {
			t.Error("only bob's lane has to know about the break (Lane.Return)")
		}
	})
}

func TestAwayWhenTheRaceStarts(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada, bob := b.join("ada"), b.join("bob")
		bob.drop()
		b.post(Start{Player: "ada"})
		time.Sleep(time.Second)
		bob.connect() // two seconds to go
		state, _ := last[State](bob)
		if state.Race == nil || state.Race.Text != "the fox" {
			t.Fatalf("race = %+v, want bob to get the text", state.Race)
		}
		time.Sleep(4 * time.Second)
		bob.types(1, "the fox", state.Race.StartAt)
		ada.types(1, "the fox", state.Race.StartAt)
		time.Sleep(ProgressEvery)
		if places := ada.places(); len(places) != 2 || places[1].Place != 2 {
			t.Fatalf("places = %+v; whoever has a seat races", places)
		}
		if result := b.result(); result.Lanes[1].Returned() {
			t.Error("bob was back before the start and missed nothing")
		}
	})
}

func TestStayingAway(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada, bob := b.join("ada"), b.join("bob")
		startedAt := b.race(ada)
		bob.drop()
		if bob.read(); !bob.hungUp {
			t.Error("bob's Out is still open")
		}
		time.Sleep(time.Second)
		ada.types(1, "the fox", startedAt)
		time.Sleep(time.Second)
		if state, _ := last[State](ada); state.Phase != Racing {
			t.Fatal("the race has to wait for bob")
		}
		time.Sleep(AwayLimit)
		if got := ada.seats(); got != "ada" {
			t.Errorf("seats = %s, want ada", got)
		}
		if places := ada.places(); len(places) != 2 || places[1].Name != "the bob" || places[1].Place != 0 {
			t.Errorf("places = %+v, want bob without a place", places)
		}
	})
}

func TestTheSecondTabTakesOver(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada, bob := b.join("ada"), b.join("bob")
		for i := 2; i < MaxPlayers; i++ {
			b.join(fmt.Sprint("friend", i))
		}
		everybody := bob.seats()
		old := ada.line
		ada.connect() // the room is full, but ada has a seat
		if got := bob.seats(); got != everybody {
			t.Errorf("seats = %s, want %s", got, everybody)
		}
		if old.read(); !old.hungUp {
			t.Error("the first connection is still open")
		}
		b.post(Leave{Player: "ada", Out: old.out}) // its page closes, which must not throw out the new one
		if ada.read(); ada.hungUp || bob.seats() != everybody {
			t.Errorf("seats = %s, want ada to stay", bob.seats())
		}
	})
}

func TestMissingKeysHangUp(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada, bob := b.join("ada"), b.join("bob")
		startedAt := b.race(ada)
		time.Sleep(time.Second)
		bob.types(3, "fox", startedAt) // 1 and 2 never came: Lane.Type says so
		if bob.read(); !bob.hungUp {
			t.Error("bob has to connect again to send what is missing")
		}
		if got := ada.seats(); got != "ada bob(away)" {
			t.Errorf("seats = %s, want ada bob(away)", got)
		}
	})
}

// --- 5. Nobody can hold up a room.

func TestWhoStopsTypingIsOut(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada, bob := b.join("ada"), b.join("bob")
		startedAt := b.race(ada)
		time.Sleep(20 * time.Second)
		bob.types(1, "the", startedAt)
		ada.types(1, "the fox", startedAt)
		time.Sleep(IdleLimit - time.Second)
		if state, _ := last[State](ada); state.Phase != Racing {
			t.Fatal("bob still had a second")
		}
		time.Sleep(2 * time.Second)
		if places := bob.places(); len(places) != 2 || places[1].Player != "bob" || places[1].Place != 0 {
			t.Errorf("places = %+v, want bob without one", places)
		}
		if got := ada.seats(); got != "ada bob" {
			t.Errorf("seats = %s; bob is out of the race, not of the room", got)
		}
	})
}

func TestASlowConnectionIsDropped(t *testing.T) {
	inRoom(t, func(b *bench) {
		ada := b.join("ada")
		out := make(chan Message, 1) // holds one message, and nobody reads it
		b.post(Join{Player: Player{ID: "slow"}, Out: out})
		defer func() { // should Run wait for it, the test still has to end
			for {
				select {
				case _, open := <-out:
					if !open {
						return
					}
				case <-time.After(time.Second):
					return
				}
			}
		}()
		for i := range 3 {
			b.join(fmt.Sprint("friend", i))
		}
		if got := ada.seats(); got != "ada slow(away) friend0 friend1 friend2" {
			t.Errorf("seats = %s, want slow to be away", got)
		}
		<-out
		select {
		case _, open := <-out:
			if open {
				t.Error("got a message that should not have fit")
			}
		default:
			t.Error("slow's Out is still open")
		}
	})
}

func TestSavingDoesNotHoldUpTheRoom(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stored := make(chan struct{})
		defer close(stored)
		b := &bench{t: t}
		b.room = New(func(Mode) string { return "the fox" }, func(Result) { <-stored }) // a database that hangs
		go b.room.Run(t.Context())
		ada := b.join("ada")
		ada.types(1, "the fox", b.race(ada))
		time.Sleep(ProgressEvery)
		b.join("bob")
		if got := ada.seats(); got != "ada bob" {
			t.Errorf("seats = %s, want ada bob", got)
		}
	})
}

// --- 6. The end.

func TestAnEmptyRoomEnds(t *testing.T) {
	inRoom(t, func(b *bench) {
		time.Sleep(EmptyLimit - time.Second)
		ada := b.join("ada")
		time.Sleep(10 * EmptyLimit) // not empty
		ada.leave()
		time.Sleep(EmptyLimit - time.Second)
		ada.connect() // the link still works
		ada.drop()    // and keeps the seat for a while
		time.Sleep(AwayLimit + EmptyLimit - time.Second)
		b.post(Start{Player: "ada"})
		time.Sleep(2 * time.Second)
		if b.room.Post(Start{Player: "ada"}) {
			t.Error("the room still takes events: Run has to return")
		}
	})
}

func TestShutdownHangsUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithCancel(t.Context())
		b := &bench{t: t, room: New(func(Mode) string { return "" }, func(Result) {})}
		go b.room.Run(ctx)
		ada := b.join("ada")
		stop()
		if ada.read(); !ada.hungUp {
			t.Error("the server is stopping, but ada's Out is still open")
		}
		if b.room.Post(Start{Player: "ada"}) {
			t.Error("the room still takes events")
		}
	})
}
