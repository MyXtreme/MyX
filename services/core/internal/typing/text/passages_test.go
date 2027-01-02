package text

import (
	"regexp"
	"strings"
	"testing"

	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
)

func TestPassages(t *testing.T) {
	var (
		slug     = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
		untyped  = regexp.MustCompile(`[^ -~]`) // not on a US keyboard
		finished = regexp.MustCompile(`[.!?]["']?$`)
	)
	seen, kinds := map[string]bool{}, map[Kind]int{}
	for _, p := range Passages() {
		kinds[p.Kind]++
		if !slug.MatchString(p.ID) || seen[p.ID] || seen[p.Text] {
			t.Errorf("%q: an id of lower-case words, used once, with a text of its own", p.ID)
		}
		seen[p.ID], seen[p.Text] = true, true

		if p.Title == "" || (p.Author != "") != (p.Kind == Quote) {
			t.Errorf("%s: %q by %q; a quote names its author, a story has none", p.ID, p.Title, p.Author)
		}
		if words := len(TextWords(jsstr.From(p.Text))); words < 40 || words > 60 {
			t.Errorf("%s: %d words, want 40 to 60", p.ID, words)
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
}
