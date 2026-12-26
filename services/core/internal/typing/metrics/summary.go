package metrics

import "github.com/MyXtreme/MyX/services/core/internal/typing/model"

// Summary ports RunSummary (metrics/summary.ts): the numbers that describe a
// run, computed on both sides. Every percentage is on a 0..100 scale.
type Summary struct {
	WPM      float64 `json:"wpm"`
	RawWPM   float64 `json:"rawWpm"`
	Accuracy float64 `json:"accuracy"`
	// null when the run is too short to tell.
	Consistency   *float64 `json:"consistency"`
	PausedPercent float64  `json:"pausedPercent"`
	AFKPercent    float64  `json:"afkPercent"`
}

// ComputeSummary ports computeSummary.
func ComputeSummary(samples []SpeedSample, idle []IdleSegment) Summary {
	final := FinalSample(samples)
	percentOfRun := func(ms int64) float64 {
		if final.ElapsedMs <= 0 {
			return 0
		}
		return float64(ms) / float64(final.ElapsedMs) * 100
	}

	return Summary{
		WPM:           wpmBetween(Standard, OriginSample, final),
		RawWPM:        wpmBetween(Raw, OriginSample, final),
		Accuracy:      accuracyBetween(Standard, OriginSample, final) * 100,
		Consistency:   consistencyOf(samples, idle),
		PausedPercent: percentOfRun(idleMsOf(idle, model.Pause)),
		AFKPercent:    percentOfRun(idleMsOf(idle, model.AFK)),
	}
}
