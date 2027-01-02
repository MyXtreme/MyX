package ingest

import (
	"math"

	"github.com/MyXtreme/MyX/services/core/internal/typing/metrics"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

// Flag is a sign that a run was not typed by hand. A flagged run is stored
// but never counts as a best. Flags are kept with the run, so the limits
// below can be tuned on real ones, and are never sent to the client.
type Flag string

const (
	TooFast       Flag = "too-fast"       // faster than anyone types
	TooEven       Flag = "too-even"       // keys on a machine's rhythm
	Burst         Flag = "burst"          // text that arrives as if pasted
	ClockMismatch Flag = "clock-mismatch" // the two clocks disagree on the length
)

// The limits leave room: an honest run flagged by mistake loses its best.
const (
	// MaxWPM is more than anyone types: the fastest 15 s runs on record are a
	// little over 300.
	MaxWPM = 350

	// Key gaps vary by 25% or more even for steady typists; a script that
	// sleeps between keys stays within a few percent.
	minGapVariation = 0.1
	minGaps         = 20

	// Ten correct characters in a tenth of a second is 1200 WPM. Falling on
	// the keyboard is that quick, but not correct.
	burstKeys = 10
	burstMs   = 100

	// An honest computer can correct its wall clock during a run.
	maxClockDriftMs = 2000
)

// findFlags looks at the keys that were typed correctly: corrections, blocked
// keys and key repeat have a rhythm of their own.
func findFlags(s metrics.FinishedSession) []Flag {
	var typedAt []int64
	for _, key := range s.Body.KeyEvent {
		if key.Action == model.ActionInsert && key.Correct != nil && *key.Correct {
			typedAt = append(typedAt, key.ElapsedMs)
		}
	}
	elapsedMs := s.Body.TimeLine[len(s.Body.TimeLine)-1].ElapsedTimeMs

	flags := []Flag{}
	if isTooFast(len(typedAt), elapsedMs) {
		flags = append(flags, TooFast)
	}
	if isTooEven(typedAt) {
		flags = append(flags, TooEven)
	}
	if hasBurst(typedAt) {
		flags = append(flags, Burst)
	}
	if drift := s.EndTimestamp - s.StartTimestamp - elapsedMs; drift > maxClockDriftMs || drift < -maxClockDriftMs {
		flags = append(flags, ClockMismatch)
	}
	return flags
}

func isTooFast(characters int, elapsedMs int64) bool {
	words := float64(characters) / model.CharsPerWord
	return words*60_000 > MaxWPM*float64(elapsedMs)
}

// isTooEven compares the spread of the key gaps with their mean. Pauses are
// left out, or one stop would hide an otherwise mechanical run.
func isTooEven(typedAt []int64) bool {
	var gaps []float64
	sum := 0.0
	for i := 1; i < len(typedAt); i++ {
		if gap := typedAt[i] - typedAt[i-1]; gap <= model.PauseMs {
			gaps = append(gaps, float64(gap))
			sum += float64(gap)
		}
	}
	if len(gaps) < minGaps {
		return false
	}
	mean := sum / float64(len(gaps))
	variance := 0.0
	for _, gap := range gaps {
		variance += (gap - mean) * (gap - mean) / float64(len(gaps))
	}
	return math.Sqrt(variance) < minGapVariation*mean
}

func hasBurst(typedAt []int64) bool {
	for i := burstKeys - 1; i < len(typedAt); i++ {
		if typedAt[i]-typedAt[i-burstKeys+1] < burstMs {
			return true
		}
	}
	return false
}
