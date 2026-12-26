package metrics

import (
	"math"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

type ProgressAnalysis struct {
	Reason     model.EndReason `json:"reason"`
	Completed  bool            `json:"completed"`  // reached its goal, not quit
	DurationMs int64           `json:"durationMs"` // what every speed was measured over
	TypedChars int             `json:"typedChars"` // characters in the text at the end
	Completion float64         `json:"completion"` // 0..1 toward the goal
}

// AnalyzeProgress ports analyzeProgress: how far the run got toward its
// goal (time or text). textLength is in UTF-16 units (JS text.length).
func AnalyzeProgress(header model.TypingSessionHeader, textLength int, final SpeedSample) ProgressAnalysis {
	completed := header.Reason == model.EndTime || header.Reason == model.EndText
	config := header.Configuration

	// Goal and reached in the test's own unit: characters or milliseconds.
	var goal, reached float64
	if config.CompleteOn == model.TextEnd {
		goal, reached = float64(textLength), float64(final.TextChars)
	} else {
		goal, reached = float64(config.Duration)*1000, float64(final.ElapsedMs)
	}

	var completion float64
	switch {
	case goal > 0:
		completion = math.Min(reached/goal, 1)
	case completed:
		completion = 1
	}

	return ProgressAnalysis{
		Reason:     header.Reason,
		Completed:  completed,
		DurationMs: final.ElapsedMs,
		TypedChars: final.TextChars,
		Completion: completion,
	}
}
