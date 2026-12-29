package recording

import (
	"errors"
	"strings"
	"testing"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/typingtest"
)

// Phase 1 is done for recording/ when this passes: every recorded session
// is fully explained by its own key log.
func TestGoldenReplay(t *testing.T) {
	for _, fx := range typingtest.Load(t) {
		t.Run(fx.Name, func(t *testing.T) {
			if err := Verify(fx.Session); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// A forged upload must not verify. Each case edits one thing a cheater
// would want to change.
func TestTamperedSessionsAreRejected(t *testing.T) {
	cases := []struct {
		name   string
		tamper func(s *model.TypingSession)
	}{
		{"a wrong key relabelled", func(s *model.TypingSession) {
			for i, k := range s.Body.KeyEvent {
				if k.Correct != nil && !*k.Correct {
					s.Body.KeyEvent[i].Correct = ref(true)
					return
				}
			}
		}},
		{"a blocked key dropped from the log", func(s *model.TypingSession) {
			for i, k := range s.Body.KeyEvent {
				if k.Action == model.ActionBlock {
					s.Body.KeyEvent = append(s.Body.KeyEvent[:i], s.Body.KeyEvent[i+1:]...)
					return
				}
			}
		}},
		{"a mistake removed", func(s *model.TypingSession) {
			s.Body.MistakeEvent = s.Body.MistakeEvent[1:]
		}},
		{"more correct characters in a snapshot", func(s *model.TypingSession) {
			s.Body.TimeLine[0].CorrectChars++
		}},
		{"typed text edited", func(s *model.TypingSession) {
			typed := *s.Body.Typed + "x"
			s.Body.Typed = &typed
		}},
	}

	// spam-blocked has every ingredient: wrong keys, blocked keys, mistakes.
	clean := fixture(t, "spam-blocked")
	if err := Verify(clean); err != nil {
		t.Fatalf("the clean session must verify before tampering means anything: %v", err)
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := clone(t, clean)
			tc.tamper(&s)
			var mismatch *Mismatch
			if err := Verify(s); !errors.As(err, &mismatch) {
				t.Fatalf("Verify = %v, want a *Mismatch", err)
			}
		})
	}
}

// The tie rule needs no ported code, so it can pass on its own.
func TestSnapshotFitsTiedKeys(t *testing.T) {
	keys := []model.KeyStroke{{ElapsedMs: 900}, {ElapsedMs: 1000}, {ElapsedMs: 1000}, {ElapsedMs: 1100}}
	after := []model.TypingCounters{{}, {TypedChars: 1}, {TypedChars: 2}, {TypedChars: 3}, {TypedChars: 4}}
	snap := func(elapsed int64, typed int) model.TimeLineSnapshot {
		return model.TimeLineSnapshot{ElapsedTimeMs: elapsed, TypingCounters: model.TypingCounters{TypedChars: typed}}
	}

	tests := []struct {
		snapshot model.TimeLineSnapshot
		want     bool
	}{
		{snap(1000, 1), true},  // before both tied keys
		{snap(1000, 2), true},  // between them
		{snap(1000, 3), true},  // after both
		{snap(1000, 0), false}, // would leave out the key at 900
		{snap(1000, 4), false}, // would take in the key at 1100
		{snap(950, 1), true},
		{snap(950, 2), false},
	}
	for _, tt := range tests {
		if _, got := snapshotFits(after, keys, tt.snapshot); got != tt.want {
			t.Errorf("snapshot at %dms with %d typed: fits = %v, want %v",
				tt.snapshot.ElapsedTimeMs, tt.snapshot.TypedChars, got, tt.want)
		}
	}
}

func fixture(t *testing.T, name string) model.TypingSession {
	t.Helper()
	for _, fx := range typingtest.Load(t) {
		if fx.Name == name {
			return fx.Session
		}
	}
	t.Fatalf("no fixture %q", name)
	return model.TypingSession{}
}

// clone deep-copies through JSON. A plain `s2 := s` copies the struct but
// the slices inside still share their arrays, so tampering with one would
// change the other.
func clone(t *testing.T, s model.TypingSession) model.TypingSession {
	t.Helper()
	var out model.TypingSession
	typingtest.Recode(t, s, &out)
	return out
}

func ref[T any](v T) *T { return &v }

func TestMismatchReadsWellInALog(t *testing.T) {
	correct := true
	got := (&Mismatch{
		What:  "keyEvent",
		Index: 3,
		Want:  model.KeyStroke{Key: "a", Correct: &correct},
		Got:   strings.Repeat("x", 10_000),
	}).Error()
	if !strings.Contains(got, `"correct":true`) || strings.Contains(got, "0x") {
		t.Errorf("pointers are not readable: %s", got)
	}
	if len(got) > 600 {
		t.Errorf("message is %d bytes long", len(got))
	}
}
