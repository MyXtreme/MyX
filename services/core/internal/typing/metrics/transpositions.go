package metrics

import "github.com/MyXtreme/MyX/services/core/internal/typing/model"

// DetectTranspositions ports detectTranspositions: two consecutive incorrect
// keys at neighbouring positions whose characters are each other's expected
// ones become a "transposed" pair.
//
// TODO(port): packages/typing-core/src/metrics/transpositions.ts.
// The TS copies every mistake before changing it (`map(m => ({...m}))`) so
// the uploaded events stay untouched. In Go, copy the slice first:
// `result := append([]model.Mistake(nil), mistakes...)`. Mistake holds no
// pointers, so that copy is deep. isWhitespace is jsstr.IsSpaceString.
func DetectTranspositions(mistakes []model.Mistake) []model.Mistake {
	return mistakes
}
