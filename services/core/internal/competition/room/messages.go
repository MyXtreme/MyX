// Package room runs one race room: who is in it, when a race starts, how far
// everybody is, and who won.
//
// A room is an actor. One goroutine, Run, owns everything about the room, and
// no other code reads or changes it. The rest of the server tells a room what
// happened by putting an Event in its inbox (Post), and the room answers each
// player with Messages on the player's own channel. So nothing needs a lock.
//
//	connection ── Post(Event) ──► inbox ──► Run ── Message ──► Out ──► connection
//
// There are two kinds. In a private room the first player is the host, who
// decides what is typed and when a race starts, as often as they like. A quick
// match starts by itself and is over after one race.
package room

import (
	"slices"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MyXtreme/MyX/services/core/internal/typing/ingest"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
)

const (
	MaxPlayers = 5

	CountdownTime = 3 * time.Second        // from the start of a race to the first key
	ProgressEvery = 100 * time.Millisecond // how often a race tells how far everybody is
	AwayLimit     = 10 * time.Second       // how long a dropped player can come back
	IdleLimit     = 30 * time.Second       // how long a racer can stop typing
	EmptyLimit    = time.Minute            // how long a room without players waits for one

	CompanyWait = 10 * time.Second // from a quick match's second player to its countdown
	AloneWait   = 20 * time.Second // from its first, when no second one comes
)

// Mode is how a race ends and how long it is, with its modifiers.
type Mode = ingest.Mode

// Setup is what the host picks for a race.
type Setup struct {
	Mode Mode `json:"mode"`
	// Quote asks for a quote or story of that length instead of random words; ""
	// doesn't. The race is then as many words long as the quote, and the Mode is
	// only kept for the next one.
	Quote text.Length `json:"quote"`
}

func (s Setup) valid() bool {
	return s.Mode.Valid() && (s.Quote == "" || slices.Contains(text.Lengths, s.Quote))
}

var (
	// defaultSetup is a new room's, until the host picks another.
	defaultSetup = Setup{Mode: Mode{Activity: model.Compete, CompleteOn: model.TextEnd, Amount: 50}}
	// quickSetup is every quick match's: about a minute of typing.
	quickSetup = Setup{Mode: defaultSetup.Mode, Quote: text.Medium}
)

// Script is what a race is typed on.
type Script struct {
	Mode    Mode
	Text    string
	Passage *text.Passage // the quote or story; nil for random words
}

// Player is somebody with a seat in the room.
type Player struct {
	ID     string      `json:"id"`     // tells the players of a room apart
	Name   string      `json:"name"`   // their username, or a guest's made-up name
	UserID pgtype.UUID `json:"userId"` // not Valid for a guest; never sent to a client
}

// Recording is an earlier run on a quote or story, for a player who is alone.
type Recording struct {
	Player Player // whose it was
	Keys   []Key
}

// Backend is what a room needs from the rest of the server. Its methods answer
// at once: what takes time they leave to a goroutine of their own.
type Backend interface {
	// Script makes up what a race is typed on, another one each time.
	Script(setup Setup) Script
	// Issue makes the tickets that the runs of a race are uploaded with. It
	// returns them by player id; a guest's run is not stored and has none.
	Issue(script Script, players []Player) map[string]pgtype.UUID
	// Save stores a race that is over.
	Save(result Result)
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

	// Choose: the host picks what the next race is typed on. The Activity is
	// always compete: whoever posts the event sees to that.
	Choose struct {
		Player string
		Setup  Setup
	}

	// Start: the host starts a race.
	Start struct{ Player string }

	// Typed: a racer's next keys.
	Typed struct {
		Player string
		Batch  Batch
	}

	// Opponents: somebody to race in a quick match, should nobody come.
	Opponents struct {
		Script     Script
		Recordings []Recording
	}
)

func (Join) event()      {}
func (Leave) event()     {}
func (Drop) event()      {}
func (Choose) event()    {}
func (Start) event()     {}
func (Typed) event()     {}
func (Opponents) event() {}

// Phase is what the room is doing.
type Phase string

const (
	Lobby     Phase = "lobby"     // waiting for the host, or for players
	Countdown Phase = "countdown" // the text is known, typing starts in a moment
	Racing    Phase = "racing"
	Over      Phase = "over" // a quick match that had its race
)

// A Message is something a player is told. Kind names it for the client.
type Message interface{ Kind() string }

type (
	// State is everything about the room. All players get it whenever any of it
	// changes, and it is the first thing somebody gets who joins or comes back:
	// they need nothing that was sent before.
	State struct {
		You      string     `json:"you"`    // the id of whoever gets it
		Seq      int        `json:"seq"`    // the last batch of theirs that came, 0 without a lane: one who comes back sends the rest
		Ticket   string     `json:"ticket"` // for the upload of their run in the race that is on; empty for a guest
		Quick    bool       `json:"quick"`
		Host     string     `json:"host"` // whoever has been here longest; empty in a quick match
		Phase    Phase      `json:"phase"`
		StartsAt *time.Time `json:"startsAt"` // when a quick match begins its countdown; null otherwise
		Setup    Setup      `json:"setup"`
		Players  []Seat     `json:"players"` // longest here first
		Race     *Race      `json:"race"`    // the one that is on; null without one
		Places   []Place    `json:"places"`  // of the race before, until the next one starts; null without one
	}

	// Progress is how far everybody in the race is. It comes every
	// ProgressEvery while the race is on.
	Progress struct {
		Lanes []LaneState `json:"lanes"`
	}

	// Full turns somebody away: no seat is left, or a quick match has started.
	// The room closes their Out after it.
	Full struct{}

	// Replaced tells a connection that the player has a newer one, so it must not
	// come back. The room closes its Out after it.
	Replaced struct{}
)

func (State) Kind() string    { return "state" }
func (Progress) Kind() string { return "progress" }
func (Full) Kind() string     { return "full" }
func (Replaced) Kind() string { return "replaced" }

// Seat is a player in the room, as the others see them.
type Seat struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Away bool   `json:"away"` // dropped, and may still come back
}

// Race is the one that is on, from the countdown to the end.
type Race struct {
	Mode    Mode         `json:"mode"`
	Text    string       `json:"text"`
	Source  *text.Source `json:"source"`  // of a quote or story; null for random words
	StartAt time.Time    `json:"startAt"` // everybody types from then on
	Racers  []Racer      `json:"racers"`
}

// Racer is somebody in a race. They may have left the room by its end.
type Racer struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Recorded bool   `json:"recorded"` // not them, but an earlier run of theirs
}

// Result is a race that is over, for whoever stores it. From then on the lanes
// are theirs: the room must not touch them again.
type Result struct {
	Script    Script
	StartedAt time.Time
	Lanes     []*Lane
	Places    []Place
	Tickets   map[string]pgtype.UUID // as Issue returned them
}
