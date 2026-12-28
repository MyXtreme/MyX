package recording

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"

	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
)

// Replayed is what the server rebuilds from an uploaded key log alone.
type Replayed struct {
	Typed    string
	KeyEvent []model.KeyStroke
	Mistakes []model.Mistake
	// After[i] is the counters once i keys were processed: After[0] is the
	// start, After[len(keys)] the end. Snapshots are checked against it.
	After []model.TypingCounters
}

// Replay runs every uploaded key through the port the way the client's
// engine ran it live (useTypingEngine.ts and test/sessionDriver.ts):
// resolve the key against the words, capture it, then change the input
// unless the key was blocked.
//
// Only the key, its time and its action are taken from the upload. The
// action is trusted for shortcuts alone, because modifier keys are not
// logged; a shortcut never changes the text, so lying about it gains
// nothing. Everything else is recomputed, and Verify compares it.
//
// A timed run's text grows while it runs (extendText); replaying against
// the final text gives the same result because the client keeps a buffer
// of text ahead of the caret.
func Replay(passageText string, keys []model.KeyStroke) Replayed {
	passage := jsstr.From(passageText)
	words := text.TextWords(passage)
	var typed jsstr.String
	capture := NewKeyCapture()
	after := make([]model.TypingCounters, 0, len(keys)+1)
	after = append(after, capture.Counters)

	for _, key := range keys {
		at := KeyTime{Timestamp: key.Timestamp, ElapsedMs: key.ElapsedMs}
		cursor := len(typed)

		if key.Action == model.ActionShortcut {
			capture.CountOtherKey(key.Key, cursor, at)
		} else {
			wordKey := resolveWordKey(passage, words, typed, key.Key)
			if blocked := capture.Capture(key.Key, wordKey, cursor, at); !blocked {
				if wordKey.Kind == KindDelete {
					// JS typed.slice(0, -1): one UTF-16 unit, not one character.
					if len(typed) > 0 {
						typed = typed[:len(typed)-1]
					}
				} else {
					typed = append(typed, jsstr.From(key.Key)...)
				}
			}
		}
		after = append(after, capture.Counters)
	}

	keyEvent, mistakes := capture.Events()
	return Replayed{Typed: typed.Go(), KeyEvent: keyEvent, Mistakes: mistakes, After: after}
}

// Mismatch is the first place an uploaded session disagrees with its replay.
type Mismatch struct {
	What  string // which part: "keyEvent", "typed", "mistakeEvent", ...
	Index int    // position in that list, -1 when not a list
	Want  any    // what the replay rebuilt
	Got   any    // what the upload says
}

func (m *Mismatch) Error() string {
	at := ""
	if m.Index >= 0 {
		at = fmt.Sprintf("[%d]", m.Index)
	}
	return fmt.Sprintf("replay: %s%s: rebuilt %s, uploaded %s", m.What, at, brief(m.Want), brief(m.Got))
}

// brief prints a value for the log: as JSON, since %+v shows a pointer as its
// address, and cut short, since a typed text can be thousands of characters.
func brief(value any) string {
	const maxBytes = 200
	text, err := json.Marshal(value)
	if err != nil {
		return err.Error()
	}
	if len(text) > maxBytes {
		return string(text[:maxBytes]) + "..."
	}
	return string(text)
}

// Verify replays the session's key log and checks that it explains the rest
// of the upload (DATA_FLOW §9.3 stage 5): the logged key events themselves,
// the typed text, the mistakes, every timeline snapshot and the summary.
// It returns nil, or a *Mismatch for the first disagreement.
//
// It assumes a session that has passed structure checks: text and typed
// are set.
func Verify(session model.TypingSession) error {
	body := session.Body
	keys := body.KeyEvent

	for i := 1; i < len(keys); i++ {
		if keys[i].ElapsedMs < keys[i-1].ElapsedMs {
			return &Mismatch{"keyEvent.elapsedMs (goes backwards)", i, keys[i-1].ElapsedMs, keys[i].ElapsedMs}
		}
	}

	r := Replay(*body.Text, keys)

	if len(r.KeyEvent) != len(keys) {
		return &Mismatch{"keyEvent (length)", -1, len(r.KeyEvent), len(keys)}
	}
	for i := range keys {
		if !reflect.DeepEqual(r.KeyEvent[i], keys[i]) {
			return &Mismatch{"keyEvent", i, r.KeyEvent[i], keys[i]}
		}
	}
	if r.Typed != *body.Typed {
		return &Mismatch{"typed", -1, r.Typed, *body.Typed}
	}
	if err := sameMistakes(r.Mistakes, body.MistakeEvent); err != nil {
		return err
	}
	for i, snapshot := range body.TimeLine {
		if rebuilt, ok := snapshotFits(r.After, keys, snapshot); !ok {
			return &Mismatch{"timeLine", i, rebuilt, snapshot.TypingCounters}
		}
	}
	final := r.After[len(r.After)-1]
	if summary := Summarize(final); summary != body.Summary {
		return &Mismatch{"summary", -1, summary, body.Summary}
	}
	return nil
}

func sameMistakes(want, got []model.Mistake) error {
	if len(want) != len(got) {
		return &Mismatch{"mistakeEvent (length)", -1, len(want), len(got)}
	}
	for i := range want {
		if want[i] != got[i] {
			return &Mismatch{"mistakeEvent", i, want[i], got[i]}
		}
	}
	return nil
}

// snapshotFits reports whether a snapshot's counters equal the counters
// after some prefix of the keys that is possible at its time.
//
// Both times were rounded with Math.round on the client, from one monotonic
// clock. Rounding keeps order but can make two times equal, so a key logged
// at the same millisecond as the snapshot may have come just before it or
// just after. Keys strictly earlier must be in, keys strictly later out,
// and any split of the tied keys is accepted. On failure it returns the
// counters with every tied key in, for the error message.
func snapshotFits(after []model.TypingCounters, keys []model.KeyStroke, s model.TimeLineSnapshot) (model.TypingCounters, bool) {
	t := s.ElapsedTimeMs
	lo := sort.Search(len(keys), func(i int) bool { return keys[i].ElapsedMs >= t })
	hi := sort.Search(len(keys), func(i int) bool { return keys[i].ElapsedMs > t })
	for n := lo; n <= hi; n++ {
		if after[n] == s.TypingCounters {
			return after[n], true
		}
	}
	return after[hi], false
}
