package metrics

import (
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/typingtest"
)

var update = flag.Bool("update", false, "rewrite testdata/*.details.json")

// The summary is computed on both sides: every fixture's *.summary.json,
// written by the TypeScript tests, is reproduced exactly, float bits
// included.
func TestSummaryMatchesTheClient(t *testing.T) {
	for _, fx := range typingtest.Load(t) {
		t.Run(fx.Name, func(t *testing.T) {
			got := typingtest.AsJSON(t, ComputeMetrics(finished(fx.Session)).Summary)
			if diff := cmp.Diff(fx.Summary, got); diff != "" {
				t.Errorf("mismatch (-client +server):\n%s", diff)
			}
		})
	}
}

// The details exist only here, so this package owns their golden files. After
// an intended change, run `go test ./internal/typing/metrics -update` and
// review the diff.
func TestGoldenDetails(t *testing.T) {
	for _, fx := range typingtest.Load(t) {
		t.Run(fx.Name, func(t *testing.T) {
			details := ComputeMetrics(finished(fx.Session)).Details
			path := filepath.Join("testdata", fx.Name+".details.json")
			if *update {
				raw, err := json.MarshalIndent(details, "", "  ")
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, append(raw, '\n'), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var want any
			if err := json.Unmarshal(raw, &want); err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(want, typingtest.AsJSON(t, details)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestValidateSessionAcceptsFixtures(t *testing.T) {
	for _, fx := range typingtest.Load(t) {
		t.Run(fx.Name, func(t *testing.T) {
			got, err := ValidateSession(fx.Session)
			if err != nil {
				t.Fatalf("ValidateSession: %v", err)
			}
			if diff := cmp.Diff(finished(fx.Session), got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestValidateSessionProblems(t *testing.T) {
	base := typingtest.Load(t)[0].Session
	tests := []struct {
		want   SessionProblem
		breaks func(s *model.TypingSession)
	}{
		{NoTimestamps, func(s *model.TypingSession) { s.Header.EndTimestamp = nil }},
		{TooShort, func(s *model.TypingSession) {
			end := *s.Header.StartTimestamp + MinSessionMs - 1
			s.Header.EndTimestamp = &end
		}},
		{ForceExit, func(s *model.TypingSession) { s.Header.Reason = model.EndForceExit }},
		{NoKeystrokes, func(s *model.TypingSession) { s.Body.Summary.Gross.TotalKeyPresses = 0 }},
		{IncompleteData, func(s *model.TypingSession) { s.Body.Text = nil }},
		{NoSamples, func(s *model.TypingSession) { s.Body.TimeLine = nil }},
		{UnsupportedVersion, func(s *model.TypingSession) { s.Header.RecordVersion = 0 }},
		{InvalidActivity, func(s *model.TypingSession) { s.Header.Activity = "" }},
		{InvalidReason, func(s *model.TypingSession) { s.Header.Reason = model.EndTime }},
		{InvalidConfiguration, func(s *model.TypingSession) { s.Header.Configuration = model.TypingConfiguration{} }},
		{NoKeystrokes, func(s *model.TypingSession) { s.Body.KeyEvent = nil }},
		{IncompleteData, func(s *model.TypingSession) { s.Body.PauseEvent = nil }},
		{BadTimeline, func(s *model.TypingSession) { // a hole in the middle
			s.Body.TimeLine = append(s.Body.TimeLine[:1], s.Body.TimeLine[5:]...)
		}},
		{BadTimeline, func(s *model.TypingSession) { // padded with extra snapshots
			last := s.Body.TimeLine[len(s.Body.TimeLine)-1]
			s.Body.TimeLine = append(s.Body.TimeLine, last, last, last)
		}},
		{InvalidEvent, func(s *model.TypingSession) { s.Body.KeyEvent[0].Action = "paste" }},
		{InvalidEvent, func(s *model.TypingSession) { s.Body.KeyEvent[0].Key = "whole words" }},
		{NoTimestamps, func(s *model.TypingSession) { s.Header.StartTimestamp = new(int64(0)) }},
		{TooLarge, func(s *model.TypingSession) { s.Body.Text = new(strings.Repeat("a ", maxTextBytes)) }},
		{TooLarge, func(s *model.TypingSession) { s.Body.KeyEvent = make([]model.KeyStroke, MaxKeys+1) }},
	}
	for _, tt := range tests {
		t.Run(string(tt.want), func(t *testing.T) {
			var s model.TypingSession
			typingtest.Recode(t, base, &s) // a deep copy, so base stays intact
			tt.breaks(&s)

			_, err := ValidateSession(s)
			var invalid *InvalidSessionError
			if !errors.As(err, &invalid) || invalid.Problem != tt.want {
				t.Errorf("ValidateSession = %v, want problem %q", err, tt.want)
			}
		})
	}
}

// finished builds the FinishedSession straight from a fixture, so the
// metrics test doesn't depend on ValidateSession being ported first.
func finished(s model.TypingSession) FinishedSession {
	return FinishedSession{
		TypingSession:  s,
		ID:             *s.Header.ID,
		StartTimestamp: *s.Header.StartTimestamp,
		EndTimestamp:   *s.Header.EndTimestamp,
		Text:           *s.Body.Text,
		Typed:          *s.Body.Typed,
	}
}
