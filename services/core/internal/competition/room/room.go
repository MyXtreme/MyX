package room

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// Room is one race room. Start its goroutine with Run.
type Room struct {
	backend Backend
	quick   bool
	inbox   chan Event    // without a buffer: an event that was taken is never lost
	done    chan struct{} // closed when Run has returned
}

// New builds a private room.
func New(backend Backend) *Room {
	return &Room{backend: backend, inbox: make(chan Event), done: make(chan struct{})}
}

// NewQuick builds a quick match.
func NewQuick(backend Backend) *Room {
	room := New(backend)
	room.quick = true
	return room
}

// Post puts an event in the inbox. It returns false when the room has ended.
func (r *Room) Post(event Event) bool {
	select {
	case r.inbox <- event:
		return true
	case <-r.done:
		return false
	}
}

// Run owns the room until ctx ends, or until nobody has had a seat for
// EmptyLimit. Then it hangs up on everybody who is still there.
func (r *Room) Run(ctx context.Context) {
	defer close(r.done)
	t := &table{backend: r.backend, quick: r.quick, phase: Lobby, setup: defaultSetup, emptySince: time.Now()}
	if t.quick {
		t.setup = quickSetup
	}
	defer t.close()

	// One clock for everything that happens by itself: the start of a race, its
	// progress and its end, and players who stay away too long.
	ticker := time.NewTicker(ProgressEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-r.inbox:
			t.handle(event)
		case <-ticker.C:
			t.tick(time.Now())
			if t.abandoned() {
				return
			}
		}
	}
}

// table is everything about the room. Only the goroutine of Run touches it,
// which is why it needs no lock, and why none of its methods may ever wait.
type table struct {
	backend Backend
	quick   bool

	phase Phase
	setup Setup
	// Longest here first, so in a private room the first one is the host.
	seats      []*seat
	emptySince time.Time // matters while there are no seats

	// A quick match only: when it starts, and whom a player races who is alone.
	startsAt   time.Time // zero while nobody is there
	aloneUntil time.Time
	company    bool // at least two players
	opponents  Opponents

	// The race that is on.
	race    *Race // nil between races
	script  Script
	lanes   []*Lane // also of players who have left since
	replays []*replay
	tickets map[string]pgtype.UUID

	places []Place // of the race before
}

// seat is a player's place in the room.
type seat struct {
	player    Player
	out       chan<- Message // nil while the player is away
	awaySince time.Time
}

func (t *table) handle(event Event) {
	switch e := event.(type) {
	case Join:
		t.join(e)
	case Leave:
		if s := t.connected(e.Player, e.Out); s != nil {
			t.remove(s)
			t.tellState()
		}
	case Drop:
		if s := t.connected(e.Player, e.Out); s != nil {
			t.drop(s)
			t.tellState()
		}
	case Choose:
		if t.phase == Lobby && t.isHost(e.Player) && e.Setup.valid() {
			t.setup = e.Setup
			t.tellState()
		}
	case Start:
		if t.phase == Lobby && t.isHost(e.Player) {
			t.startRace()
		}
	case Typed:
		t.typed(e)
	case Opponents:
		t.opponents = e
	}
}

// tick does whatever has become due.
func (t *table) tick(now time.Time) {
	changed := false
	for _, s := range slices.Clone(t.seats) { // remove changes the list
		if s.out == nil && now.Sub(s.awaySince) >= AwayLimit {
			t.remove(s)
			changed = true
		}
	}
	if t.phase == Countdown && !now.Before(t.race.StartAt) {
		t.phase = Racing
		changed = true
	}
	if changed {
		t.tellState()
	}
	switch {
	case t.phase == Racing:
		t.raceOn(now.Sub(t.race.StartAt))
	case t.phase == Lobby && !t.startsAt.IsZero() && !now.Before(t.startsAt):
		t.startRace()
	}
}

// --- Players.

