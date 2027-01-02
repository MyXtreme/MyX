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
