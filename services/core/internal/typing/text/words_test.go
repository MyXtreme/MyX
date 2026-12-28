package text

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
)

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
		index, word := CurrentWord(jsstr.From(tt.typed))
		if last := len(tt.want) - 1; index != last || word.Go() != tt.want[last] {
			t.Errorf("CurrentWord(%q) = %d %q, want %d %q", tt.typed, index, word.Go(), last, tt.want[last])
		}
	}
}
