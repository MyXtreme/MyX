package recording

import (
	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
)

// Typist types a passage one key at a time, the way the client's engine does
// it live (useTypingEngine.ts and test/sessionDriver.ts): resolve the key
// against the words, capture it, then change the input unless the key was
// blocked. Replay does this to a whole log, a live race to every key as it
// arrives.
type Typist struct {
	passage jsstr.String
	words   []text.TextWord
	typed   *rawInput
	capture *KeyCapture
}

// NewTypist returns a typist at the start of the passage.
func NewTypist(passageText string) *Typist {
	passage := jsstr.From(passageText)
	return &Typist{
		passage: passage, words: text.TextWords(passage),
		typed: newRawInput(nil), capture: NewKeyCapture(),
	}
}

// Press types one key.
func (t *Typist) Press(key string, at KeyTime) {
	wordKey := resolveWordKey(t.passage, t.words, t.typed, key)
	if blocked := t.capture.Capture(key, wordKey, len(t.typed.typed), at); blocked {
		return
	}
	if wordKey.Kind == KindDelete {
		t.typed.removeLast()
	} else {
		t.typed.add(jsstr.From(key))
	}
}

// PressShortcut counts a key that never changes the text.
func (t *Typist) PressShortcut(key string, at KeyTime) {
	t.capture.CountOtherKey(key, len(t.typed.typed), at)
}

// Counters returns the counters after the last key.
func (t *Typist) Counters() model.TypingCounters { return t.capture.Counters }

// Completed reports whether the last word is typed to its full length.
func (t *Typist) Completed() bool { return completesText(t.words, t.typed) }

// Position is the text index the caret sits before. Letters past the end of a
// word don't move it.
func (t *Typist) Position() int {
	index, input := t.typed.current()
	if index >= len(t.words) {
		return len(t.passage)
	}
	word := t.words[index]
	return min(word.Start+len(input), word.End)
}

// Typed returns the input so far.
func (t *Typist) Typed() string { return t.typed.typed.Go() }

// Events returns the key and mistake events logged so far.
func (t *Typist) Events() ([]model.KeyStroke, []model.Mistake) { return t.capture.Events() }
