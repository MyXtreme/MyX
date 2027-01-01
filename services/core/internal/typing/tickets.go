package typing

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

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

// ErrUnknownMode means that no app offers the mode.
var ErrUnknownMode = errors.New("no app offers this mode")

// Ticket is a passage for one ranked run.
type Ticket struct {
	ID                 string `json:"id"`
	Text               string `json:"text"`
	StartWithinSeconds int    `json:"startWithinSeconds"`
}

// IssueTicket makes a passage for a ranked run of the mode. The run counts if
// it comes back with the ticket, in time. Mode.Activity is ignored.
func (s *Service) IssueTicket(ctx context.Context, userID pgtype.UUID, mode ingest.Mode) (Ticket, error) {
	if !mode.Offered() {
		return Ticket{}, ErrUnknownMode
	}
	words, runTime := mode.Amount, time.Duration(mode.Amount)*slowestWord
	if mode.CompleteOn == model.TimeEnd {
		words, runTime = mode.Amount*wordsPerSecond, time.Duration(mode.Amount)*time.Second
	}
	passage := text.Generate(mode.Difficulty, words)
	id, err := s.db.CreateTicket(ctx, typingdb.CreateTicketParams{
		UserID:       userID,
		CompleteOn:   string(mode.CompleteOn),
		Amount:       int32(mode.Amount),
		Punctuation:  mode.Difficulty.Punctuation,
		Numbers:      mode.Difficulty.Numbers,
		Uppercase:    mode.Difficulty.Uppercase,
		Text:         passage,
		ValidSeconds: int32((startWithin + runTime + uploadWithin).Seconds()),
	})
	if err != nil {
		return Ticket{}, err
	}
	return Ticket{ID: id.String(), Text: passage, StartWithinSeconds: int(startWithin.Seconds())}, nil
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
	if !mode.Offered() {
		return leaderboard.Standings{}, ErrUnknownMode
	}
	return s.boards.Standings(ctx, boardOf(mode), period, userID)
}
