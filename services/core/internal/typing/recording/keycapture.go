package recording

import "github.com/MyXtreme/MyX/services/core/internal/typing/model"

// KeyTime is when a key was pressed. On the client it comes from the
// session clock; on the server, from the uploaded key event. That is the one
// real difference from keyCapture.ts: no clock, so no Math.round either.
type KeyTime struct {
	Timestamp int64
	ElapsedMs int64
}

// KeyCapture ports createKeyCapture (recording/keyCapture.ts). The TS closure
// over `let` variables becomes a struct with a pointer receiver: methods on
// *KeyCapture change the same value, like the closure changed its variables.
type KeyCapture struct {
	Counters model.TypingCounters

	keyEvent []model.KeyStroke
	mistakes []model.Mistake
	// What every raw character currently typed added to the text, for undo.
	typedDeltas []TextDelta
	streak      StreakState
}

// NewKeyCapture returns a capture ready for the first key.
func NewKeyCapture() *KeyCapture {
	return &KeyCapture{streak: InitialStreakState()}
}

// Capture records one key, already resolved against the words. It returns
// true when the key must not change the typed input (ignored, blocked).
// Like the TS, it logs a key event for every key, blocked and ignored ones
// included (actions "block" and "ignore", textIndex -1 when ignored).
func (k *KeyCapture) Capture(key string, wk WordKey, cursorIndex int, at KeyTime) (blocked bool) {
	stroke := func(action model.KeyAction, textIndex int, correct *bool) {
		k.log(key, cursorIndex, at, action, textIndex, correct)
	}
	mistake := func(kind model.MistakeType, index int, typed, expected string) {
		k.mistakes = append(k.mistakes, model.Mistake{
			ElapsedMs:         at.ElapsedMs,
			Index:             index,
			Type:              kind,
			TypedCharacter:    typed,
			ExpectedCharacter: expected,
		})
	}

	switch wk.Kind {
	case KindDelete:
		stroke(model.ActionDelete, wk.TextIndex, nil)
		k.Counters = CountDelete(k.Counters, k.popDelta())
		k.streak = InitialStreakState()
		return false

	case KindSpace:
		for _, letter := range wk.Skipped {
			mistake(model.Miss, letter.Index, " ", letter.Expected)
		}
		var delta TextDelta
		k.Counters, delta = CountSpace(k.Counters, len(wk.Skipped))
		k.typedDeltas = append(k.typedDeltas, delta)
		k.streak = InitialStreakState()
		stroke(model.ActionInsert, wk.TextIndex, new(true))
		return false

	case KindExtra:
		k.Counters = CountInsert(k.Counters, false, wk.Blocked)
		k.streak = InitialStreakState()
		if wk.Blocked {
			stroke(model.ActionBlock, wk.TextIndex, new(false))
			return true
		}
		mistake(model.Extra, wk.TextIndex, key, "")
		k.typedDeltas = append(k.typedDeltas, TextDelta{TextChars: 1})
		stroke(model.ActionInsert, wk.TextIndex, new(false))
		return false

	case KindLetter:
		result := ClassifyKeystroke(key, wk.Expected, k.streak)
		k.streak = result.NextState
		isCorrect := result.Type == ""
		k.Counters = CountInsert(k.Counters, isCorrect, result.ShouldBlock)
		if !isCorrect {
			mistake(result.Type, wk.TextIndex, key, wk.Expected)
		}
		if result.ShouldBlock {
			stroke(model.ActionBlock, wk.TextIndex, new(false))
			return true
		}
		delta := TextDelta{TextChars: 1}
		if isCorrect {
			delta.CorrectChars = 1
		}
		k.typedDeltas = append(k.typedDeltas, delta)
		stroke(model.ActionInsert, wk.TextIndex, new(isCorrect))
		return false

	default: // KindIgnore
		// A backspace that removes nothing is still a backspace; anything
		// else ignored counts like a non-typing key.
		stroke(model.ActionIgnore, -1, nil)
		if key == "Backspace" {
			k.Counters = CountDelete(k.Counters, nil)
		} else {
			k.Counters = CountOtherKey(k.Counters)
		}
		return true
	}
}

// CountOtherKey records a shortcut or non-character key: logged with action
// "shortcut" and textIndex -1, counted in OtherKeys, never typed.
func (k *KeyCapture) CountOtherKey(key string, cursorIndex int, at KeyTime) {
	k.log(key, cursorIndex, at, model.ActionShortcut, -1, nil)
	k.Counters = CountOtherKey(k.Counters)
}

func (k *KeyCapture) log(key string, cursorIndex int, at KeyTime, action model.KeyAction, textIndex int, correct *bool) {
	k.keyEvent = append(k.keyEvent, model.KeyStroke{
		Timestamp:   at.Timestamp,
		ElapsedMs:   at.ElapsedMs,
		Key:         key,
		CursorIndex: cursorIndex,
		TextIndex:   textIndex,
		Action:      action,
		Correct:     correct,
	})
}

// popDelta removes and returns the last delta, or nil when there is none
// (JS: [].pop() is undefined).
func (k *KeyCapture) popDelta() *TextDelta {
	n := len(k.typedDeltas)
	if n == 0 {
		return nil
	}
	delta := k.typedDeltas[n-1]
	k.typedDeltas = k.typedDeltas[:n-1]
	return &delta
}

// Events returns the key and mistake events logged so far.
func (k *KeyCapture) Events() ([]model.KeyStroke, []model.Mistake) {
	return k.keyEvent, k.mistakes
}
