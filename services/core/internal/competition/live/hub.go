// Package live serves the race rooms to browsers. The hub knows which rooms are
// open and runs them; every player has a WebSocket, whose client passes messages
// on between the browser and a room.
package live

import (
	"context"
	"crypto/rand"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MyXtreme/MyX/services/core/internal/competition"
	"github.com/MyXtreme/MyX/services/core/internal/competition/room"
	"github.com/MyXtreme/MyX/services/core/internal/typing"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
)

// Races keeps the tickets into the rooms and the races that are over;
// competition does.
type Races interface {
	RedeemTicket(ctx context.Context, ticket string) (competition.Entry, error)
	SaveRace(ctx context.Context, race room.Result) error
}

// Runs keeps what users typed; typing does.
type Runs interface {
	IssueRaceTickets(ctx context.Context, race typing.RaceTickets) error
	Opponents(ctx context.Context, userID pgtype.UUID, length text.Length) (*text.Passage, []typing.Recording, error)
}

// Accounts finds the usernames of users; identity does.
type Accounts interface {
	Usernames(ctx context.Context, ids []pgtype.UUID) (map[pgtype.UUID]string, error)
}

const (
	// outBuffer is how many messages may wait for a slow connection: three
	// seconds of a race. One that is further behind is better off starting over.
	outBuffer = 32

	// What is stored in the background is tried a few times, or a database that
	// restarts would cost the players their race.
	backgroundTries   = 4
	backgroundTimeout = 5 * time.Second
	backgroundPause   = 2 * time.Second
)

// Hub runs the open rooms. They live in its memory only: when the process ends,
// so do they.
type Hub struct {
	races    Races
	runs     Runs
	accounts Accounts

	ctx  context.Context // ends the rooms
	work sync.WaitGroup  // the rooms, and what they leave to the background

	mu      sync.Mutex
	private map[string]*room.Room // by code
	waiting *room.Room            // the quick match that still takes players
	seats   map[string]seat       // by token, for those who come back
}

// seat is whom a token brings back, and where.
type seat struct {
	room   *room.Room
	player room.Player
}

// NewHub builds a hub. Its rooms end with ctx; Wait for them.
func NewHub(ctx context.Context, races Races, runs Runs, accounts Accounts) *Hub {
	return &Hub{
		ctx: ctx, races: races, runs: runs, accounts: accounts,
		private: map[string]*room.Room{}, seats: map[string]seat{},
	}
}

// Wait returns once all rooms have ended and everything about them is stored.
func (h *Hub) Wait() { h.work.Wait() }

// visit is a player's connection to a room.
type visit struct {
	seat
	token string // brings them back after a dropped connection
	first room.Message
	out   chan room.Message // what follows; the room closes it to hang up
}

// enter lets a player in where their ticket says.
func (h *Hub) enter(entry competition.Entry) (visit, bool) {
	for h.ctx.Err() == nil {
		target := h.roomFor(entry)
		v, ok := join(seat{target, entry.Player})
		if _, full := v.first.(room.Full); ok && (!full || !entry.Quick) {
			v.token = rand.Text()
			h.mu.Lock()
			h.seats[v.token] = v.seat
			h.mu.Unlock()
			return v, true
		}
		h.forget(target) // it has just ended, or the quick match has started: take a new one
	}
	return visit{}, false
}

// resume brings somebody back whose connection broke. It returns false when
// the room is gone.
func (h *Hub) resume(token string) (visit, bool) {
	h.mu.Lock()
	s, ok := h.seats[token]
	h.mu.Unlock()
	if !ok {
		return visit{}, false
	}
	v, ok := join(s)
	v.token = token
	return v, ok
}

// join returns false when the room has ended.
func join(s seat) (visit, bool) {
	out := make(chan room.Message, outBuffer)
	if !s.room.Post(room.Join{Player: s.player, Out: out}) {
		return visit{}, false
	}
	first, ok := <-out // a room answers a Join at once
	return visit{seat: s, first: first, out: out}, ok
}

// roomFor finds the room, or opens it.
func (h *Hub) roomFor(entry competition.Entry) *room.Room {
	h.mu.Lock()
	defer h.mu.Unlock()
	if entry.Quick {
		if h.waiting == nil {
			h.waiting = room.NewQuick(h.newBackend())
			h.run(h.waiting)
			h.findOpponents(h.waiting, entry.Player)
		}
		return h.waiting
	}
	if h.private[entry.Room] == nil {
		h.private[entry.Room] = room.New(h.newBackend())
		h.run(h.private[entry.Room])
	}
	return h.private[entry.Room]
}

func (h *Hub) run(r *room.Room) {
	h.work.Go(func() {
		r.Run(h.ctx)
		h.forget(r)
		h.mu.Lock()
		defer h.mu.Unlock()
		for token, s := range h.seats {
			if s.room == r {
				delete(h.seats, token)
			}
		}
	})
}

// forget makes the next player open another room in its place.
func (h *Hub) forget(r *room.Room) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.waiting == r {
		h.waiting = nil
	}
	for code, open := range h.private {
		if open == r {
			delete(h.private, code)
		}
	}
}

// background does work that a room can't wait for, and finishes it even while
// the server stops.
func (h *Hub) background(what string, do func(ctx context.Context) error) {
	h.work.Go(func() {
		for try := 1; ; try++ {
			ctx, cancel := context.WithTimeout(context.WithoutCancel(h.ctx), backgroundTimeout)
			err := do(ctx)
			cancel()
			if err == nil {
				return
			}
			if try == backgroundTries {
				slog.Error("live race", "what", what, "err", err)
				return
			}
			slog.Warn("live race, trying again", "what", what, "err", err)
			time.Sleep(time.Duration(try) * backgroundPause)
		}
	})
}
