package ingest

import (
	"slices"

	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
	"github.com/MyXtreme/MyX/services/core/internal/typing/metrics"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/recording"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
)

// What the apps offer: durations and wordRanges in
// apps/myxtype/src/features/activities/activities.ts. Every activity offers
// the same until one gets its own. Add a value here, and deploy, before the
// client offers it: a refused run is not sent again.
var (
	durations  = []int{15, 30, 60}
	wordRanges = []int{25, 50, 100}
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

// findIntegrityProblem checks that the parts of a well-formed session fit
// together, or returns "". Whether the key log explains them is Verify's job.
func findIntegrityProblem(s metrics.FinishedSession) metrics.SessionProblem {
	config := s.Header.Configuration

	if config.CompleteOn == model.TimeEnd {
		if !slices.Contains(durations, config.Duration) {
			return UnknownMode
		}
	} else {
		if !slices.Contains(wordRanges, config.WordRange) {
			return UnknownMode
		}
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
