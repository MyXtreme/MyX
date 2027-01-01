package text

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

const corpus = "../../../../../packages/typing-core/src/text/corpus/"

// literals returns the string literals of one array in a corpus file.
func literals(t *testing.T, file, array string) []string {
	t.Helper()
	source, err := os.ReadFile(corpus + file)
	if err != nil {
		t.Fatal(err)
	}
	_, rest, found := strings.Cut(string(source), "export const "+array)
	if !found {
		t.Fatalf("no %s in %s", array, file)
	}
	_, rest, _ = strings.Cut(rest, "= [")
	body, _, _ := strings.Cut(rest, "];")
	var out []string
	for _, literal := range regexp.MustCompile(`'((?:[^'\\]|\\.)*)'|"((?:[^"\\]|\\.)*)"`).FindAllStringSubmatch(body, -1) {
		out = append(out, strings.ReplaceAll(literal[1]+literal[2], `\\`, `\`))
	}
	return out
}

func TestTheCorpusIsTheClients(t *testing.T) {
	if diff := cmp.Diff(literals(t, "commonWordsEng.ts", "COMMON_WORDS"), commonWords); diff != "" {
		t.Errorf("words (-client +server):\n%s", diff)
	}
	if got := strings.Join(literals(t, "nonText.ts", "PUNCTUATION_STD_LIST"), ""); got != punctuationMarks {
		t.Errorf("client has %s, server %s", got, punctuationMarks)
	}
	if got := strings.Join(literals(t, "nonText.ts", "DIGITS_LIST"), ""); got != digits {
		t.Errorf("client has %s, server %s", got, digits)
	}
}

func TestGenerate(t *testing.T) {
	plain := Generate(model.Difficulty{}, 500)
	if got := len(TextWords(jsstr.From(plain))); got != 500 {
		t.Errorf("%d words, want 500", got)
	}
	if strings.TrimSpace(plain) != plain || strings.Contains(plain, "  ") {
		t.Error("stray spaces")
	}
	if strings.ContainsAny(plain, digits+`.,!?;:@#$`) {
		t.Errorf("modifiers that are off: %s", plain)
	}
	if Generate(model.Difficulty{}, 500) == plain {
		t.Error("the same passage twice")
	}

	all := Generate(model.Difficulty{Punctuation: true, Numbers: true, Uppercase: true}, 500)
	if got := len(TextWords(jsstr.From(all))); got != 500 {
		t.Errorf("%d words, want 500", got)
	}
	if !strings.ContainsAny(all, digits) || !strings.ContainsAny(all, punctuationMarks) || strings.ToLower(all) == all {
		t.Errorf("modifiers missing: %s", all)
	}
}
