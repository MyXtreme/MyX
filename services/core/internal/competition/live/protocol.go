package live

import (
	"time"

	"github.com/MyXtreme/MyX/services/core/internal/competition/room"
)

// What goes over a connection is JSON, described in api/openapi.yaml under
// RaceClientMessage and RaceServerMessage.

// clientMessage is anything a client says. Type says which other fields count.
type clientMessage struct {
	Type   string     `json:"type"`
	Ticket string     `json:"ticket"` // enter
	Token  string     `json:"token"`  // resume
	At     float64    `json:"at"`     // ping
	Setup  room.Setup `json:"setup"`  // setup
	Batch  room.Batch `json:"batch"`  // keys
}

const (
	// The first message has to be one of these two.
	typeEnter  = "enter"  // with a ticket
	typeResume = "resume" // with the token from the welcome, after a dropped connection

	typePing  = "ping"  // to compare the clocks
	typeSetup = "setup" // the host chooses
	typeStart = "start" // the host starts the race
	typeKeys  = "keys"  // what the player typed
	typeNext  = "next"  // on to another quick match
)

// serverMessage is anything the server says: what a room tells, and the ones
// below.
type serverMessage struct {
	Type string `json:"type"`
	Data any    `json:"data"`
}

type (
	// welcome is the answer to enter, resume and next. The room's state follows.
	welcome struct {
		Token string `json:"token"` // for resume
	}

	// pong tells the server's time. A client that knows how long the answer took
	// can work out how far its own clock is off.
	pong struct {
		At  float64 `json:"at"`  // from the ping
		Now float64 `json:"now"` // milliseconds since 1970
	}

	// refused is the last message to somebody who can't come in.
	refused struct {
		Code string `json:"code"`
	}
)

func (welcome) Kind() string { return "welcome" }
func (pong) Kind() string    { return "pong" }
func (refused) Kind() string { return "refused" }

const (
	codeInvalidTicket = "invalid-ticket" // unknown, used or too old
	codeRoomGone      = "room-gone"      // nothing to resume
)

// timeNow is the server's clock as clients read it.
func timeNow() float64 { return float64(time.Now().UnixMicro()) / 1000 }
