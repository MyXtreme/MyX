// Package recording ports the parts of packages/typing-core/src/recording
// that turn keys into counters and events: wordInput, classifyKeystroke,
// counters and keyCapture. The server runs them over an uploaded key log
// (see Replay) instead of over live key presses.
package recording

import (
	"slices"

	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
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
// There may be more typed words than text words. JS reads undefined for a
// word past the end; Go would panic, so every index into words is checked.
func ResolveWordKey(passage, typed jsstr.String, key string) WordKey {
	return resolveWordKey(passage, text.TextWords(passage), typed, key)
}

// resolveWordKey takes the passage's words too, so that replaying a whole run
// splits the passage only once. For the same reason it finds the word in
// progress with CurrentWord instead of splitting all of typed.
func resolveWordKey(passage jsstr.String, words []text.TextWord, typed jsstr.String, key string) WordKey {
	wordIndex, input := text.CurrentWord(typed)

	if key == "Backspace" {
		return resolveBackspace(passage, typed, words)
	}

	if wordIndex >= len(words) {
		return WordKey{Kind: KindIgnore, Reason: PastText}
	}
	word := words[wordIndex]
	length := word.End - word.Start

	if key == " " {
		if len(input) == 0 {
			return WordKey{Kind: KindIgnore, Reason: EmptyWord}
		}
		var skipped []SkippedLetter
		for i := len(input); i < length; i++ {
			at := word.Start + i
			skipped = append(skipped, SkippedLetter{Index: at, Expected: passage.At(at)})
		}
		return WordKey{
			Kind:      KindSpace,
			TextIndex: word.End,
			Skipped:   skipped,
			LastWord:  wordIndex == len(words)-1,
		}
	}

	if len(input) < length {
		at := word.Start + len(input)
		return WordKey{Kind: KindLetter, TextIndex: at, Expected: passage.At(at)}
	}
	return WordKey{
		Kind:      KindExtra,
		TextIndex: word.End - 1,
		Blocked:   len(input)-length >= model.MaxExtrasPerWord,
	}
}

// resolveBackspace is the Backspace branch of resolveWordKey.
func resolveBackspace(passage, typed jsstr.String, words []text.TextWord) WordKey {
	if len(typed) == 0 {
		return WordKey{Kind: KindIgnore, Reason: NothingToDelete}
	}
	wordIndex, input := text.CurrentWord(typed)

	if len(input) > 0 {
		word := text.TextWord{Start: len(passage), End: len(passage)}
		if wordIndex < len(words) {
			word = words[wordIndex]
		}
		position := len(input) - 1
		if position < word.End-word.Start {
			return WordKey{Kind: KindDelete, Removed: RemovedLetter, TextIndex: word.Start + position}
		}
		return WordKey{Kind: KindDelete, Removed: RemovedExtra, TextIndex: word.End - 1}
	}

	// At a word's start: only a word with a mistake can be reopened. The
	// input is not empty but its last word is, so there is a previous one.
	at := 0
	if previous := wordIndex - 1; previous < len(words) {
		word := words[previous]
		_, before := text.CurrentWord(typed[:len(typed)-1]) // without its space
		if slices.Equal(before, passage[word.Start:word.End]) {
			return WordKey{Kind: KindIgnore, Reason: LockedWord}
		}
		at = word.End
	}
	return WordKey{Kind: KindDelete, Removed: RemovedSpace, TextIndex: at}
}

// CompletesText ports completesText: a words test is over once its last word
// is typed to full length.
func CompletesText(passage, typed jsstr.String) bool {
	words := text.TextWords(passage)
	inputs := text.TypedWords(typed)
	switch {
	case len(words) == 0:
		return len(typed) > 0
	case len(inputs) != len(words):
		return len(inputs) > len(words)
	}
	last := words[len(words)-1]
	return len(inputs[len(inputs)-1]) >= last.End-last.Start
}
