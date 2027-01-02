package room

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/MyXtreme/MyX/services/core/internal/typing/metrics"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

var (
	twoWords = Mode{Activity: model.Compete, CompleteOn: model.TextEnd, Amount: 2}
	tenSecs  = Mode{Activity: model.Compete, CompleteOn: model.TimeEnd, Amount: 10}
)

// batch types the text from a time on, a key every gap milliseconds.
func batch(seq int, text string, from, gap int64) Batch {
	b := Batch{Seq: seq}
	for _, char := range text {
		b.Keys = append(b.Keys, Key{Key: string(char), At: from})
		from += gap
	}
	return b
}

func mustType(t *testing.T, lane *Lane, b Batch, now time.Duration) {
	t.Helper()
	if err := lane.Type(b, now); err != nil {
		t.Fatal(err)
	}
}

func TestALaneFinishesItsText(t *testing.T) {
	lane := NewLane(Player{ID: "ada"}, "the fox", twoWords)
	mustType(t, lane, batch(1, "the", 500, 100), 800*time.Millisecond)
	if got := lane.State(time.Second); got.Position != 3 || got.Status != Typing || got.WPM != 36 {
		t.Errorf("after a second: %+v, want 3 characters at 36 WPM", got)
	}
	mustType(t, lane, batch(2, " fox", 1700, 100), 2100*time.Millisecond)
	// 7 characters in the 2 seconds up to the last key; later time is not theirs.
	if got := lane.State(9 * time.Second); !lane.Done(9*time.Second) || got.Status != Finished || got.WPM != 42 {
		t.Errorf("finished: %+v, want 42 WPM", got)
	}
}

func TestATimedLaneEndsWithTheTime(t *testing.T) {
	lane := NewLane(Player{ID: "ada"}, "the fox jumps over the dog", tenSecs)
	mustType(t, lane, batch(1, "the fox", 1000, 100), 2*time.Second)
	mustType(t, lane, Batch{Seq: 2, Keys: []Key{{" ", 9999}, {"j", 10_000}}}, 10_500*time.Millisecond)
	if lane.Done(10_900 * time.Millisecond) {
		t.Error("over before the last keys could come")
	}
	got := lane.State(11 * time.Second)
	if got.Status != Finished || !lane.Done(11*time.Second) || got.Position != 8 || math.Abs(got.WPM-9.6) > 1e-9 {
		t.Errorf("%+v, want 8 characters in 10 seconds", got)
	}
}

func TestLateKeysCantBuySpeed(t *testing.T) {
	claimed := batch(1, "the fox", 100, 50) // all typed within half a second
	honest := NewLane(Player{}, "the fox", twoWords)
	mustType(t, honest, claimed, 500*time.Millisecond)
	late := NewLane(Player{}, "the fox", twoWords)
	mustType(t, late, claimed, 5*time.Second) // but they came much later
	back := NewLane(Player{}, "the fox", twoWords)
	back.Return(5 * time.Second)
	mustType(t, back, claimed, 5*time.Second) // after a dropped connection that's normal
	later := NewLane(Player{}, "the fox", twoWords)
	later.Return(2 * time.Second)
	mustType(t, later, claimed, 5*time.Second) // but not for the rest of the race

	for name, tt := range map[string]struct {
		lane *Lane
		end  time.Duration
	}{
		"honest": {honest, 400 * time.Millisecond},
		"late":   {late, 4 * time.Second},
		"back":   {back, 400 * time.Millisecond},
		"later":  {later, 4 * time.Second},
	} {
		if tt.lane.lastKey != tt.end {
			t.Errorf("%s: finished at %v, want %v", name, tt.lane.lastKey, tt.end)
		}
	}
	early := NewLane(Player{}, "the fox", twoWords)
	mustType(t, early, batch(1, "the", 60_000, 1), time.Second)
	if early.lastKey != time.Second {
		t.Errorf("a key from the future counts at %v, want when it came", early.lastKey)
	}
}

