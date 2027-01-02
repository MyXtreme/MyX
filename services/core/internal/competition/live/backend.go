package live

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MyXtreme/MyX/services/core/internal/competition/room"
	"github.com/MyXtreme/MyX/services/core/internal/typing"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
)

// backend is what one room gets from the rest of the server. Only the room's
// goroutine calls it, so it needs no lock.
type backend struct {
	hub *Hub
	had map[string]bool // the quotes and stories this room has had
}

func (h *Hub) newBackend() *backend { return &backend{hub: h, had: map[string]bool{}} }

// Script implements room.Backend.
func (b *backend) Script(setup room.Setup) room.Script {
	if setup.Quote == "" {
		return room.Script{Mode: setup.Mode, Text: typing.Passage(setup.Mode)}
	}
	passage := text.RandomPassage(setup.Quote, func(id string) bool { return b.had[id] })
	b.had[passage.ID] = true
	return scriptOf(passage)
}

// scriptOf makes a race of a quote or story: as many words as it has, typed as
// they are written.
func scriptOf(passage *text.Passage) room.Script {
	return room.Script{
		Mode:    room.Mode{Activity: model.Compete, CompleteOn: model.TextEnd, Amount: passage.Words},
		Text:    passage.Text,
		Passage: passage,
	}
}

// Issue implements room.Backend. The ids are made here and now; the database
// learns of them long before the first run can come in.
func (b *backend) Issue(script room.Script, players []room.Player) map[string]pgtype.UUID {
	byPlayer, byUser := map[string]pgtype.UUID{}, map[pgtype.UUID]pgtype.UUID{}
	for _, player := range players {
		if player.UserID.Valid {
			id := typing.NewTicketID()
			byPlayer[player.ID], byUser[player.UserID] = id, id
		}
	}
	if len(byUser) > 0 {
		b.hub.background("store the tickets", func(ctx context.Context) error {
			return b.hub.runs.IssueRaceTickets(ctx, typing.RaceTickets{Mode: script.Mode, Text: script.Text, Tickets: byUser})
		})
	}
	return byPlayer
}

// Save implements room.Backend.
func (b *backend) Save(result room.Result) {
	b.hub.background("store the race", func(ctx context.Context) error {
		return b.hub.races.SaveRace(ctx, result)
	})
}

// findOpponents looks for recordings near the speed of a quick match's first
// player, in case nobody else comes.
func (h *Hub) findOpponents(match *room.Room, player room.Player) {
	h.background("find recordings", func(ctx context.Context) error {
		passage, recordings, err := h.runs.Opponents(ctx, player.UserID, text.Medium)
		if err != nil || len(recordings) == 0 {
			return err
		}
		ids := make([]pgtype.UUID, len(recordings))
		for i, recording := range recordings {
			ids[i] = recording.UserID
		}
		usernames, err := h.accounts.Usernames(ctx, ids)
		if err != nil {
			return err
		}
		event := room.Opponents{Script: scriptOf(passage)}
		for i, recording := range recordings {
			event.Recordings = append(event.Recordings, room.Recording{
				Player: room.Player{ID: fmt.Sprint("recorded-", i+1), Name: usernames[recording.UserID]},
				Keys:   keysOf(recording),
			})
		}
		match.Post(event)
		return nil
	})
}

// keysOf leaves out the shortcuts, which type nothing.
func keysOf(recording typing.Recording) []room.Key {
	keys := make([]room.Key, 0, len(recording.Keys))
	for _, key := range recording.Keys {
		if key.Action != model.ActionShortcut {
			keys = append(keys, room.Key{Key: key.Key, At: key.ElapsedMs})
		}
	}
	return keys
}
