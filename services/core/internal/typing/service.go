// Package typing keeps the runs users typed: it checks each upload, stores it
// with the numbers computed here, and serves the history. Ranked runs get their
// passage from here and go on to the leaderboard.
package typing

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MyXtreme/MyX/services/core/internal/leaderboard"
	"github.com/MyXtreme/MyX/services/core/internal/platform/jobs"
	"github.com/MyXtreme/MyX/services/core/internal/typing/ingest"
	"github.com/MyXtreme/MyX/services/core/internal/typing/metrics"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
	"github.com/MyXtreme/MyX/services/core/internal/typing/typingdb"
)

const historyPageSize = 10

var (
	ErrNotFound      = errors.New("no such run")
	ErrTaken         = errors.New("this session id belongs to another run")
	ErrInvalidID     = errors.New("a session id is a UUID")
	ErrInvalidCursor = errors.New("not a cursor this API returned")
)

// Verdict is whether a stored run counts.
type Verdict string

const (
	Accepted Verdict = "accepted"
	Flagged  Verdict = "flagged" // kept, but never a best or ranked
)

// Run is a stored run without its key log, as the API sends it.
type Run struct {
	ID           string                 `json:"id"`
	FinishedAt   time.Time              `json:"finishedAt"`
	Mode         ingest.Mode            `json:"mode"`
	Source       *text.Source           `json:"source"` // of the quote or story; null for random words
	Race         *Placing               `json:"race"`   // for a live race that is over and that the user finished
	Verdict      Verdict                `json:"verdict"`
	PersonalBest bool                   `json:"personalBest"` // the user's fastest in this mode now
	Metrics      metrics.SessionMetrics `json:"metrics"`
}

// Placing is how a run did in a live race.
type Placing struct {
	Place   int `json:"place"` // from 1
	Players int `json:"players"`
}

// Races knows how live races ended, by the tickets of their players;
// competition does.
type Races interface {
	Placings(ctx context.Context, tickets []pgtype.UUID) (map[pgtype.UUID]Placing, error)
}

// Service stores and reads runs. HTTP lives in Handler.
type Service struct {
	pool   *pgxpool.Pool
	db     *typingdb.Queries
	queue  jobs.Queue
	boards *leaderboard.Service
	races  Races
}

// NewService builds the service.
func NewService(pool *pgxpool.Pool, queue jobs.Queue, boards *leaderboard.Service, races Races) *Service {
	return &Service{pool: pool, db: typingdb.New(pool), queue: queue, boards: boards, races: races}
}

// Submit checks a run and stores it. Submitting a stored run again returns it
// unchanged, so a client that missed the answer can simply retry. ticketID is
// the ranked run's ticket, "" without one.
//
// Besides this package's errors it returns those of ingest.Check.
func (s *Service) Submit(ctx context.Context, userID pgtype.UUID, session model.TypingSession, ticketID string) (Run, error) {
	checked, err := ingest.Check(session)
	if err != nil {
		return Run{}, err
	}
	var id pgtype.UUID
	if err := id.Scan(checked.ID); err != nil {
		return Run{}, ErrInvalidID
	}
	if err := s.store(ctx, userID, id, checked, ticketID); err != nil {
		return Run{}, err
	}
	run, err := s.Run(ctx, userID, id)
	if errors.Is(err, ErrNotFound) {
		return Run{}, ErrTaken // stored, but by someone else
	}
	return run, err
}

