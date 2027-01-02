package live

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"github.com/MyXtreme/MyX/services/core/internal/competition"
	"github.com/MyXtreme/MyX/services/core/internal/competition/room"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

const (
	helloWithin = 10 * time.Second // for the first message
	writeWithin = 5 * time.Second

	// pingEvery finds out about a connection that is gone without a word. The
	// browser answers by itself, also while its tab sleeps.
	pingEvery = 10 * time.Second

	// The most a browser may say. A batch of keys is some 100 bytes, and there
	// are up to 17 of them a second. Somebody who was away sends all they typed
	// meanwhile at once, and the client keeps trying for a minute.
	maxMessageBytes   = 16 << 10
	messagesPerSecond = 40
	messageBurst      = 1000
)

// client is one browser, which is in one room at a time.
type client struct {
	hub  *Hub
	conn *websocket.Conn
	visit
	quick bool
}

// serve talks to a browser until either side ends it. Three goroutines do it:
// one reads, one checks that the browser is still there, and this one does all
// the rest, so nothing here needs a lock either.
func (h *Hub) serve(conn *websocket.Conn) {
	ctx, cancel := context.WithCancel(h.ctx)
	defer cancel()
	conn.SetReadLimit(maxMessageBytes)
	c := &client{hub: h, conn: conn}
	if !c.hello(ctx) {
		return
	}
	said, left := make(chan clientMessage), make(chan bool, 1)
	go c.listen(ctx, said, left)
	go c.stayInTouch(ctx)
	c.talk(ctx, said)
	cancel()

	// The room has to know whether the player may come back.
	if goodbye := <-left; goodbye {
		c.room.Post(room.Leave{Player: c.player.ID, Out: c.out})
	} else {
		c.room.Post(room.Drop{Player: c.player.ID, Out: c.out})
	}
}

// hello reads the first message and brings the player into a room.
func (c *client) hello(ctx context.Context) bool {
	hurry, cancel := context.WithTimeout(ctx, helloWithin)
	defer cancel()
	var message clientMessage
	if wsjson.Read(hurry, c.conn, &message) != nil {
		return false
	}
	switch message.Type {
	case typeEnter:
		entry, err := c.hub.races.RedeemTicket(hurry, message.Ticket)
		if err != nil {
			if !errors.Is(err, competition.ErrInvalidTicket) {
				slog.Error("redeem race ticket", "err", err)
			}
			return c.refuse(ctx, codeInvalidTicket)
		}
		c.quick = entry.Quick
		return c.move(ctx, func() (visit, bool) { return c.hub.enter(entry) })
	case typeResume:
		return c.move(ctx, func() (visit, bool) { return c.hub.resume(message.Token) })
	default:
		_ = c.conn.Close(websocket.StatusPolicyViolation, "say enter or resume first")
		return false
	}
}

// move puts the player into a room and tells the browser about it.
func (c *client) move(ctx context.Context, arrive func() (visit, bool)) bool {
	v, ok := arrive()
	if !ok {
		return c.refuse(ctx, codeRoomGone)
	}
	c.visit = v
	return c.write(ctx, welcome{Token: v.token}) && c.write(ctx, v.first)
}

func (c *client) refuse(ctx context.Context, code string) bool {
	c.write(ctx, refused{Code: code})
	_ = c.conn.Close(websocket.StatusNormalClosure, code)
	return false
}

// listen hands on what the browser says. At the end it tells whether the
// browser said goodbye, as it does when the player leaves or closes the tab, or
// just fell silent.
func (c *client) listen(ctx context.Context, said chan<- clientMessage, left chan<- bool) {
	defer close(said)
	for {
		var message clientMessage
		if err := wsjson.Read(ctx, c.conn, &message); err != nil {
			status := websocket.CloseStatus(err)
			left <- status == websocket.StatusNormalClosure || status == websocket.StatusGoingAway
			return
		}
		select {
		case said <- message:
		case <-ctx.Done():
			left <- false
			return
		}
	}
}

// stayInTouch ends the connection when the browser doesn't answer any more.
func (c *client) stayInTouch(ctx context.Context) {
	ticker := time.NewTicker(pingEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		hurry, cancel := context.WithTimeout(ctx, pingEvery)
		err := c.conn.Ping(hurry)
		cancel()
		if err != nil {
			_ = c.conn.CloseNow()
			return
		}
	}
}

// talk passes messages on in both directions until the connection or the room
// ends.
func (c *client) talk(ctx context.Context, said <-chan clientMessage) {
	allowed, since := float64(messageBurst), time.Now()
	for {
		select {
		case message, ok := <-c.out:
			if !ok { // the room hung up, and has said why if there is a reason
				_ = c.conn.Close(websocket.StatusGoingAway, "")
				return
			}
			if !c.write(ctx, message) {
				return
			}
		case message, ok := <-said:
			if !ok {
				return
			}
			now := time.Now()
			allowed = min(messageBurst, allowed+now.Sub(since).Seconds()*messagesPerSecond) - 1
			if since = now; allowed < 0 {
				_ = c.conn.Close(websocket.StatusPolicyViolation, "too many messages")
				return
			}
			if !c.hear(ctx, message) {
				return
			}
		}
	}
}

// hear does what the browser asks for. It returns false when the connection has
// to end. When a room has ended, Post does nothing, and out closes soon.
func (c *client) hear(ctx context.Context, message clientMessage) bool {
	id := c.player.ID
	switch message.Type {
	case typePing:
		return c.write(ctx, pong{At: message.At, Now: timeNow()})
	case typeSetup:
		message.Setup.Mode.Activity = model.Compete
		c.room.Post(room.Choose{Player: id, Setup: message.Setup})
		return true
	case typeStart:
		c.room.Post(room.Start{Player: id})
		return true
	case typeKeys:
		c.room.Post(room.Typed{Player: id, Batch: message.Batch})
		return true
	case typeNext:
		if c.quick {
			c.room.Post(room.Leave{Player: id, Out: c.out})
			entry := competition.Entry{Quick: true, Player: c.player}
			return c.move(ctx, func() (visit, bool) { return c.hub.enter(entry) })
		}
	}
	_ = c.conn.Close(websocket.StatusPolicyViolation, "unknown message")
	return false
}

func (c *client) write(ctx context.Context, message room.Message) bool {
	ctx, cancel := context.WithTimeout(ctx, writeWithin)
	defer cancel()
	return wsjson.Write(ctx, c.conn, serverMessage{Type: message.Kind(), Data: message}) == nil
}
