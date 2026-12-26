package metrics

import (
	"math"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

const (
	// Intervals shorter than this say nothing about typing rhythm.
	minIntervalMs = 500
	// Nor does an interval that was almost all idle.
	minActiveMs = 250
)

// consistencyOf ports consistencyOf: how even the typing was while typing,
// 0..100, from the spread of the raw speed between samples. Raw speed, so
// fixing a mistake doesn't lower it; pauses are left out whole, because they
// have their own figures. nil when the run is too short to tell.
func consistencyOf(samples []SpeedSample, idle []IdleSegment) *float64 {
	// An idle segment starts a threshold into its gap. Leave out the whole
	// gap, or those first milliseconds would count as very slow typing.
	gaps := make([]IdleSegment, len(idle))
	for i, segment := range idle {
		segment.StartMs -= model.PauseMs
		gaps[i] = segment
	}

	var speeds []float64
	for i := 1; i < len(samples); i++ {
		from, to := samples[i-1], samples[i]
		intervalMs := to.ElapsedMs - from.ElapsedMs
		if intervalMs < minIntervalMs {
			continue
		}
		activeMs := intervalMs - idleMsBetween(gaps, from.ElapsedMs, to.ElapsedMs)
		if activeMs < minActiveMs {
			continue
		}
		speeds = append(speeds, wordsPerMinute(typedBetween(from, to), activeMs))
	}

	mean, variance := moments(speeds)
	if len(speeds) < 2 || mean <= 0 {
		return nil
	}
	return new(math.Max(0, 100*(1-math.Sqrt(variance)/mean)))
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
