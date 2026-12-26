package metrics

import (
	"math"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

// burstWindowMs is fixed, so the bursts of any two stored runs compare. The
// client's window setting only shapes its own graph.
const burstWindowMs = 3000

// Details are the less-used numbers of a run, behind "More" in the metrics
// sheet. Only the server computes them.
type Details struct {
	DurationMs     int64   `json:"durationMs"` // what every speed was measured over
	StrictWPM      float64 `json:"strictWpm"`  // every mistake counted, even fixed ones
	BurstWPM       float64 `json:"burstWpm"`   // the fastest 3 s stretch, raw
	StrictAccuracy float64 `json:"strictAccuracy"`

	Errors      int `json:"errors"`      // every wrong key press, corrected or not
	Corrected   int `json:"corrected"`   // errors no longer in the text
	Uncorrected int `json:"uncorrected"` // errors still in the text
	// Only the types that occurred; never nil, so it encodes as {}.
	MistakesByType map[model.MistakeType]int `json:"mistakesByType"`

	Backspaces int `json:"backspaces"`
	PauseCount int `json:"pauseCount"` // idle stretches, AFK included
}

// ComputeDetails computes the details from the same samples and idle
// stretches as the summary.
func ComputeDetails(samples []SpeedSample, idle []IdleSegment, mistakes []model.Mistake) Details {
	final := FinalSample(samples)
	uncorrected := final.UncorrectedChars()

	byType := make(map[model.MistakeType]int)
	for _, m := range DetectTranspositions(mistakes) {
		byType[m.Type]++
	}

	return Details{
		DurationMs:     final.ElapsedMs,
		StrictWPM:      wpmBetween(Strict, OriginSample, final),
		BurstWPM:       burstWPM(samples),
		StrictAccuracy: accuracyBetween(Strict, OriginSample, final) * 100,
		Errors:         final.ErrorChars,
		Corrected:      max(final.ErrorChars-uncorrected, 0),
		Uncorrected:    uncorrected,
		MistakesByType: byType,
		Backspaces:     final.Backspaces,
		PauseCount:     len(idle),
	}
}

// burstWPM is the best raw speed over any window of about burstWindowMs.
func burstWPM(samples []SpeedSample) float64 {
	best := 0.0
	for i := 1; i < len(samples); i++ {
		from := nearestEarlierSample(samples, i, samples[i].ElapsedMs-burstWindowMs)
		best = math.Max(best, wpmBetween(Raw, from, samples[i]))
	}
	return best
}

// nearestEarlierSample is the sample nearest targetMs among those before
// beforeIndex, by binary search. The earlier one wins a tie.
func nearestEarlierSample(samples []SpeedSample, beforeIndex int, targetMs int64) SpeedSample {
	if targetMs <= 0 {
		return samples[0]
	}
	low, high := 0, beforeIndex-1
	for low < high {
		mid := (low + high + 1) / 2
		if samples[mid].ElapsedMs <= targetMs {
			low = mid
		} else {
			high = mid - 1
		}
	}
	if low < beforeIndex-1 {
		next := samples[low+1]
		if next.ElapsedMs-targetMs < targetMs-samples[low].ElapsedMs {
			return next
		}
	}
	return samples[low]
}
