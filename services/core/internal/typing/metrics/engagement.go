package metrics

import "github.com/MyXtreme/MyX/services/core/internal/typing/model"

type EngagementAnalysis struct {
	PauseMs        float64 `json:"pauseMs"` // time in short pauses
	AfkMs          float64 `json:"afkMs"`   // time away from the keyboard
	PauseCount     int     `json:"pauseCount"`
	AveragePauseMs float64 `json:"averagePauseMs"`
}

// AnalyzeEngagement ports analyzeEngagement: time spent hesitating or away.
func AnalyzeEngagement(pauses []model.PauseSegment) EngagementAnalysis {
	var pauseMs, afkMs float64
	for _, segment := range pauses {
		duration := 0.0 // segment.durationMs ?? 0
		if segment.DurationMs != nil {
			duration = *segment.DurationMs
		}
		if segment.Type == model.AFK {
			afkMs += duration
		} else {
			pauseMs += duration
		}
	}

	pauseCount := len(pauses)
	average := 0.0
	if pauseCount > 0 {
		average = (pauseMs + afkMs) / float64(pauseCount)
	}
	return EngagementAnalysis{
		PauseMs:        pauseMs,
		AfkMs:          afkMs,
		PauseCount:     pauseCount,
		AveragePauseMs: average,
	}
}