func TestNobodyTypesThatFast(t *testing.T) {
	text := "the quick brown fox jumps over the lazy dog"
	words := Mode{Activity: model.Compete, CompleteOn: model.TextEnd, Amount: 9}
	for gap, want := range map[int64]Status{10: Out, 40: Finished} { // 1200 WPM and 300
		lane := NewLane(Player{}, text, words)
		mustType(t, lane, batch(1, text, 0, gap), time.Duration(gap*int64(len(text)))*time.Millisecond)
		if got := lane.State(5 * time.Second).Status; got != want {
			t.Errorf("a key every %d ms: %s, want %s", gap, got, want)
		}
	}
	timed := NewLane(Player{}, strings.Repeat(text+" ", 20), Mode{Activity: model.Compete, CompleteOn: model.TimeEnd, Amount: 5})
	mustType(t, timed, batch(1, strings.Repeat(text+" ", 5), 0, 1), time.Second)
	if got := timed.State(6 * time.Second).Status; got != Out {
		t.Errorf("215 characters in 5 seconds: %s", got)
	}
}

func TestALaneTakesOnlySoManyKeys(t *testing.T) {
	lane := NewLane(Player{}, "the fox", twoWords)
	mustType(t, lane, batch(1, strings.Repeat("x", metrics.MaxKeys), 0, 0), time.Second)
	if lane.Done(time.Second) {
		t.Error("out before the limit")
	}
	mustType(t, lane, batch(2, "x", 0, 0), time.Second)
	if got := lane.State(time.Second).Status; got != Out {
		t.Errorf("one key too many: %s, want %s", got, Out)
	}
}

func TestBatchesComeInOrder(t *testing.T) {
	lane := NewLane(Player{}, "the fox", twoWords)
	if err := lane.Type(batch(1, "t", 0, 0), -time.Millisecond); !errors.Is(err, ErrOutOfOrder) {
		t.Errorf("before the start: %v", err)
	}
	mustType(t, lane, batch(1, "th", 100, 100), time.Second)
	mustType(t, lane, batch(1, "th", 100, 100), time.Second) // sent again
	if err := lane.Type(batch(3, "e", 400, 0), time.Second); !errors.Is(err, ErrOutOfOrder) {
		t.Errorf("a gap: %v", err)
	}
	if got := lane.State(time.Second); got.Position != 2 || lane.Seq() != 1 {
		t.Errorf("%+v, seq %d; want the first batch once", got, lane.Seq())
	}
}

func TestStandings(t *testing.T) {
	slow, fast := NewLane(Player{ID: "slow"}, "the fox", twoWords), NewLane(Player{ID: "fast"}, "the fox", twoWords)
	gone, lost := NewLane(Player{ID: "gone"}, "the fox", twoWords), NewLane(Player{ID: "lost"}, "the fox", twoWords)
	mustType(t, slow, batch(1, "the fox", 1000, 300), 3*time.Second)
	mustType(t, fast, batch(1, "the fox", 1000, 100), 2*time.Second)
	gone.Stop()
	mustType(t, lost, batch(1, "the f", 100, 10), 300*time.Millisecond)
	if lost.Done(12*time.Second) || !lost.Done(13*time.Second) {
		t.Error("two words get 12 seconds, and a second to arrive")
	}

	places := Standings([]*Lane{gone, slow, lost, fast}, 13*time.Second)
	var got []string
	for _, p := range places {
		got = append(got, p.ID)
	}
	if want := []string{"fast", "slow", "lost", "gone"}; len(got) != 4 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] || got[3] != want[3] {
		t.Errorf("order = %v, want %v", got, want)
	}
	if places[0].Place != 1 || places[1].Place != 2 || places[2].Place != 0 || places[3].Place != 0 {
		t.Errorf("places = %+v; who doesn't finish has none", places)
	}
}
