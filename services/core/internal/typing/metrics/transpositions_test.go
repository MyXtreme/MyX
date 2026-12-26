package metrics

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

func TestDetectTranspositions(t *testing.T) {
	key := func(index int, typed, expected string) model.Mistake {
		return model.Mistake{
			Index:             index,
			Type:              model.Incorrect,
			TypedCharacter:    typed,
			ExpectedCharacter: expected,
		}
	}
	const (
		inc = model.Incorrect
		tra = model.Transposed
	)

	miss := key(2, "h", "e")
	miss.Type = model.Miss

	tests := []struct {
		name     string
		mistakes []model.Mistake
		want     []model.MistakeType
	}{
		{"empty", nil, nil},
		{"single", []model.Mistake{key(1, "e", "h")}, []model.MistakeType{inc}},
		{"swap", []model.Mistake{key(1, "e", "h"), key(2, "h", "e")}, []model.MistakeType{tra, tra}},
		{"not neighbours", []model.Mistake{key(1, "e", "h"), key(3, "h", "e")}, []model.MistakeType{inc, inc}},
		{"wrong order", []model.Mistake{key(2, "h", "e"), key(1, "e", "h")}, []model.MistakeType{inc, inc}},
		{"characters do not cross", []model.Mistake{key(1, "e", "h"), key(2, "x", "e")}, []model.MistakeType{inc, inc}},
		{"second is not incorrect", []model.Mistake{key(1, "e", "h"), miss}, []model.MistakeType{inc, model.Miss}},
		{"typed equals expected", []model.Mistake{key(1, "a", "a"), key(2, "a", "a")}, []model.MistakeType{inc, inc}},
		{"space", []model.Mistake{key(1, " ", "h"), key(2, "h", " ")}, []model.MistakeType{inc, inc}},
		{
			// The second key matches its neighbour on both sides, but it
			// belongs to one pair only.
			"pairs do not overlap",
			[]model.Mistake{key(1, "b", "a"), key(2, "a", "b"), key(3, "b", "a")},
			[]model.MistakeType{tra, tra, inc},
		},
		{
			"two pairs",
			[]model.Mistake{key(1, "e", "h"), key(2, "h", "e"), key(7, "t", "a"), key(8, "a", "t")},
			[]model.MistakeType{tra, tra, tra, tra},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := slices.Clone(tt.mistakes)

			var got []model.MistakeType
			for _, m := range DetectTranspositions(tt.mistakes) {
				got = append(got, m.Type)
			}

			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("types mismatch (-want +got):\n%s", diff)
			}
			if diff := cmp.Diff(input, tt.mistakes); diff != "" {
				t.Errorf("input was modified (-before +after):\n%s", diff)
			}
		})
	}
}
