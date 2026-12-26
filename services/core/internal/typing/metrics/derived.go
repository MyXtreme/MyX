package metrics

import "github.com/MyXtreme/MyX/services/core/internal/typing/model"

type DerivedMetrics struct {
	UncorrectedCostWpm  float64 `json:"uncorrectedCostWpm"`  // raw - net
	CorrectedCostWpm    float64 `json:"correctedCostWpm"`    // net - strict
	CorrectionRate      float64 `json:"correctionRate"`      // backspaces per typed character
	KeystrokeEfficiency float64 `json:"keystrokeEfficiency"` // typed characters among all key presses
	ActiveShare         float64 `json:"activeShare"`         // share of the test not paused or away
}

// DeriveCrossMetrics ports deriveCrossMetrics: figures that combine speed,
// counters, engagement and progress.
func DeriveCrossMetrics(speed SpeedValues, totals model.TypingCounters, engagement EngagementAnalysis, progress ProgressAnalysis) DerivedMetrics {
	keystrokes := totals.Keystrokes()

	correctionRate := 0.0
	if totals.TypedChars > 0 {
		correctionRate = float64(totals.Backspaces) / float64(totals.TypedChars)
	}
	efficiency := 1.0
	if keystrokes > 0 {
		efficiency = float64(totals.TypedChars) / float64(keystrokes)
	}
	activeShare := 1.0
	if progress.DurationMs > 0 {
		// Same order as the TS: (pause + afk) / duration, then 1 - that.
		away := (engagement.PauseMs + engagement.AfkMs) / float64(progress.DurationMs)
		activeShare = clamp(1-away, 0, 1)
	}

	return DerivedMetrics{
		UncorrectedCostWpm:  speed[RawWPM] - speed[WPM],
		CorrectedCostWpm:    speed[WPM] - speed[StrictWPM],
		CorrectionRate:      correctionRate,
		KeystrokeEfficiency: efficiency,
		ActiveShare:         activeShare,
	}
}
