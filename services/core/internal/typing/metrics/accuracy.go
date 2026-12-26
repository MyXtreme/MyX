package metrics

import "github.com/MyXtreme/MyX/services/core/internal/typing/model"

type AccuracyErrors struct {
	Total       int `json:"total"`       // every wrong key press, corrected or not
	Corrected   int `json:"corrected"`   // errors no longer in the text
	Uncorrected int `json:"uncorrected"` // errors still in the text
	// Only the types that occurred (TS Partial<Record>). Must not be nil:
	// a nil map marshals as null, the TS writes {}.
	ByType map[model.MistakeType]int `json:"byType"`
}

type AccuracyMetrics struct {
	Standard float64        `json:"standard"`
	Strict   float64        `json:"strict"` // % of typed characters that were never wrong
	Errors   AccuracyErrors `json:"errors"`
}

// AnalyzeAccuracy ports analyzeAccuracy: accuracy at the end of the run,
// from the final sample and the mistakes.
func AnalyzeAccuracy(final SpeedSample, mistakes []model.Mistake) AccuracyMetrics {
	uncrt := final.UncorrectedChars()
	accErr := AccuracyErrors{Total: final.ErrorChars, Corrected: max(final.ErrorChars-uncrt, 0), Uncorrected: uncrt, ByType: make(map[model.MistakeType]int)}
	for _, m := range mistakes {
		accErr.ByType[m.Type]++
	}
	return AccuracyMetrics{
		Standard: AccuracyBetween(Standard, OriginSample, final) * 100,
		Strict:   AccuracyBetween(Strict, OriginSample, final) * 100,
		Errors:   accErr,
	}
}