func (t *table) join(e Join) {
	s := t.seatOf(e.Player.ID)
	switch {
	case s != nil:
		t.comeBack(s, e.Out)
	case len(t.seats) < MaxPlayers && (t.phase == Lobby || !t.quick):
		t.seats = append(t.seats, &seat{player: e.Player, out: e.Out})
		t.reschedule()
	default:
		sayLast(e.Out, Full{})
		return // nothing has changed for the others
	}
	t.tellState()
}

// comeBack gives the seat a new connection.
func (t *table) comeBack(s *seat, out chan<- Message) {
	if s.out != nil {
		sayLast(s.out, Replaced{})
	}
	s.out = out
	if lane := t.laneOf(s.player.ID); lane != nil {
		lane.Return(time.Since(t.race.StartAt))
	}
}

// remove frees the seat. A racer who goes is out of the race, or the others
// would wait for them.
func (t *table) remove(s *seat) {
	t.hangUp(s)
	t.seats = slices.DeleteFunc(t.seats, func(other *seat) bool { return other == s })
	if len(t.seats) == 0 {
		t.emptySince = time.Now()
	}
	if lane := t.laneOf(s.player.ID); lane != nil {
		lane.Stop()
	}
	t.reschedule()
}

// drop ends the connection but keeps the seat for a while.
func (t *table) drop(s *seat) {
	t.hangUp(s)
	s.awaySince = time.Now()
}

// hangUp closes the seat's channel and forgets it: closing it again or sending
// on it would panic.
func (t *table) hangUp(s *seat) {
	if s.out != nil {
		close(s.out)
		s.out = nil
	}
}

func (t *table) close() {
	for _, s := range t.seats {
		t.hangUp(s)
	}
}

// sayLast hangs up with a last message, if there is room for it.
func sayLast(out chan<- Message, message Message) {
	select {
	case out <- message:
	default:
	}
	close(out)
}

func (t *table) abandoned() bool {
	return len(t.seats) == 0 && time.Since(t.emptySince) >= EmptyLimit
}

func (t *table) isHost(id string) bool {
	return !t.quick && len(t.seats) > 0 && t.seats[0].player.ID == id
}

// seatOf returns nil for somebody who isn't in the room.
func (t *table) seatOf(id string) *seat {
	for _, s := range t.seats {
		if s.player.ID == id {
			return s
		}
	}
	return nil
}

// connected returns the player's seat if out is still its connection. News
// about one that was replaced, or given up already, comes too late to matter.
func (t *table) connected(id string, out chan<- Message) *seat {
	if s := t.seatOf(id); s != nil && s.out == out {
		return s
	}
	return nil
}

// reschedule decides when a quick match starts, whenever somebody came or went:
// a while after there is somebody to race, later for a player who is alone, and
// at once when no seat is left. A third player doesn't make the others wait
// longer.
func (t *table) reschedule() {
	if !t.quick || t.phase != Lobby {
		return
	}
	now := time.Now()
	alone := !t.company
	t.company = len(t.seats) > 1
	switch {
	case len(t.seats) == 0:
		t.startsAt = time.Time{}
	case len(t.seats) == MaxPlayers:
		t.startsAt = now
	case t.company && alone:
		t.startsAt = now.Add(CompanyWait)
	case !t.company:
		if t.startsAt.IsZero() {
			t.aloneUntil = now.Add(AloneWait)
		}
		t.startsAt = t.aloneUntil // may have passed, when the others have left again
	}
}

// --- The race.

func (t *table) startRace() {
	if t.quick && len(t.seats) == 1 && len(t.opponents.Recordings) > 0 {
		t.script = t.opponents.Script
		for _, recording := range t.opponents.Recordings {
			t.replays = append(t.replays, newReplay(recording, t.script))
		}
	} else {
		t.script = t.backend.Script(t.setup)
	}

	players := make([]Player, len(t.seats))
	for i, s := range t.seats { // also one who is away: they may be back in time
		players[i] = s.player
		t.lanes = append(t.lanes, NewLane(s.player, t.script.Text, t.script.Mode))
	}
	for _, r := range t.replays {
		t.lanes = append(t.lanes, r.lane)
	}
	t.tickets = t.backend.Issue(t.script, players)

	t.race = &Race{
		Mode: t.script.Mode, Text: t.script.Text, Source: t.script.Passage.Source(),
		StartAt: time.Now().Add(CountdownTime),
	}
	for _, lane := range t.lanes {
		t.race.Racers = append(t.race.Racers, lane.racer())
	}
	t.phase, t.places, t.startsAt = Countdown, nil, time.Time{}
	t.tellState()
}

