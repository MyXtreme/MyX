package recording

import "github.com/MyXtreme/MyX/services/core/internal/typing/model"

// Pure counter transitions (recording/counters.ts). Each takes the counters
// by value and returns the new ones: Go structs are copied on assignment,
// so no `{...counters}` spread is needed.

// TextDelta is what one raw character added to the net text, so a
// backspace can undo it.
type TextDelta struct {
	TextChars    int
	CorrectChars int
}

// CountOtherKey counts a shortcut, a non-character key or an ignored key.
func CountOtherKey(c model.TypingCounters) model.TypingCounters {
	c.OtherKeys++
	return c
}

// CountInsert counts an inserted key. A blocked key counts as pressed but
// never enters the text.
func CountInsert(c model.TypingCounters, isCorrect, blocked bool) model.TypingCounters {
	c.TypedChars++
	if !isCorrect {
		c.ErrorChars++
	}
	if blocked {
		return c
	}
	c.TextChars++
	if isCorrect {
		c.CorrectChars++
	}
	return c
}

// CountSpace counts a space that ends a word. Every letter it skips enters
// the text as a wrong character (net) and counts as an error (gross). The
// space itself is always correct.
func CountSpace(c model.TypingCounters, skipped int) (model.TypingCounters, TextDelta) {
	delta := TextDelta{TextChars: 1 + skipped, CorrectChars: 1}
	c.TypedChars++
	c.ErrorChars += skipped
	c.TextChars += delta.TextChars
	c.CorrectChars += delta.CorrectChars
	return c, delta
}

// CountDelete counts a backspace. removed is what the deleted character had
// added to the text, nil when nothing was deleted (TS: undefined). The key
// that typed it was still pressed, so TypedChars stays.
func CountDelete(c model.TypingCounters, removed *TextDelta) model.TypingCounters {
	c.Backspaces++
	if removed != nil {
		c.TextChars -= removed.TextChars
		c.CorrectChars -= removed.CorrectChars
	}
	return c
}

// Summarize ports summarize: the session summary from the final counters.
func Summarize(c model.TypingCounters) model.TypingSessionSummary {
	var s model.TypingSessionSummary
	s.Net.TotalChars = c.TextChars
	s.Net.CorrectChars = c.CorrectChars
	s.Net.IncorrectChars = c.UncorrectedChars()
	s.Gross.TotalKeyPresses = c.TypedChars
	s.Gross.TotalBackspaces = c.Backspaces
	return s
}
