package text

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
)

// A table test: Go's usual shape for "same function, many cases".
func TestFindWordEnds(t *testing.T) {
	tests := []struct {
		text string
		want []int
	}{
		{"", nil},
		{"the fox", []int{4, 7}},
		{"  lead  trail  ", []int{8, 15}},
		{"é ab", []int{2, 4}}, // "é" is one UTF-16 unit, though two bytes
	}
	for _, tt := range tests {
		got := FindWordEnds(jsstr.From(tt.text))
		if diff := cmp.Diff(tt.want, got); diff != "" {
			t.Errorf("FindWordEnds(%q) mismatch (-want +got):\n%s", tt.text, diff)
		}
	}
}

func TestTextWords(t *testing.T) {
	tests := []struct {
		text string
		want []TextWord
	}{
		{"", nil},
		{"   ", nil},
		{"the fox", []TextWord{{0, 3}, {4, 7}}},
		{" the  fox ", []TextWord{{1, 4}, {6, 9}}},
	}
	for _, tt := range tests {
		if diff := cmp.Diff(tt.want, TextWords(jsstr.From(tt.text))); diff != "" {
			t.Errorf("TextWords(%q) mismatch (-want +got):\n%s", tt.text, diff)
		}
	}
}

func TestTypedWordsSplitsLikeJS(t *testing.T) {
	tests := []struct {
		typed string
		want  []string
	}{
		{"", []string{""}},
		{"a", []string{"a"}},
		{"a ", []string{"a", ""}},
		{"a  b", []string{"a", "", "b"}},
		{"a\tb", []string{"a\tb"}}, // only U+0020 splits
	}
	for _, tt := range tests {
		var got []string
		for _, w := range TypedWords(jsstr.From(tt.typed)) {
			got = append(got, w.Go())
		}
		if diff := cmp.Diff(tt.want, got); diff != "" {
			t.Errorf("TypedWords(%q) mismatch (-want +got):\n%s", tt.typed, diff)
		}
	}
}

func TestCountWordsCompleted(t *testing.T) {
	ends := []int{4, 10, 16}
	for cursor, want := range map[int]int{0: 0, 3: 0, 4: 1, 9: 1, 10: 2, 16: 3, 99: 3} {
		if got := CountWordsCompleted(ends, cursor); got != want {
			t.Errorf("CountWordsCompleted(%v, %d) = %d, want %d", ends, cursor, got, want)
		}
	}
}
