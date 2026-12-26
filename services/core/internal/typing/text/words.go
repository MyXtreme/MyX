// Package text ports the parts of packages/typing-core/src/text that the
// authoritative code calls: word boundaries and word alignment. Every index
// is a JS (UTF-16) index; see package jsstr.
package text

import (
	"sort"

	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
)

// FindWordEnds ports findWordEnds (wordBoundaries.ts): the index just past
// each word and its trailing whitespace, i.e. the lastIndex after each match
// of /\S+\s*/g.
func FindWordEnds(text jsstr.String) []int {
	var ends []int
	i := 0
	for i < len(text) {
		// A JS regex match without a leading \S+ fails at this position and the
		// search moves on: skip leading whitespace first.
		for i < len(text) && jsstr.IsSpace(text[i]) {
			i++
		}
		if i == len(text) {
			break
		}
		for i < len(text) && !jsstr.IsSpace(text[i]) {
			i++
		}
		for i < len(text) && jsstr.IsSpace(text[i]) {
			i++
		}
		ends = append(ends, i)
	}
	return ends
}

// CountWordsCompleted ports countWordsCompleted: the words fully passed once
// the cursor is at `cursor`. bisectRight in @myx/utils is "the first index
// whose value is > cursor", which is what sort.Search finds here.
func CountWordsCompleted(wordEnds []int, cursor int) int {
	return sort.Search(len(wordEnds), func(i int) bool { return wordEnds[i] > cursor })
}

// TextWord is a word of the text: its letters are [Start, End).
type TextWord struct {
	Start, End int
}

// TextWords ports textWords (alignWords.ts): the text's words, in order,
// as found by /\S+/g.
func TextWords(text jsstr.String) []TextWord {
	var words []TextWord
	start := -1 // where the current word began, -1 between words
	for i, unit := range text {
		if jsstr.IsSpace(unit) {
			if start >= 0 {
				words = append(words, TextWord{start, i})
				start = -1
			}
		} else if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		words = append(words, TextWord{start, len(text)})
	}
	return words
}

// TypedWords ports typedWords: the raw input split on " " (only U+0020,
// unlike \s). The last word is the one in progress. Like JS split, an empty
// input gives one empty word, and "a " gives ["a", ""].
func TypedWords(typed jsstr.String) []jsstr.String {
	var words []jsstr.String
	start := 0
	for i, unit := range typed {
		if unit == ' ' {
			words = append(words, typed[start:i])
			start = i + 1
		}
	}
	return append(words, typed[start:])
}
