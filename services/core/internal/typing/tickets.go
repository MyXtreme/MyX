package typing

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MyXtreme/MyX/services/core/internal/identity"
	"github.com/MyXtreme/MyX/services/core/internal/leaderboard"
	"github.com/MyXtreme/MyX/services/core/internal/typing/ingest"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
	"github.com/MyXtreme/MyX/services/core/internal/typing/typingdb"
)

const (
	// startWithin is how long a passage may wait for its first key. Longer
	// waits would let people rehearse it.
	startWithin = 10 * time.Minute
	// uploadWithin is for the way back to the server.
	uploadWithin = 2 * time.Minute
	// slowestWord is the time a word run gets per word: 10 WPM.
	slowestWord = 6 * time.Second

	// A timed passage has more words than anyone gets through, 600 WPM, so
	// the client never has to add its own.
	wordsPerSecond = 10
)

var (
	ErrInvalidMode = errors.New("no test can have this length")
	ErrNoBoard     = errors.New("this mode has no leaderboard")
)

// Ticket is a passage for one ranked run.
type Ticket struct {
	ID                 string `json:"id"`
	Text               string `json:"text"`
	StartWithinSeconds int    `json:"startWithinSeconds"`
}

// IssueTicket makes a passage for a ranked run of the mode. The run counts if
// it comes back with the ticket, in time. Mode.Activity is ignored.
func (s *Service) IssueTicket(ctx context.Context, userID pgtype.UUID, mode ingest.Mode) (Ticket, error) {
	if !mode.Valid() {
		return Ticket{}, ErrInvalidMode
	}
	passage := Passage(mode)
	id, err := s.db.CreateTicket(ctx, typingdb.CreateTicketParams{
		UserID:       userID,
		CompleteOn:   string(mode.CompleteOn),
		Amount:       int32(mode.Amount),
		Punctuation:  mode.Difficulty.Punctuation,
		Numbers:      mode.Difficulty.Numbers,
		Uppercase:    mode.Difficulty.Uppercase,
		Text:         passage,
		ValidSeconds: int32((startWithin + longest(mode) + uploadWithin).Seconds()),
	})
	if err != nil {
		return Ticket{}, err
	}
	return Ticket{ID: id.String(), Text: passage, StartWithinSeconds: int(startWithin.Seconds())}, nil
}

// longest is the time a run of the mode can take.
func longest(mode ingest.Mode) time.Duration {
	if mode.CompleteOn == model.TimeEnd {
		return time.Duration(mode.Amount) * time.Second
	}
	return time.Duration(mode.Amount) * slowestWord
}

// RaceTickets are the tickets of one live race, whose passage everybody shares.
type RaceTickets struct {
	Mode ingest.Mode
	Text string
	// Each user's ticket. Their ids come from NewTicketID, so that the race needs
	// no answer from the database before it starts.
	Tickets map[pgtype.UUID]pgtype.UUID
}

// NewTicketID makes up the id of a ticket. Nobody can guess it.
func NewTicketID() pgtype.UUID {
	id := pgtype.UUID{Valid: true}
	_, _ = rand.Read(id.Bytes[:])         // never fails
	id.Bytes[6] = id.Bytes[6]&0x0f | 0x40 // what marks a random UUID (version 4)
	id.Bytes[8] = id.Bytes[8]&0x3f | 0x80
	return id
}

// IssueRaceTickets stores the tickets of a live race that starts now. A player
// who has deleted their account meanwhile gets none, and the others keep theirs.
// Doing it twice changes nothing.
func (s *Service) IssueRaceTickets(ctx context.Context, race RaceTickets) error {
	params := typingdb.CreateRaceTicketParams{
		CompleteOn:   string(race.Mode.CompleteOn),
		Amount:       int32(race.Mode.Amount),
		Punctuation:  race.Mode.Difficulty.Punctuation,
		Numbers:      race.Mode.Difficulty.Numbers,
		Uppercase:    race.Mode.Difficulty.Uppercase,
		Text:         race.Text,
		ValidSeconds: int32((longest(race.Mode) + uploadWithin).Seconds()),
	}
	for userID, ticketID := range race.Tickets {
		params.UserID, params.ID = userID, ticketID
		if err := s.db.CreateRaceTicket(ctx, params); err != nil && !identity.IsGone(err) {
			return err
		}
	}
	return nil
}

// Passage makes up random words for a test of the mode.
func Passage(mode ingest.Mode) string {
	words := mode.Amount
	if mode.CompleteOn == model.TimeEnd {
		words *= wordsPerSecond
	}
	return text.Generate(mode.Difficulty, words)
}

// redeem uses up the user's ticket. It returns nil when there is none: unknown,
// someone else's, or used before.
func redeem(ctx context.Context, db *typingdb.Queries, userID pgtype.UUID, ticketID string) (*ingest.Ticket, error) {
	var id pgtype.UUID
	if id.Scan(ticketID) != nil {
		return nil, nil
	}
	row, err := db.RedeemTicket(ctx, typingdb.RedeemTicketParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ingest.Ticket{
		Mode: ingest.Mode{
			Activity:   model.Compete,
			CompleteOn: model.CompletionType(row.CompleteOn),
			Amount:     int(row.Amount),
			Difficulty: model.Difficulty{Punctuation: row.Punctuation, Numbers: row.Numbers, Uppercase: row.Uppercase},
		},
		Text:    row.Text,
		Age:     time.Duration(row.AgeMs) * time.Millisecond,
		Expired: row.Expired,
	}, nil
}

// boardOf names the mode's leaderboard. The names are stored: changing one
// loses its entries.
func boardOf(mode ingest.Mode) string {
	d := mode.Difficulty
	return fmt.Sprintf("typing:%s:%d:punctuation=%t:numbers=%t:uppercase=%t",
		mode.CompleteOn, mode.Amount, d.Punctuation, d.Numbers, d.Uppercase)
}

// Leaderboard returns the mode's board for the period, as the user sees it.
func (s *Service) Leaderboard(ctx context.Context, userID pgtype.UUID, mode ingest.Mode, period leaderboard.Period) (leaderboard.Standings, error) {
	if !mode.Ranked() {
		return leaderboard.Standings{}, ErrNoBoard
	}
	return s.boards.Standings(ctx, boardOf(mode), period, userID)
}
