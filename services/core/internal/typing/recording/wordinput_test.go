package recording

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

const passage = "the quick fox"

// The cases of wordInput.test.ts, plus input past the text's last word.
func TestResolveWordKey(t *testing.T) {
	full := "the" + strings.Repeat("x", model.MaxExtrasPerWord)
	reopened := WordKey{Kind: KindDelete, Removed: RemovedSpace, TextIndex: 3}

	tests := []struct {
		name, typed, key string
		want             WordKey
	}{
		{"letter", "th", "x", WordKey{Kind: KindLetter, TextIndex: 2, Expected: "e"}},
		{"extra", "the", "e", WordKey{Kind: KindExtra, TextIndex: 2}},
		{"extra past the cap", full, "x", WordKey{Kind: KindExtra, TextIndex: 2, Blocked: true}},
		{"space before any letter", "", " ", WordKey{Kind: KindIgnore, Reason: EmptyWord}},
		{"second space", "the ", " ", WordKey{Kind: KindIgnore, Reason: EmptyWord}},
		{"space mid-word", "the qu", " ", WordKey{
			Kind: KindSpace, TextIndex: 9,
			Skipped: []SkippedLetter{{6, "i"}, {7, "c"}, {8, "k"}},
		}},
		{"space in the last word", "the quick f", " ", WordKey{
			Kind: KindSpace, TextIndex: 13, LastWord: true,
			Skipped: []SkippedLetter{{11, "o"}, {12, "x"}},
		}},
		{"correct word is locked", "the ", "Backspace", WordKey{Kind: KindIgnore, Reason: LockedWord}},
		{"wrong letter reopens", "thx ", "Backspace", reopened},
		{"missed letter reopens", "th ", "Backspace", reopened},
		{"extra letter reopens", "thee ", "Backspace", reopened},
		{"delete a letter", "th", "Backspace", WordKey{Kind: KindDelete, Removed: RemovedLetter, TextIndex: 1}},
		{"delete an extra", "thee", "Backspace", WordKey{Kind: KindDelete, Removed: RemovedExtra, TextIndex: 2}},
		{"nothing to delete", "", "Backspace", WordKey{Kind: KindIgnore, Reason: NothingToDelete}},
		{"letter past the text", "the quick fox ", "a", WordKey{Kind: KindIgnore, Reason: PastText}},
		{"delete past the text", "a b c d", "Backspace", WordKey{Kind: KindDelete, Removed: RemovedExtra, TextIndex: 12}},
		{"space deleted past the text", "a b c d ", "Backspace", WordKey{Kind: KindDelete, Removed: RemovedSpace}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ResolveWordKey(jsstr.From(passage), jsstr.From(tt.typed), tt.key)
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestCompletesText(t *testing.T) {
	for typed, want := range map[string]bool{
		"the quick":      false,
		"the quick fo":   false,
		"the quick fox":  true,
		"the q fxx":      true,
		"the quick fox ": true,
	} {
		if got := CompletesText(jsstr.From(passage), jsstr.From(typed)); got != want {
			t.Errorf("CompletesText(%q) = %v, want %v", typed, got, want)
		}
	}
}
