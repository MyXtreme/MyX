package metrics

import "math"

// Intervals shorter than this say nothing about typing rhythm.
const minIntervalMs = 500

type ConsistencyAnalysis struct {
	Score     float64 `json:"score"` // 0..100, 100 = perfectly steady
	Variance  float64 `json:"variance"`
	MeanWpm   float64 `json:"meanWpm"` // mean of the momentary net speeds
	PeakWpm   float64 `json:"peakWpm"`
	Intervals int     `json:"intervals"` // how many momentary speeds were measured
}

// AnalyzeConsistency ports analyzeConsistency: how steady the momentary net
// speed stayed between samples.
func AnalyzeConsistency(samples []SpeedSample) ConsistencyAnalysis {
	var momentary []float64
	peak := 0.0
	for i := 1; i < len(samples); i++ {
		from, to := samples[i-1], samples[i]
		if to.ElapsedMs-from.ElapsedMs < minIntervalMs {
			continue
		}
		wpm := SpeedBetween(SpeedMetricDefs[WPM], from, to)
		momentary = append(momentary, wpm)
		peak = math.Max(peak, wpm)
	}

	// With one interval the variance is noise from rounding, not a spread.
	mean, variance := moments(momentary)
	if len(momentary) <= 1 {
		variance = 0
	}
	score := 100.0
	if mean > 0 {
		score = math.Max(0, 100*(1-math.Sqrt(variance)/mean))
	}
	return ConsistencyAnalysis{
		Score:     score,
		Variance:  variance,
		MeanWpm:   mean,
		PeakWpm:   peak,
		Intervals: len(momentary),
	}
}

// moments ports @myx/utils moments: the mean and population variance. The
// float64(x * x) conversions forbid fused multiply-add (see the package doc).
func moments(values []float64) (mean, variance float64) {
	if len(values) == 0 {
		return 0, 0
	}
	var sum, sumSquares float64
	for _, v := range values {
		sum += v
		sumSquares += float64(v * v)
	}
	count := float64(len(values))
	mean = sum / count
	return mean, math.Max(0, sumSquares/count-float64(mean*mean))
}
