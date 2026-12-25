// Package metrics ports packages/typing-core/src/metrics: the authoritative
// numbers the server stores for a run. Every result must equal the
// TypeScript one exactly, bit for bit, so read "Float parity" below before
// changing any arithmetic.
//
// # Float parity
//
// JS numbers and Go float64 are the same IEEE-754 doubles, and + - * / and
// sqrt are correctly rounded in both. The same operations in the same
// order therefore give the same bits. What breaks parity:
//
//   - Integer division. In Go, 7/2 == 3 when both sides are ints. Convert
//     to float64 *before* dividing wherever JS divided.
//   - Reordering. (a+b)+c and a+(b+c) can differ in the last bit. Keep the
//     TS order, even where a rewrite looks equivalent.
//   - Fused multiply-add. On arm64 (Apple silicon, Graviton) the Go compiler
//     may compute x*y+z in one rounding, where JS rounds twice. Wrap the
//     product in an explicit conversion, float64(x*y)+z, to forbid fusing.
//     amd64 and 386 don't fuse by default, so a bug here shows up only on
//     arm64 machines.
//   - Math.round. JS rounds .5 toward +Infinity; Go's math.Round rounds it
//     away from zero, so they differ for -0.5. Nothing here rounds today
//     (the client rounded the times before upload), but keep it in mind.
package metrics

import (
	"math"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

// SpeedUnit is what a speed counts per minute.
type SpeedUnit int

const (
	StandardWord SpeedUnit = iota // characters / 5
	RealWord                      // words actually completed in the text
	Character                     // characters (CPM)
	Keystroke                     // every physical key (KPM)
)

// AccuracyMode says which characters a speed counts (see speedFormulas.ts).
type AccuracyMode int

const (
	Raw AccuracyMode = iota
	Standard
	Strict
)

type SpeedScope int

const (
	Cumulative SpeedScope = iota // from the start up to now
	Rolling                      // over the last rollingWindowSec
	Peak                         // the best burstWindowSec stretch so far
)

type SpeedMetricDef struct {
	Name     string // the JSON key
	Unit     SpeedUnit
	Accuracy AccuracyMode
	Scope    SpeedScope
}

// SpeedMetricID indexes the speed metrics. TS uses an object's keys
// (SPEED_METRICS) as the list of metrics; Go uses an enum made with iota,
// and arrays sized by it, so "every metric has a value" is checked by the
// compiler.
type SpeedMetricID int

const (
	WPM SpeedMetricID = iota
	StrictWPM
	RealWPM
	StrictRealWPM
	RawWPM
	RealRawWPM
	CPM
	StrictCPM
	RawCPM
	KPM
	RollingWPM
	RollingRawWPM
	BurstWPM
	numSpeedMetrics
)

// SpeedMetricDefs is SPEED_METRICS, in the same (series key) order.
var SpeedMetricDefs = [numSpeedMetrics]SpeedMetricDef{
	WPM:           {"wpm", StandardWord, Standard, Cumulative},
	StrictWPM:     {"strictWpm", StandardWord, Strict, Cumulative},
	RealWPM:       {"realWpm", RealWord, Standard, Cumulative},
	StrictRealWPM: {"strictRealWpm", RealWord, Strict, Cumulative},
	RawWPM:        {"rawWpm", StandardWord, Raw, Cumulative},
	RealRawWPM:    {"realRawWpm", RealWord, Raw, Cumulative},
	CPM:           {"cpm", Character, Standard, Cumulative},
	StrictCPM:     {"strictCpm", Character, Strict, Cumulative},
	RawCPM:        {"rawCpm", Character, Raw, Cumulative},
	KPM:           {"kpm", Keystroke, Raw, Cumulative},
	RollingWPM:    {"rollingWpm", StandardWord, Standard, Rolling},
	RollingRawWPM: {"rollingRawWpm", StandardWord, Raw, Rolling},
	BurstWPM:      {"burstWpm", StandardWord, Raw, Peak},
}

type SpeedWindows struct {
	RollingWindowSec float64 `json:"rollingWindowSec"`
	BurstWindowSec   float64 `json:"burstWindowSec"`
}

// DefaultSpeedWindows is DEFAULT_SPEED_METRICS_CONFIG.windows.
var DefaultSpeedWindows = SpeedWindows{RollingWindowSec: 5, BurstWindowSec: 3}

// clamp is @myx/utils clamp: Math.min(Math.max(value, min), max).
func clamp(value, lo, hi float64) float64 {
	return math.Min(math.Max(value, lo), hi)
}

func typedBetween(from, to SpeedSample) int { return to.TypedChars - from.TypedChars }
func textBetween(from, to SpeedSample) int  { return to.TextChars - from.TextChars }

// unitsBetween: raw speeds count what was typed; the others count the text.
func unitsBetween(def SpeedMetricDef, from, to SpeedSample) float64 {
	characters := textBetween(from, to)
	if def.Accuracy == Raw {
		characters = typedBetween(from, to)
	}
	switch def.Unit {
	case StandardWord:
		// float64 first: int / int would truncate.
		return float64(characters) / model.CharsPerWord
	case RealWord:
		return float64(to.Words - from.Words)
	case Character:
		return float64(characters)
	default: // Keystroke
		return float64(to.Keystrokes() - from.Keystrokes())
	}
}

// AccuracyBetween ports accuracyBetween: the 0..1 share of the counted
// characters that stand.
func AccuracyBetween(mode AccuracyMode, from, to SpeedSample) float64 {
	if mode == Raw {
		return 1
	}
	var penalty, base int
	if mode == Strict {
		penalty, base = to.ErrorChars-from.ErrorChars, typedBetween(from, to)
	} else {
		penalty, base = to.UncorrectedChars()-from.UncorrectedChars(), textBetween(from, to)
	}
	if base <= 0 {
		return 1
	}
	return clamp(1-float64(max(penalty, 0))/float64(base), 0, 1)
}

// SpeedBetween ports speedBetween: units per minute between two samples,
// scaled by the formula's accuracy.
func SpeedBetween(def SpeedMetricDef, from, to SpeedSample) float64 {
	minutes := float64(to.ElapsedMs-from.ElapsedMs) / 60000
	if minutes <= 0 {
		return 0
	}
	units := math.Max(0, unitsBetween(def, from, to))
	return (units / minutes) * AccuracyBetween(def.Accuracy, from, to)
}
