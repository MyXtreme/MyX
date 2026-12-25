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

// TODO(port): every function below, from recording/counters.ts.

func CountOtherKey(c model.TypingCounters) model.TypingCounters {
	return c
}

func CountInsert(c model.TypingCounters, isCorrect, blocked bool) model.TypingCounters {
	return c
}

func CountSpace(c model.TypingCounters, skipped int) (model.TypingCounters, TextDelta) {
	return c, TextDelta{}
}

// CountDelete takes nil when nothing was deleted (TS: undefined).
func CountDelete(c model.TypingCounters, removed *TextDelta) model.TypingCounters {
	return c
}

func Summarize(c model.TypingCounters) model.TypingSessionSummary {
	return model.TypingSessionSummary{}
}
