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
//
// TODO(port): the `capture` closure in recording/keyCapture.ts.
// Hints:
//   - `typedDeltas.pop()` on an empty array gives undefined: return a
//     *TextDelta that is nil when the slice is empty.
//   - KeyStroke.Correct is a *bool (null for deletes); write a small helper
//     such as `func ptr[T any](v T) *T { return &v }` to take the address
//     of a literal.
func (k *KeyCapture) Capture(key string, wk WordKey, cursorIndex int, at KeyTime) (blocked bool) {
	return false
}

// CountOtherKey records a shortcut or non-character key: logged with action
// "shortcut" and textIndex -1, counted in OtherKeys, never typed.
//
// TODO(port): `countOther` in recording/keyCapture.ts.
func (k *KeyCapture) CountOtherKey(key string, cursorIndex int, at KeyTime) {
}

// Events returns the key and mistake events logged so far.
func (k *KeyCapture) Events() ([]model.KeyStroke, []model.Mistake) {
	return k.keyEvent, k.mistakes
}
