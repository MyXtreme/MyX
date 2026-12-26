package metrics

import (
	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

// DetectTranspositions ports detectTranspositions (insights/): two consecutive incorrect
// keys at neighbouring positions whose characters are each other's expected
// ones become a "transposed" pair.
//
// The result is a copy, so the uploaded events stay untouched. Mistake holds
// no pointers, so copying the slice copies everything.
func DetectTranspositions(mistakes []model.Mistake) []model.Mistake {
	result := append([]model.Mistake(nil), mistakes...)

	for i := 0; i < len(result)-1; i++ {
		first, second := &result[i], &result[i+1]
		swapped := first.Type == model.Incorrect &&
			second.Type == model.Incorrect &&
			second.Index == first.Index+1 &&
			first.TypedCharacter == second.ExpectedCharacter &&
			second.TypedCharacter == first.ExpectedCharacter &&
			first.TypedCharacter != first.ExpectedCharacter &&
			!jsstr.IsSpaceString(first.TypedCharacter) &&
			!jsstr.IsSpaceString(second.TypedCharacter)

		if swapped {
			first.Type = model.Transposed
			second.Type = model.Transposed
			i++ // a key belongs to one pair only
		}
	}
	return result
}
