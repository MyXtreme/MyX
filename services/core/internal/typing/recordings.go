package typing

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
	"github.com/MyXtreme/MyX/services/core/internal/typing/typingdb"
)

const (
	// maxOpponents is how many recordings somebody races who is alone.
	maxOpponents = 3
	// averageSpeed stands in for the speed of somebody who has no runs: 40 WPM.
	averageSpeed = 40
)

// Recording is an earlier run on a quote or story, for somebody else to race.
type Recording struct {
	UserID pgtype.UUID // whose run it was
	Keys   []model.KeyStroke
}

// Opponents finds somebody to race for a user who is alone: a quote or story of
// that length which others have typed, one the user doesn't know if possible,
// and their runs nearest to the user's own speed. Without any it returns nil. A
// guest is no user.
func (s *Service) Opponents(ctx context.Context, userID pgtype.UUID, length text.Length) (*text.Passage, []Recording, error) {
	speed := 0.0
	if userID.Valid {
		var err error
		if speed, err = s.db.UsualSpeed(ctx, userID); err != nil {
			return nil, nil, err
		}
	}
	if speed == 0 {
		speed = averageSpeed
	}
	typed, err := s.db.ListTypedPassages(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	for _, id := range typed {
		passage := text.PassageByID(id)
		if passage == nil || passage.Length() != length {
			continue
		}
		recordings, err := s.recordings(ctx, passage, userID, speed)
		if err != nil || len(recordings) > 0 {
			return passage, recordings, err
		}
	}
	return nil, nil, nil
}

func (s *Service) recordings(ctx context.Context, passage *text.Passage, userID pgtype.UUID, speed float64) ([]Recording, error) {
	rows, err := s.db.ListRecordings(ctx, typingdb.ListRecordingsParams{
		PassageID: passageID(passage), UserID: userID, Speed: speed, MaxRows: maxOpponents,
	})
	if err != nil {
		return nil, err
	}
	var recordings []Recording
	for _, row := range rows {
		record, err := unpack(row.Record)
		if err != nil {
			return nil, err
		}
		var session model.TypingSession
		if err := json.Unmarshal(record, &session); err != nil {
			return nil, err
		}
		if session.Header.Reason == model.EndText { // one cut short never gets to the end
			recordings = append(recordings, Recording{UserID: row.UserID, Keys: session.Body.KeyEvent})
		}
	}
	return recordings, nil
}

// Settings is what a user decided about their runs.
type Settings struct {
	Recordings bool `json:"recordings"` // whether others may race their earlier runs
}

// Settings returns the user's settings, or the defaults.
func (s *Service) Settings(ctx context.Context, userID pgtype.UUID) (Settings, error) {
	recordings, err := s.db.SharesRecordings(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Settings{Recordings: true}, nil
	}
	return Settings{Recordings: recordings}, err
}

// SaveSettings replaces the user's settings.
func (s *Service) SaveSettings(ctx context.Context, userID pgtype.UUID, settings Settings) error {
	return s.db.ShareRecordings(ctx, typingdb.ShareRecordingsParams{UserID: userID, Recordings: settings.Recordings})
}
