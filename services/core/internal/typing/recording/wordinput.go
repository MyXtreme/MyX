// Package recording ports the parts of packages/typing-core/src/recording
// that turn keys into counters and events: wordInput, classifyKeystroke,
// counters and keyCapture. The server runs them over an uploaded key log
// (see Replay) instead of over live key presses.
package recording

import (
	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
)

// WordKeyKind says which variant of WordKey is set.
//
// TypeScript has tagged unions: `{kind: "letter", expected} | {kind: "space",
// skipped} | ...`, and the compiler knows which fields exist for each kind.
// Go has none. The usual Go shape is one struct with a Kind field plus the
// union of all fields, each documented with the kinds that use it. The
// other option, an interface with one type per kind, costs a type switch at
// every use; for five small variants a flat struct reads better.
type WordKeyKind string

const (
	KindIgnore WordKeyKind = "ignore"
	KindLetter WordKeyKind = "letter"
	KindExtra  WordKeyKind = "extra"
	KindSpace  WordKeyKind = "space"
	KindDelete WordKeyKind = "delete"
)

type IgnoreReason string

const (
	EmptyWord       IgnoreReason = "emptyWord"
	LockedWord      IgnoreReason = "lockedWord"
	NothingToDelete IgnoreReason = "nothingToDelete"
	PastText        IgnoreReason = "pastText"
)

type RemovedKind string

const (
	RemovedLetter RemovedKind = "letter"
	RemovedExtra  RemovedKind = "extra"
	RemovedSpace  RemovedKind = "space"
)

type SkippedLetter struct {
	Index    int
	Expected string
}

// WordKey is what one key does to the raw input (see wordInput.ts).
type WordKey struct {
	Kind WordKeyKind

	Reason    IgnoreReason    // ignore
	TextIndex int             // letter, extra, space, delete
	Expected  string          // letter: the one UTF-16 unit expected (jsstr.String.At)
	Blocked   bool            // extra
	Skipped   []SkippedLetter // space
	LastWord  bool            // space
	Removed   RemovedKind     // delete
}

// ResolveWordKey ports resolveWordKey: what `key` does, given the text and
// the raw input typed so far.
//
// TODO(port): packages/typing-core/src/recording/wordInput.ts resolveWordKey.
// Watch for: `word ?? {start: text.length, ...}` (an index past the words is
// not an error in JS, it is undefined) and `words[wordIndex - 1]` at -1.
// wordInput.test.ts has cases worth porting as a table test.
func ResolveWordKey(text, typed jsstr.String, key string) WordKey {
	return WordKey{Kind: KindIgnore}
}

// CompletesText ports completesText: a words test is over once its last word
// is typed to full length.
//
// TODO(port): packages/typing-core/src/recording/wordInput.ts completesText.
func CompletesText(text, typed jsstr.String) bool {
	return false
}
