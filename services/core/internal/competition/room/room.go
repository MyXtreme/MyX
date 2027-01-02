package room

import (
	"context"
	"slices"
	"time"
)

// Room is one race room. Start its goroutine with Run.
type Room struct {
	newText func(Mode) string
	save    func(Result)
	inbox   chan Event    // without a buffer: an event that was taken is never lost
	done    chan struct{} // closed when Run has returned
}

// New builds a room. newText makes the text of a race; save stores one that is
// over, and may take its time.
func New(newText func(Mode) string, save func(Result)) *Room {
	return &Room{newText: newText, save: save, inbox: make(chan Event), done: make(chan struct{})}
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
	t := &table{newText: r.newText, save: r.save, phase: Lobby, mode: DefaultMode, emptySince: time.Now()}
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
	newText func(Mode) string
	save    func(Result)

	phase Phase
	mode  Mode
	// Longest here first, so the first one is the host.
	seats      []*seat
	emptySince time.Time // matters while there are no seats

	race   *Race   // the one that is on; nil in the lobby
	lanes  []*Lane // its runs, also of players who have left since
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
		if t.phase == Lobby && t.isHost(e.Player) && e.Mode.Offered() {
			t.mode = e.Mode
			t.tellState()
		}
	case Start:
		if t.phase == Lobby && t.isHost(e.Player) {
			t.startRace()
		}
	case Typed:
		t.typed(e)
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
	if t.phase == Racing {
		t.raceOn(now.Sub(t.race.StartAt))
	}
}

// --- Players.

func (t *table) join(e Join) {
	s := t.seatOf(e.Player.ID)
	switch {
	case s != nil:
		t.hangUp(s) // the connection from before, if it's still there
		s.out = e.Out
		if lane := t.laneOf(e.Player.ID); lane != nil {
			lane.Return(time.Since(t.race.StartAt))
		}
	case len(t.seats) < MaxPlayers:
		t.seats = append(t.seats, &seat{player: e.Player, out: e.Out})
	default:
		select {
		case e.Out <- Full{}:
		default:
		}
		close(e.Out)
		return // nothing has changed for the others
	}
	t.tellState()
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
}

// drop ends the connection but keeps the seat for a while.
func (t *table) drop(s *seat) {
	t.hangUp(s)
	s.awaySince = time.Now()
}

// hangUp is the only place that closes a seat's channel, and it forgets the
// channel: closing it again or sending on it would panic.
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

func (t *table) abandoned() bool {
	return len(t.seats) == 0 && time.Since(t.emptySince) >= EmptyLimit
}

func (t *table) isHost(id string) bool { return len(t.seats) > 0 && t.seats[0].player.ID == id }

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

// --- The race.

func (t *table) startRace() {
	t.phase, t.places = Countdown, nil
	t.race = &Race{Text: t.newText(t.mode), StartAt: time.Now().Add(CountdownTime)}
	for _, s := range t.seats { // also one who is away: they may be back in time
		t.lanes = append(t.lanes, NewLane(s.player, t.race.Text, t.mode))
	}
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
	// In a goroutine of its own, because a database can be slow. The lanes are
	// its from now on.
	go t.save(Result{Mode: t.mode, Text: t.race.Text, StartedAt: t.race.StartAt, Lanes: t.lanes, Places: t.places})
	t.phase, t.race, t.lanes = Lobby, nil, nil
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
			state.You, state.Seq = s.player.ID, 0
			if lane := t.laneOf(s.player.ID); lane != nil {
				state.Seq = lane.Seq()
			}
			dropped = !t.send(s, state) || dropped
		}
	}
}

// state is what all players see; You and Seq are left to fill in.
func (t *table) state() State {
	state := State{Phase: t.phase, Mode: t.mode, Race: t.race, Places: t.places}
	for i, s := range t.seats {
		if i == 0 {
			state.Host = s.player.ID
		}
		state.Players = append(state.Players, Seat{ID: s.player.ID, Name: s.player.Name, Away: s.out == nil})
	}
	return state
}
