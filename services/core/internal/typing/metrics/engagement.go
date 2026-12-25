package metrics

import "github.com/MyXtreme/MyX/services/core/internal/typing/model"

type EngagementAnalysis struct {
	PauseMs        float64 `json:"pauseMs"` // time in short pauses
	AfkMs          float64 `json:"afkMs"`   // time away from the keyboard
	PauseCount     int     `json:"pauseCount"`
	AveragePauseMs float64 `json:"averagePauseMs"`
}

// AnalyzeEngagement ports analyzeEngagement: time spent hesitating or away.
//
// TODO(port): packages/typing-core/src/metrics/engagement.ts.
// `segment.durationMs ?? 0`: DurationMs is a *float64, nil for null.
func AnalyzeEngagement(pauses []model.PauseSegment) EngagementAnalysis {
	return EngagementAnalysis{}
}
