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

// rawInput is what the user typed so far: letters and the spaces that ended
// words. It remembers where its words start, so a key costs the same however
// much was typed before it.
type rawInput struct {
	typed  jsstr.String
	starts []int // of every word; the last one is in progress
}

func newRawInput(typed jsstr.String) *rawInput {
	input := &rawInput{starts: []int{0}}
	input.add(typed)
	return input
}

func (r *rawInput) add(key jsstr.String) {
	for _, unit := range key {
		r.typed = append(r.typed, unit)
		if unit == ' ' { // only U+0020, as the client splits it
			r.starts = append(r.starts, len(r.typed))
		}
	}
}

// removeLast is typed.slice(0, -1) in JS: one UTF-16 unit, not one character.
func (r *rawInput) removeLast() {
	last := len(r.typed) - 1
	if last < 0 {
		return
	}
	if r.typed[last] == ' ' {
		r.starts = r.starts[:len(r.starts)-1]
	}
	r.typed = r.typed[:last]
}

// word is the i-th word, without the space that ended it.
func (r *rawInput) word(i int) jsstr.String {
	if i == len(r.starts)-1 {
		return r.typed[r.starts[i]:]
	}
	return r.typed[r.starts[i] : r.starts[i+1]-1]
}

// current is the word in progress and its index.
func (r *rawInput) current() (index int, word jsstr.String) {
	index = len(r.starts) - 1
	return index, r.word(index)
}

// ResolveWordKey ports resolveWordKey: what `key` does, given the text and
// the raw input typed so far.
//
// There may be more typed words than text words. JS reads undefined for a
// word past the end; Go would panic, so every index into words is checked.
func ResolveWordKey(passage, typed jsstr.String, key string) WordKey {
	return resolveWordKey(passage, text.TextWords(passage), newRawInput(typed), key)
}

// resolveWordKey takes both already split into words, so that replaying a run
// splits them only once.
func resolveWordKey(passage jsstr.String, words []text.TextWord, typed *rawInput, key string) WordKey {
	if key == "Backspace" {
		return resolveBackspace(passage, words, typed)
	}

	wordIndex, input := typed.current()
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
func resolveBackspace(passage jsstr.String, words []text.TextWord, typed *rawInput) WordKey {
	if len(typed.typed) == 0 {
		return WordKey{Kind: KindIgnore, Reason: NothingToDelete}
	}
	wordIndex, input := typed.current()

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
		if slices.Equal(typed.word(previous), passage[word.Start:word.End]) {
			return WordKey{Kind: KindIgnore, Reason: LockedWord}
		}
		at = word.End
	}
	return WordKey{Kind: KindDelete, Removed: RemovedSpace, TextIndex: at}
}

// CompletesText ports completesText: a words test is over once its last word
// is typed to full length.
func CompletesText(passage, typed jsstr.String) bool {
	return completesText(text.TextWords(passage), newRawInput(typed))
}

func completesText(words []text.TextWord, typed *rawInput) bool {
	index, input := typed.current()
	switch last := len(words) - 1; {
	case last < 0:
		return len(typed.typed) > 0
	case index != last:
		return index > last
	default:
		return len(input) >= words[last].End-words[last].Start
	}
}
