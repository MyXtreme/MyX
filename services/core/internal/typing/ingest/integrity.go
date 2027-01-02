package ingest

import (
	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
	"github.com/MyXtreme/MyX/services/core/internal/typing/metrics"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/recording"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
)

const (
	UnknownMode     metrics.SessionProblem = "unknown-mode"
	WrongText       metrics.SessionProblem = "wrong-text"
	NotCompleted    metrics.SessionProblem = "not-completed"
	EventOutsideRun metrics.SessionProblem = "event-outside-run"
)

// Mode is what was typed, without the settings that didn't apply. Only runs
// of the same mode compare.
type Mode struct {
	Activity   model.Activity       `json:"activity"`
	CompleteOn model.CompletionType `json:"completeOn"`
	Amount     int                  `json:"amount"` // seconds or words, as CompleteOn says
	Difficulty model.Difficulty     `json:"difficulty"`
}

func modeOf(h model.TypingSessionHeader) Mode {
	c := h.Configuration
	amount := c.WordRange
	if c.CompleteOn == model.TimeEnd {
		amount = c.Duration
	}
	return Mode{Activity: h.Activity, CompleteOn: c.CompleteOn, Amount: amount, Difficulty: c.Difficulty}
}

// How long a test can be. The client keeps to the same: TEST_LENGTHS in
// packages/typing-core/src/defaults.ts. To allow more, deploy it here first: a
// refused run is not sent again.
const (
	minSeconds, maxSeconds = 5, 600
	minWords, maxWords     = 5, 500
)

// Valid reports whether a test can have the mode's length.
func (m Mode) Valid() bool {
	switch m.CompleteOn {
	case model.TimeEnd:
		return minSeconds <= m.Amount && m.Amount <= maxSeconds
	case model.TextEnd:
		return minWords <= m.Amount && m.Amount <= maxWords
	}
	return false
}

// findIntegrityProblem checks that the parts of a well-formed session fit
// together, or returns "". Whether the key log explains them is Verify's job.
func findIntegrityProblem(s metrics.FinishedSession) metrics.SessionProblem {
	config := s.Header.Configuration
	if !modeOf(s.Header).Valid() {
		return UnknownMode
	}
	if config.CompleteOn == model.TextEnd {
		passage := jsstr.From(s.Text)
		if len(text.TextWords(passage)) != config.WordRange {
			return WrongText
		}
		if s.Header.Reason == model.EndText && !recording.CompletesText(passage, jsstr.From(s.Typed)) {
			return NotCompleted
		}
	}
	if !keysWithinRun(s) {
		return EventOutsideRun
	}
	return ""
}

// keysWithinRun: the last snapshot is taken when the run stops, so no key
// comes after it. In a timed run no typed key comes after the time is up
// either. Speeds are measured over the duration, so one that did would be
// free speed.
func keysWithinRun(s metrics.FinishedSession) bool {
	end := s.Body.TimeLine[len(s.Body.TimeLine)-1].ElapsedTimeMs
	typingEnd := end
	if s.Header.Configuration.CompleteOn == model.TimeEnd {
		typingEnd = min(end, int64(s.Header.Configuration.Duration)*1000)
	}
	for _, key := range s.Body.KeyEvent {
		if key.ElapsedMs > end || (key.ElapsedMs > typingEnd && key.Action != model.ActionShortcut) {
			return false
		}
	}
	return true
}
