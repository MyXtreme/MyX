package text

import (
	_ "embed"
	"math/rand/v2"
	"strings"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

// The client's corpus (text/corpus/), so a ranked passage reads like any
// other. The tests compare the two.
var (
	//go:embed common_words_eng.txt
	commonWordsFile string
	commonWords     = strings.Fields(commonWordsFile)
)

const (
	digits           = "0123456789"
	punctuationMarks = ".,!?;:-_'\"`/\\|()[]{}@#$%^&*+=<>"

	numberChance      = 0.3
	punctuationChance = 0.1
	uppercaseChance   = 0.4
)

// Generate returns a random passage of that many words, as generateText.ts
// makes them. Nobody can guess the next one: the random source is seeded by
// the system and doesn't reveal its state.
func Generate(difficulty model.Difficulty, words int) string {
	var out strings.Builder
	for i := range words {
		if i > 0 {
			out.WriteByte(' ')
		}
		if difficulty.Numbers && rand.Float64() < numberChance {
			out.WriteByte(digits[rand.IntN(len(digits))])
		} else {
			word := commonWords[rand.IntN(len(commonWords))]
			if difficulty.Uppercase && rand.Float64() < uppercaseChance {
				word = strings.ToUpper(word[:1]) + word[1:]
			}
			out.WriteString(word)
		}
		if difficulty.Punctuation && rand.Float64() < punctuationChance {
			out.WriteByte(punctuationMarks[rand.IntN(len(punctuationMarks))])
		}
	}
	return out.String()
}
