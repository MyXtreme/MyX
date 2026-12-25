package metrics

import "github.com/MyXtreme/MyX/services/core/internal/typing/model"

type ProgressAnalysis struct {
	Reason     model.EndReason `json:"reason"`
	Completed  bool            `json:"completed"`  // reached its goal, not quit
	DurationMs int64           `json:"durationMs"` // what every speed was measured over
	TypedChars int             `json:"typedChars"` // characters in the text at the end
	Completion float64         `json:"completion"` // 0..1 toward the goal
}

// AnalyzeProgress ports analyzeProgress: how far the run got toward its
// goal (time or text). textLength is in UTF-16 units (JS text.length).
//
// TODO(port): packages/typing-core/src/metrics/progress.ts.
// `reached / goal`: both are ints here, so convert before dividing.
func AnalyzeProgress(header model.TypingSessionHeader, textLength int, final SpeedSample) ProgressAnalysis {
	return ProgressAnalysis{}
}
