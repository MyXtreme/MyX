package text

import (
	_ "embed"
	"encoding/json"
)

// Kind is where a passage comes from.
type Kind string

const (
	Quote Kind = "quote" // a book nobody holds the copyright of any more
	Story Kind = "story" // written for MyX
)

// Passage is a text somebody wrote, typed as it is written: 40 to 60 words
// with their own capitals and punctuation.
type Passage struct {
	// ID will be kept with every run on this text, so a published passage never
	// changes: another wording is another passage.
	ID         string `json:"id"`
	Kind       Kind   `json:"kind"`
	Title      string `json:"title"`
	Author     string `json:"author,omitempty"`     // of a quote
	Translator string `json:"translator,omitempty"` // of a translated quote
	Text       string `json:"text"`
}

var (
	//go:embed passages.json
	passagesFile []byte
	passages     = readPassages()
)

// Passages returns all quotes and stories. They are for live races; no user can
// choose one until the explore activity brings such texts.
func Passages() []Passage { return passages }

func readPassages() (all []Passage) {
	if err := json.Unmarshal(passagesFile, &all); err != nil {
		panic("passages.json: " + err.Error()) // every test run would see it
	}
	return all
}
