// Package metrics computes the numbers the server stores for a run, in two
// parts with different owners:
//
//   - The Summary is shared. The client shows its own at once
//     (packages/typing-core/src/metrics) and the server recomputes it, so
//     every value must equal the TypeScript one exactly, bit for bit. Read
//     "Float parity" below before changing any of that arithmetic.
//   - The Details exist only here. The client shows them once the server
//     has answered, so they have no TypeScript version to match.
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

// AccuracyMode says which characters a speed counts (see speedFormulas.ts).
type AccuracyMode int

const (
	Raw      AccuracyMode = iota // everything typed, mistakes included
	Standard                     // the correct characters in the text
	Strict                       // the text, minus every mistake ever made
)

// clamp is @myx/utils clamp: Math.min(Math.max(value, min), max).
func clamp(value, lo, hi float64) float64 {
	return math.Min(math.Max(value, lo), hi)
}

func typedBetween(from, to SpeedSample) int { return to.TypedChars - from.TypedChars }
func textBetween(from, to SpeedSample) int  { return to.TextChars - from.TextChars }

// wordsPerMinute ports wordsPerMinute: standard words (five characters) per
// minute, 0 when no time passed.
func wordsPerMinute(characters int, ms int64) float64 {
	minutes := float64(ms) / 60000
	if minutes <= 0 {
		return 0
	}
	// float64 first: int / int would truncate.
	return math.Max(0, float64(characters)/model.CharsPerWord) / minutes
}

// accuracyBetween ports accuracyBetween: the 0..1 share of the counted
// characters that stand.
func accuracyBetween(mode AccuracyMode, from, to SpeedSample) float64 {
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

// wpmBetween ports wpmBetween: raw counts what was typed, the others the
// text.
func wpmBetween(mode AccuracyMode, from, to SpeedSample) float64 {
	characters := textBetween(from, to)
	if mode == Raw {
		characters = typedBetween(from, to)
	}
	return wordsPerMinute(characters, to.ElapsedMs-from.ElapsedMs) * accuracyBetween(mode, from, to)
}