// store keeps the run and everything that follows from it in one transaction:
// its ticket is used up, and the jobs are queued, exactly when it is stored.
func (s *Service) store(ctx context.Context, userID, id pgtype.UUID, run ingest.Checked, ticketID string) error {
	record, err := pack(run.TypingSession)
	if err != nil {
		return err
	}
	computed, err := json.Marshal(run.Metrics)
	if err != nil {
		return err
	}
	mode := run.Mode

	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		db := s.db.WithTx(tx)
		var usedTicket pgtype.UUID // null without one
		if mode.Activity == model.Compete {
			ticket, err := redeem(ctx, db, userID, ticketID)
			if err != nil {
				return err
			}
			if run.CheckTicket(ticket); ticket != nil {
				_ = usedTicket.Scan(ticketID) // redeem has read it already
			}
		}
		verdict := Accepted
		flags := make([]string, len(run.Flags))
		for i, flag := range run.Flags {
			verdict, flags[i] = Flagged, string(flag)
		}
		finished := finishedAt(run.EndTimestamp)

		inserted, err := db.InsertSession(ctx, typingdb.InsertSessionParams{
			ID:          id,
			UserID:      userID,
			FinishedAt:  finished,
			Activity:    string(mode.Activity),
			CompleteOn:  string(mode.CompleteOn),
			Amount:      int32(mode.Amount),
			Punctuation: mode.Difficulty.Punctuation,
			Numbers:     mode.Difficulty.Numbers,
			Uppercase:   mode.Difficulty.Uppercase,
			Verdict:     string(verdict),
			Flags:       flags,
			Metrics:     computed,
			PassageID:   passageID(run.Passage),
			TicketID:    usedTicket,
		})
		if err != nil || inserted == 0 {
			return err
		}
		if err := db.InsertRecord(ctx, typingdb.InsertRecordParams{SessionID: id, Record: record}); err != nil {
			return err
		}
		if verdict != Accepted {
			return nil
		}
		day := finished.Time.UTC().Format(time.DateOnly)
		if _, err := s.queue.InsertTx(ctx, tx, recountDay{UserID: userID, Day: day}, nil); err != nil {
			return err
		}
		if !run.Completed() || run.Passage != nil {
			return nil
		}
		// Not a job: the answer says whether the run is a best.
		if err := db.RaisePersonalBest(ctx, typingdb.RaisePersonalBestParams{
			UserID:      userID,
			Activity:    string(mode.Activity),
			CompleteOn:  string(mode.CompleteOn),
			Amount:      int32(mode.Amount),
			Punctuation: mode.Difficulty.Punctuation,
			Numbers:     mode.Difficulty.Numbers,
			Uppercase:   mode.Difficulty.Uppercase,
			Wpm:         run.Metrics.Summary.WPM,
			SessionID:   id,
		}); err != nil {
			return err
		}
		if !run.Ranks() {
			return nil
		}
		return s.boards.Submit(ctx, tx, leaderboard.Run{
			Board:    boardOf(mode),
			UserID:   userID,
			RunID:    id,
			WPM:      run.Metrics.Summary.WPM,
			Accuracy: run.Metrics.Summary.Accuracy,
			At:       time.Now(),
		})
	})
}

func passageID(passage *text.Passage) pgtype.Text {
	if passage == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: passage.ID, Valid: true}
}

// finishedAt places the run in the history by the client's clock, so runs
// typed offline keep their times. A clock that runs ahead counts as now.
func finishedAt(endTimestamp int64) pgtype.Timestamptz {
	at, now := time.UnixMilli(endTimestamp), time.Now()
	if at.After(now) {
		at = now
	}
	return pgtype.Timestamptz{Time: at, Valid: true}
}

// Run returns one of the user's runs.
func (s *Service) Run(ctx context.Context, userID, id pgtype.UUID) (Run, error) {
	row, err := s.db.GetSession(ctx, typingdb.GetSessionParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return Run{}, ErrNotFound
	}
	if err != nil {
		return Run{}, err
	}
	runs, err := s.describe(ctx, []storedRun{{row.TypingSession, row.PersonalBest}})
	if err != nil {
		return Run{}, err
	}
	return runs[0], nil
}

