// Package text ports the parts of packages/typing-core/src/text that the
// authoritative code calls: splitting text and input into words. Every index
// is a JS (UTF-16) index; see package jsstr.
package text

import "github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"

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
