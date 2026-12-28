// Package profile keeps what a user saved about themselves: for now, the
// preferences their browsers share.
package profile

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MyXtreme/MyX/services/core/internal/profile/profiledb"
)

// preferenceKeys are the documents an account can hold, as in openapi.yaml.
// A fixed set also limits how much one account can store.
var preferenceKeys = map[string]bool{
	"shell.preferences":   true,
	"myxtype.typingPrefs": true,
}

// ErrInvalidPreference is a document the server does not store.
var ErrInvalidPreference = errors.New("a preference needs a known key, a JSON object and the time it changed")

// Preference is one saved document. The value is opaque here: clients
// sanitize what they read.
type Preference struct {
	Value     json.RawMessage
	UpdatedAt time.Time
}

// Service holds the profile rules. HTTP lives in Handler.
type Service struct {
	db *profiledb.Queries
}

// NewService builds the service.
func NewService(pool *pgxpool.Pool) *Service {
	return &Service{db: profiledb.New(pool)}
}

// Preferences returns the user's saved documents by key.
func (s *Service) Preferences(ctx context.Context, userID pgtype.UUID) (map[string]Preference, error) {
	rows, err := s.db.ListPreferences(ctx, userID)
	if err != nil {
		return nil, err
	}
	saved := make(map[string]Preference, len(rows))
	for _, row := range rows {
		saved[row.Key] = Preference{Value: row.Value, UpdatedAt: row.UpdatedAt.Time}
	}
	return saved, nil
}

// PutPreference saves one document, unless a newer one is already stored.
func (s *Service) PutPreference(ctx context.Context, userID pgtype.UUID, key string, p Preference) error {
	if !preferenceKeys[key] || !isObject(p.Value) || p.UpdatedAt.IsZero() {
		return ErrInvalidPreference
	}
	err := s.db.PutPreference(ctx, profiledb.PutPreferenceParams{
		UserID:    userID,
		Key:       key,
		Value:     p.Value,
		UpdatedAt: pgtype.Timestamptz{Time: p.UpdatedAt, Valid: true},
	})
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok && strings.HasPrefix(pgErr.Code, dataException) {
		return ErrInvalidPreference
	}
	return err
}

// dataException is the class of Postgres errors about a value itself. JSONB
// refuses some valid JSON, such as "\u0000" or a number too large to store.
const dataException = "22"

// isObject tells an object from any other JSON value. The bytes are already
// known to be valid JSON, so the first one is enough.
func isObject(value json.RawMessage) bool {
	return bytes.HasPrefix(bytes.TrimSpace(value), []byte("{"))
}