// laneOf returns nil for somebody who isn't in the race.
func (t *table) laneOf(id string) *Lane {
	for _, lane := range t.lanes {
		if lane.Player.ID == id {
			return lane
		}
	}
	return nil
}

func (t *table) typed(e Typed) {
	lane := t.laneOf(e.Player)
	if lane == nil {
		return // watching, or too late
	}
	if err := lane.Type(e.Batch, time.Since(t.race.StartAt)); err == nil {
		return
	}
	// Something got lost. A client that connects again sends it once more.
	if s := t.seatOf(e.Player); s != nil && s.out != nil {
		t.drop(s)
		t.tellState()
	}
}

// raceOn ends the race once every lane is done, and else tells how it goes.
func (t *table) raceOn(at time.Duration) {
	for _, r := range t.replays {
		r.play(at)
	}
	over := true
	for _, lane := range t.lanes {
		s := t.seatOf(lane.Player.ID)
		away := s != nil && s.out == nil // they have until AwayLimit
		if !away && lane.Quiet(at) >= IdleLimit {
			lane.Stop()
		}
		over = lane.Done(at) && over
	}
	if over {
		t.endRace(at)
		return
	}
	progress := Progress{Lanes: make([]LaneState, len(t.lanes))}
	for i, lane := range t.lanes {
		progress.Lanes[i] = lane.State(at)
	}
	t.tell(progress)
}

func (t *table) endRace(at time.Duration) {
	t.places = Standings(t.lanes, at)
	t.backend.Save(Result{Script: t.script, StartedAt: t.race.StartAt, Lanes: t.lanes, Places: t.places, Tickets: t.tickets})
	t.race, t.lanes, t.replays, t.tickets = nil, nil, nil, nil // not ours any more
	if t.phase = Lobby; t.quick {
		t.phase = Over
	}
	t.tellState()
}

// --- Messages.

// send never waits: a player whose channel is full can't keep up, and counts
// as dropped. It returns false when that happened.
func (t *table) send(s *seat, message Message) bool {
	if s.out == nil {
		return true
	}
	select {
	case s.out <- message:
		return true
	default:
		t.drop(s)
		return false
	}
}

// tell sends everybody the same message.
func (t *table) tell(message Message) {
	dropped := false
	for _, s := range t.seats {
		dropped = !t.send(s, message) || dropped
	}
	if dropped {
		t.tellState()
	}
}

// tellState sends everybody the state of the room. When that drops somebody,
// the state has changed and the others get it again.
func (t *table) tellState() {
	for dropped := true; dropped; {
		dropped = false
		state := t.state()
		for _, s := range t.seats {
			state.You, state.Seq, state.Ticket = s.player.ID, 0, ""
			if lane := t.laneOf(s.player.ID); lane != nil {
				state.Seq = lane.Seq()
			}
			if ticket, ok := t.tickets[s.player.ID]; ok {
				state.Ticket = ticket.String()
			}
			dropped = !t.send(s, state) || dropped
		}
	}
}

// state is what all players see; You, Seq and Ticket are left to fill in.
func (t *table) state() State {
	state := State{Quick: t.quick, Phase: t.phase, Setup: t.setup, Race: t.race, Places: t.places}
	if !t.startsAt.IsZero() {
		startsAt := t.startsAt
		state.StartsAt = &startsAt
	}
	for _, s := range t.seats {
		if t.isHost(s.player.ID) {
			state.Host = s.player.ID
		}
		state.Players = append(state.Players, Seat{ID: s.player.ID, Name: s.player.Name, Away: s.out == nil})
	}
	return state
}
