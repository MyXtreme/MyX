package metrics

type ConsistencyAnalysis struct {
	Score     float64 `json:"score"` // 0..100, 100 = perfectly steady
	Variance  float64 `json:"variance"`
	MeanWpm   float64 `json:"meanWpm"` // mean of the momentary net speeds
	PeakWpm   float64 `json:"peakWpm"`
	Intervals int     `json:"intervals"` // how many momentary speeds were measured
}

// AnalyzeConsistency ports analyzeConsistency: how steady the momentary net
// speed stayed between samples.
//
// TODO(port): packages/typing-core/src/metrics/consistency.ts, and
// `moments` from packages/utils/src/stats.ts as an unexported helper here.
// moments is where fused multiply-add can bite: write
// `sumSquares += float64(v * v)` and `float64(mean * mean)` (see the package
// doc, "Float parity").
func AnalyzeConsistency(samples []SpeedSample) ConsistencyAnalysis {
	return ConsistencyAnalysis{}
}
