package text

import (
	_ "embed"
	"encoding/json"
	"math/rand/v2"

	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
)

// Kind is where a passage comes from.
type Kind string

const (
	Quote Kind = "quote" // a book nobody holds the copyright of any more
	Story Kind = "story" // written for MyX
)

// Passage is a text somebody wrote, typed as it is written, with its own
// capitals and punctuation. For a test it is simply its text: the test is as
// many words long as the passage.
type Passage struct {
	// ID is kept with every run on this text, so a published passage never
	// changes: another wording is another passage.
	ID         string `json:"id"`
	Kind       Kind   `json:"kind"`
	Title      string `json:"title"`
	Author     string `json:"author,omitempty"`     // of a quote
	Translator string `json:"translator,omitempty"` // of a translated quote
	Text       string `json:"text"`
	Words      int    `json:"-"`
}

// Length is a group of passages that take about as long.
type Length string

const (
	Short     Length = "short"
	Medium    Length = "medium"
	Long      Length = "long"
	ExtraLong Length = "extra-long"
)

// Lengths are all groups, shortest first.
var Lengths = []Length{Short, Medium, Long, ExtraLong}

// Length returns the passage's group. A minute of average typing is 40 words.
func (p *Passage) Length() Length {
	switch {
	case p.Words <= 30:
		return Short
	case p.Words <= 60:
		return Medium
	case p.Words <= 120:
		return Long
	default:
		return ExtraLong
	}
}

// Source is what users are told about a passage.
type Source struct {
	Title  string `json:"title"`
	Author string `json:"author"` // empty for a story of ours
}

// Source returns nil for no passage.
func (p *Passage) Source() *Source {
	if p == nil {
		return nil
	}
	return &Source{Title: p.Title, Author: p.Author}
}

var (
	//go:embed passages.json
	passagesFile []byte
	passages     = readPassages()

	passagesByText, passagesByID = indexPassages()
)

// Passages returns all quotes and stories.
func Passages() []*Passage { return passages }

// PassageOf returns the quote or story with that text, or nil.
func PassageOf(text string) *Passage { return passagesByText[text] }

// PassageByID returns nil for a passage that is gone.
func PassageByID(id string) *Passage { return passagesByID[id] }

// RandomPassage returns a passage of the length, and one the caller hasn't seen
// as long as there is one.
func RandomPassage(length Length, seen func(id string) bool) *Passage {
	var fresh, all []*Passage
	for _, p := range passages {
		if p.Length() != length {
			continue
		}
		all = append(all, p)
		if !seen(p.ID) {
			fresh = append(fresh, p)
		}
	}
	if len(fresh) == 0 {
		fresh = all
	}
	return fresh[rand.IntN(len(fresh))]
}

func readPassages() (all []*Passage) {
	if err := json.Unmarshal(passagesFile, &all); err != nil {
		panic("passages.json: " + err.Error()) // every test run would see it
	}
	for _, p := range all {
		p.Words = len(TextWords(jsstr.From(p.Text)))
	}
	return all
}

func indexPassages() (byText, byID map[string]*Passage) {
	byText, byID = make(map[string]*Passage, len(passages)), make(map[string]*Passage, len(passages))
	for _, p := range passages {
		byText[p.Text], byID[p.ID] = p, p
	}
	return byText, byID
}
