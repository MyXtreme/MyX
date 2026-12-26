package recording

import (
	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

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
// the expected character. It never produces Transposed: a swap shows only
// once the next key arrives (see metrics.DetectTranspositions).
func ClassifyKeystroke(key, expected string, state StreakState) ClassifyResult {
	if key == expected {
		return ClassifyResult{NextState: StreakState{LastTypedChar: key, LastStrokeCorrect: true}}
	}

	next := state // a copy: the caller's state stays as it was

	if jsstr.IsSpaceString(key) && expected != "" && !jsstr.IsSpaceString(expected) {
		next.LastIncorrectChar = ""
		next.ConsecutiveErrorCount = 0
		return ClassifyResult{Type: model.Miss, NextState: next}
	}

	if key == state.LastIncorrectChar {
		next.ConsecutiveErrorCount++
		if next.ConsecutiveErrorCount > model.SpamThreshold {
			return ClassifyResult{Type: model.Spam, ShouldBlock: true, NextState: next}
		}
		return ClassifyResult{Type: model.Repeated, NextState: next}
	}

	next.LastIncorrectChar = key
	next.ConsecutiveErrorCount = 1
	if key == state.LastTypedChar && state.LastStrokeCorrect {
		return ClassifyResult{Type: model.DoubleTap, NextState: next}
	}
	return ClassifyResult{Type: model.Incorrect, NextState: next}
}
