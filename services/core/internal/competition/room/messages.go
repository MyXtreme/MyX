// Package room runs one race room: who is in it, when a race starts, how far
// everybody is, and who won.
//
// A room is an actor. One goroutine, Run, owns everything about the room, and
// no other code reads or changes it. The rest of the server tells a room what
// happened by putting an Event in its inbox (Post), and the room answers each
// player with Messages on the player's own channel. So nothing needs a lock.
//
//	connection ── Post(Event) ──► inbox ──► Run ── Message ──► Out ──► connection
package room

import (
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MyXtreme/MyX/services/core/internal/typing/ingest"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

const (
	MaxPlayers = 5

	CountdownTime = 3 * time.Second        // from the host's start to the first key
	ProgressEvery = 100 * time.Millisecond // how often a race tells how far everybody is
	AwayLimit     = 10 * time.Second       // how long a dropped player can come back
	IdleLimit     = 30 * time.Second       // how long a racer can stop typing
	EmptyLimit    = time.Minute            // how long a room without players waits for one
)

// Mode is what a race is typed on: its length and modifiers.
type Mode = ingest.Mode

// DefaultMode is a new room's, until the host picks another.
var DefaultMode = Mode{Activity: model.Compete, CompleteOn: model.TextEnd, Amount: 50}

// Player is somebody with a seat in the room.
type Player struct {
	ID     string      // tells the players of a room apart
	Name   string      // their username, or a guest's made-up name
	UserID pgtype.UUID // not Valid for a guest
}

// An Event is something that happened, for the room to act on.
type Event interface{ event() }

type (
	// Join: a player connected. One who has a seat already comes back after a
	// dropped connection, or opened the link twice. Either way the new
	// connection takes over, and the old one's Out is closed.
	Join struct {
		Player Player
		// Out takes the messages for this player. Only the room sends on it and
		// only the room closes it: closing it hangs up.
		Out chan<- Message
	}

	// Leave: the player left on purpose. Their seat is free at once.
	Leave struct {
		Player string         // the id
		Out    chan<- Message // which connection; one that was replaced means nothing
	}

	// Drop: the connection broke. The player keeps the seat for AwayLimit.
	Drop struct {
		Player string
		Out    chan<- Message
	}

	// Choose: the host picks the mode of the next race. Its Activity is always
	// compete: whoever posts the event sees to that.
	Choose struct {
		Player string
		Mode   Mode
	}

	// Start: the host starts a race.
	Start struct{ Player string }

	// Typed: a racer's next keys.
	Typed struct {
		Player string
		Batch  Batch
	}
)

func (Join) event()   {}
func (Leave) event()  {}
func (Drop) event()   {}
func (Choose) event() {}
func (Start) event()  {}
func (Typed) event()  {}

// Phase is what the room is doing.
type Phase string

const (
	Lobby     Phase = "lobby"     // waiting for the host
	Countdown Phase = "countdown" // the text is known, typing starts in a moment
	Racing    Phase = "racing"
)

// A Message is something a player is told. Kind names it for the client.
type Message interface{ Kind() string }

type (
	// State is everything about the room. All players get it whenever any of it
	// changes, and it is the first thing somebody gets who joins or comes back:
	// they need nothing that was sent before.
	State struct {
		You     string  `json:"you"`  // the id of whoever gets it
		Seq     int     `json:"seq"`  // the last batch of theirs that came, 0 without a lane: one who comes back sends the rest
		Host    string  `json:"host"` // whoever has been here longest
		Phase   Phase   `json:"phase"`
		Mode    Mode    `json:"mode"`
		Players []Seat  `json:"players"` // longest here first
		Race    *Race   `json:"race"`    // the one that is on; null in the lobby
		Places  []Place `json:"places"`  // of the race before, until the next one starts; null without one
	}

	// Progress is how far everybody in the race is. It comes every
	// ProgressEvery while the race is on.
	Progress struct {
		Lanes []LaneState `json:"lanes"`
	}

	// Full turns somebody away. The room closes their Out after it.
	Full struct{}
)

func (State) Kind() string    { return "state" }
func (Progress) Kind() string { return "progress" }
func (Full) Kind() string     { return "full" }

// Seat is a player in the room, as the others see them.
type Seat struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Away bool   `json:"away"` // dropped, and may still come back
}

// Race is what everybody types, and from when on. It is known from the
// countdown to the end.
type Race struct {
	Text    string    `json:"text"`
	StartAt time.Time `json:"startAt"`
}

// Result is a race that is over, for whoever stores it. From then on the lanes
// are theirs: the room must not touch them again.
type Result struct {
	Mode      Mode
	Text      string
	StartedAt time.Time
	Lanes     []*Lane
	Places    []Place
}
