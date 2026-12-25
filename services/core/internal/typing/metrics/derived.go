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
//
// TODO(port): packages/typing-core/src/metrics/derived.ts.
// `speed.rawWpm` is speed[RawWPM] here; totals.Keystrokes() is keystrokesOf.
func DeriveCrossMetrics(speed SpeedValues, totals model.TypingCounters, engagement EngagementAnalysis, progress ProgressAnalysis) DerivedMetrics {
	return DerivedMetrics{}
}
