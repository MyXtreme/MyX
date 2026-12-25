package recording

import "github.com/MyXtreme/MyX/services/core/internal/typing/model"

// StreakState is what the classifier remembers between keys
// (MistakeStreakState). TS uses null for "no character yet"; here "" means
// the same, which is safe because a key is never an empty string.
type StreakState struct {
	LastTypedChar         string
	LastStrokeCorrect     bool
	LastIncorrectChar     string
	ConsecutiveErrorCount int
}

// InitialStreakState is not the zero value: LastStrokeCorrect starts true.
func InitialStreakState() StreakState {
	return StreakState{LastStrokeCorrect: true}
}

type ClassifyResult struct {
	Type        model.MistakeType // "" when the key was correct (TS: null)
	ShouldBlock bool
	NextState   StreakState
}

// ClassifyKeystroke ports classifyKeystroke: labels one inserted key against
// the expected character.
//
// TODO(port): packages/typing-core/src/recording/classifyKeystroke.ts.
// The TS returns new objects with `...state` spread; in Go, StreakState is
// a value type, so `next := state` already is a copy you can change.
// isWhitespace there is /\s/: use jsstr.IsSpaceString, not unicode.IsSpace.
func ClassifyKeystroke(key, expected string, state StreakState) ClassifyResult {
	return ClassifyResult{NextState: state}
}
