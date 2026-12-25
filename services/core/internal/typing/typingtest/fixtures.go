// Package typingtest loads the golden fixtures that the TypeScript tests in
// packages/typing-core/test write, so the Go port is checked against
// exactly the same sessions and expected metrics.
package typingtest

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

// Fixture is one recorded scenario.
type Fixture struct {
	Name    string
	Session model.TypingSession
	// Metrics is the expected *.metrics.json, decoded generically so a test
	// can compare any part of it without a Go type for every field.
	Metrics map[string]any
}

// Dir is packages/typing-core/test/fixtures, found from this file's own
// location so tests work from any working directory.
func Dir(t testing.TB) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("typingtest: cannot locate source file")
	}
	// file = <repo>/services/core/internal/typing/typingtest/fixtures.go
	repo := filepath.Join(filepath.Dir(file), "..", "..", "..", "..", "..")
	return filepath.Join(repo, "packages", "typing-core", "test", "fixtures")
}

// Load reads every *.session.json with its *.metrics.json, sorted by name.
func Load(t testing.TB) []Fixture {
	t.Helper()
	dir := Dir(t)
	paths, err := filepath.Glob(filepath.Join(dir, "*.session.json"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("typingtest: no fixtures in %s (err %v)", dir, err)
	}
	sort.Strings(paths)

	fixtures := make([]Fixture, 0, len(paths))
	for _, path := range paths {
		name := strings.TrimSuffix(filepath.Base(path), ".session.json")
		f := Fixture{Name: name}
		decodeStrict(t, path, &f.Session)
		decodeStrict(t, filepath.Join(dir, name+".metrics.json"), &f.Metrics)
		fixtures = append(fixtures, f)
	}
	return fixtures
}

// decodeStrict fails on any field the Go types don't know, so a new field on
// the TypeScript side shows up here instead of being silently dropped.
func decodeStrict(t testing.TB, path string, into any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(into); err != nil {
		t.Fatalf("%s: %v", filepath.Base(path), err)
	}
}

// AsJSON round-trips a Go value through JSON into the same generic form as
// Fixture.Metrics, so the two compare field by field. Float64 survives the
// round trip exactly: Go writes the shortest form that reads back the same.
func AsJSON(t testing.TB, v any) any {
	t.Helper()
	var out any
	Recode(t, v, &out)
	return out
}

// Recode marshals v and unmarshals the result into `into`: a deep copy when
// both have the same type.
func Recode(t testing.TB, v, into any) {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
}
