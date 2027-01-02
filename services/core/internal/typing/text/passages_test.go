package text

import (
	"regexp"
	"strings"
	"testing"
)

func TestPassages(t *testing.T) {
	var (
		slug     = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
		untyped  = regexp.MustCompile(`[^ -~]`) // not on a US keyboard
		finished = regexp.MustCompile(`[.!?]["']?$`)
	)
	seen, kinds, lengths := map[string]bool{}, map[Kind]int{}, map[Length]int{}
	for _, p := range Passages() {
		kinds[p.Kind]++
		lengths[p.Length()]++
		if !slug.MatchString(p.ID) || seen[p.ID] || seen[p.Text] {
			t.Errorf("%q: an id of lower-case words, used once, with a text of its own", p.ID)
		}
		seen[p.ID], seen[p.Text] = true, true

		if p.Title == "" || (p.Author != "") != (p.Kind == Quote) {
			t.Errorf("%s: %q by %q; a quote names its author, a story has none", p.ID, p.Title, p.Author)
		}
		if p.Words < 10 || p.Words > 240 {
			t.Errorf("%s: %d words, want 10 to 240", p.ID, p.Words)
		}
		if found := untyped.FindString(p.Text); found != "" {
			t.Errorf("%s: no key types %q", p.ID, found)
		}
		if strings.Join(strings.Fields(p.Text), " ") != p.Text {
			t.Errorf("%s: stray spaces", p.ID)
		}
		if strings.Count(p.Text, `"`)%2 != 0 || !finished.MatchString(p.Text) {
			t.Errorf("%s: a quotation mark or the end of a sentence is missing", p.ID)
		}
	}
	if kinds[Quote] == 0 || kinds[Story] == 0 || len(kinds) != 2 {
		t.Errorf("kinds = %v, want quotes and stories only", kinds)
	}
	for _, length := range Lengths {
		if lengths[length] < 10 {
			t.Errorf("only %d %s ones: a room would see them again too soon", lengths[length], length)
		}
	}
	if len(lengths) != len(Lengths) {
		t.Errorf("lengths = %v", lengths)
	}
}

func TestPassageLengths(t *testing.T) {
	for words, want := range map[int]Length{
		10: Short, 30: Short, 31: Medium, 60: Medium, 61: Long, 120: Long, 121: ExtraLong, 240: ExtraLong,
	} {
		if got := (&Passage{Words: words}).Length(); got != want {
			t.Errorf("%d words are %s, want %s", words, got, want)
		}
	}
}

func TestFindingPassages(t *testing.T) {
	p := Passages()[0]
	if PassageOf(p.Text) != p || PassageByID(p.ID) != p {
		t.Errorf("%s is not found by its text or id", p.ID)
	}
	if PassageOf(p.Text+" ") != nil || PassageOf("") != nil || PassageByID("gone") != nil {
		t.Error("found a passage that isn't there")
	}
}

func TestRandomPassagesRepeatAsLateAsPossible(t *testing.T) {
	total := 0
	for _, p := range Passages() {
		if p.Length() == ExtraLong {
			total++
		}
	}
	seen := map[string]bool{}
	pick := func() *Passage {
		p := RandomPassage(ExtraLong, func(id string) bool { return seen[id] })
		if p.Length() != ExtraLong {
			t.Fatalf("%s is %s", p.ID, p.Length())
		}
		return p
	}
	for range total {
		p := pick()
		if seen[p.ID] {
			t.Fatalf("%s again after %d of %d", p.ID, len(seen), total)
		}
		seen[p.ID] = true
	}
	pick() // all seen: still a passage
}
