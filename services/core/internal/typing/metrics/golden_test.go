package metrics

import (
	"errors"
	"sort"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/typingtest"
)

// Phase 1 is done for metrics/ when this passes: every fixture's
// *.metrics.json is reproduced exactly, float bits included.
//
// Each top-level section is its own subtest, so the output reads as a
// checklist: `go test ./internal/typing/metrics -run Golden/.*/accuracy`.
func TestGoldenMetrics(t *testing.T) {
	for _, fx := range typingtest.Load(t) {
		t.Run(fx.Name, func(t *testing.T) {
			metrics := ComputeMetrics(finished(fx.Session), DefaultSpeedWindows)
			got, ok := typingtest.AsJSON(t, metrics).(map[string]any)
			if !ok {
				t.Fatal("metrics did not encode as a JSON object")
			}
			for _, section := range sortedKeys(fx.Metrics) {
				t.Run(section, func(t *testing.T) {
					if diff := cmp.Diff(fx.Metrics[section], got[section]); diff != "" {
						t.Errorf("mismatch (-want +got):\n%s", diff)
					}
				})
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

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