// Record returns the uploaded session of one of the user's runs, as JSON.
func (s *Service) Record(ctx context.Context, userID, id pgtype.UUID) (json.RawMessage, error) {
	packed, err := s.db.GetRecord(ctx, typingdb.GetRecordParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return unpack(packed)
}

// History returns a page of the user's runs, newest first, and the cursor of
// the next page ("" on the last one). An empty cursor asks for the first page.
func (s *Service) History(ctx context.Context, userID pgtype.UUID, cursor string) (runs []Run, next string, err error) {
	before, err := parseCursor(cursor)
	if err != nil {
		return nil, "", err
	}
	rows, err := s.db.ListSessions(ctx, typingdb.ListSessionsParams{
		UserID:     userID,
		BeforeTime: before.finishedAt,
		BeforeID:   before.id,
		MaxRows:    historyPageSize + 1, // one more tells whether there is a next page
	})
	if err != nil {
		return nil, "", err
	}
	if len(rows) > historyPageSize {
		rows = rows[:historyPageSize]
		last := rows[historyPageSize-1].TypingSession
		next = position{finishedAt: last.FinishedAt, id: last.ID}.cursor()
	}
	stored := make([]storedRun, len(rows))
	for i, row := range rows {
		stored[i] = storedRun{row.TypingSession, row.PersonalBest}
	}
	if runs, err = s.describe(ctx, stored); err != nil {
		return nil, "", err
	}
	return runs, next, nil
}

// position is a place in the history. Paging by position and not by page
// number keeps pages in step while new runs arrive on top.
type position struct {
	finishedAt pgtype.Timestamptz
	id         pgtype.UUID
}

func (p position) cursor() string {
	return p.finishedAt.Time.UTC().Format(time.RFC3339Nano) + "_" + p.id.String()
}

func parseCursor(cursor string) (position, error) {
	if cursor == "" { // before every run
		return position{
			finishedAt: pgtype.Timestamptz{InfinityModifier: pgtype.Infinity, Valid: true},
			id:         pgtype.UUID{Valid: true},
		}, nil
	}
	at, id, _ := strings.Cut(cursor, "_")
	var p position
	parsed, err := time.Parse(time.RFC3339Nano, at)
	if err != nil || p.id.Scan(id) != nil {
		return position{}, ErrInvalidCursor
	}
	p.finishedAt = pgtype.Timestamptz{Time: parsed, Valid: true}
	return p, nil
}

// storedRun is a run as Postgres returns it.
type storedRun struct {
	typingdb.TypingSession
	personalBest bool
}

// describe makes the rows what the API sends, and asks how the live races among
// them ended.
func (s *Service) describe(ctx context.Context, rows []storedRun) ([]Run, error) {
	var tickets []pgtype.UUID
	for _, row := range rows {
		if row.TicketID.Valid {
			tickets = append(tickets, row.TicketID)
		}
	}
	placings := map[pgtype.UUID]Placing{}
	if len(tickets) > 0 {
		var err error
		if placings, err = s.races.Placings(ctx, tickets); err != nil {
			return nil, err
		}
	}
	runs := make([]Run, len(rows))
	for i, row := range rows {
		run, err := row.run()
		if err != nil {
			return nil, err
		}
		if placing, ok := placings[row.TicketID]; ok {
			run.Race = &placing
		}
		runs[i] = run
	}
	return runs, nil
}

func (row storedRun) run() (Run, error) {
	run := Run{
		ID:         row.ID.String(),
		FinishedAt: row.FinishedAt.Time.UTC(),
		Mode: ingest.Mode{
			Activity:   model.Activity(row.Activity),
			CompleteOn: model.CompletionType(row.CompleteOn),
			Amount:     int(row.Amount),
			Difficulty: model.Difficulty{Punctuation: row.Punctuation, Numbers: row.Numbers, Uppercase: row.Uppercase},
		},
		Source:       text.PassageByID(row.PassageID.String).Source(),
		Verdict:      Verdict(row.Verdict),
		PersonalBest: row.personalBest,
	}
	if err := json.Unmarshal(row.Metrics, &run.Metrics); err != nil {
		return Run{}, fmt.Errorf("metrics of session %s: %w", run.ID, err)
	}
	return run, nil
}

func pack(session model.TypingSession) ([]byte, error) {
	var packed bytes.Buffer
	zw := gzip.NewWriter(&packed)
	if err := json.NewEncoder(zw).Encode(session); err != nil {
		return nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return packed.Bytes(), nil
}

func unpack(packed []byte) (json.RawMessage, error) {
	zr, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, err
	}
	return io.ReadAll(zr)
}
