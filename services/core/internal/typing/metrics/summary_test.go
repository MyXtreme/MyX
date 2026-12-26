package metrics

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

// The idle, consistency and summary cases are the same as summary.test.ts in
// packages/typing-core: keep them in step.

func keyAt(ms int64) model.KeyStroke {
	return model.KeyStroke{ElapsedMs: ms, Key: "a", Action: model.ActionInsert}
}

func actionAt(ms int64, action model.KeyAction) model.KeyStroke {
	return model.KeyStroke{ElapsedMs: ms, Key: "a", Action: action}
}

// sample has all its text correct.
func sample(ms int64, typed, text int) SpeedSample {
	return SpeedSample{ElapsedMs: ms, TypingCounters: model.TypingCounters{
		TypedChars: typed, TextChars: text, CorrectChars: text,
	}}
}

func TestIdleSegments(t *testing.T) {
	tests := []struct {
		name string
		keys []model.KeyStroke
		end  int64
		want []IdleSegment
	}{
		{"a gap of exactly 400 ms is typing", []model.KeyStroke{keyAt(0), keyAt(400)}, 400, nil},
		{"a longer gap is a pause from 400 ms on", []model.KeyStroke{keyAt(0), keyAt(1999)}, 1999,
			[]IdleSegment{{model.Pause, 400, 1999}}},
		{"a gap of 2000 ms is afk", []model.KeyStroke{keyAt(0), keyAt(2000)}, 2000,
			[]IdleSegment{{model.AFK, 400, 2000}}},
		{"silence before the end counts", []model.KeyStroke{keyAt(0), keyAt(100)}, 1000,
			[]IdleSegment{{model.Pause, 500, 1000}}},
		{"a shortcut does not end a pause, an ignored key does",
			[]model.KeyStroke{
				keyAt(0), actionAt(300, model.ActionShortcut), keyAt(700), actionAt(900, model.ActionIgnore),
			}, 1300,
			[]IdleSegment{{model.Pause, 400, 700}}},
		{"nothing runs past the end", []model.KeyStroke{keyAt(0), keyAt(1200)}, 1000,
			[]IdleSegment{{model.Pause, 400, 1000}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if diff := cmp.Diff(tt.want, IdleSegments(tt.keys, tt.end)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestConsistency(t *testing.T) {
	tests := []struct {
		name    string
		samples []SpeedSample
		idle    []IdleSegment
		want    *float64
	}{
		{"even speed", []SpeedSample{{}, sample(1000, 5, 5), sample(2000, 10, 10)}, nil, new(100.0)},
		// Raw speeds 60 and 180: mean 120, standard deviation 60.
		{"uneven speed", []SpeedSample{{}, sample(1000, 5, 5), sample(2000, 20, 20)}, nil, new(50.0)},
		// The second second types 5 keys but deletes 3 characters.
		{"a correction costs nothing", []SpeedSample{{}, sample(1000, 5, 5), sample(2000, 10, 7)}, nil, new(100.0)},
		// A 1400 ms gap (1400-2800) leaves 600 ms of typing for 3 keys.
		{"a whole pause is left out", []SpeedSample{{}, sample(1000, 5, 5), sample(3000, 8, 8)},
			[]IdleSegment{{model.Pause, 1800, 2800}}, new(100.0)},
		{"one interval is too few", []SpeedSample{{}, sample(1000, 5, 5)}, nil, nil},
		{"short and idle intervals are skipped",
			[]SpeedSample{{}, sample(1000, 5, 5), sample(1400, 7, 7), sample(2400, 8, 8)},
			[]IdleSegment{{model.Pause, 1900, 2400}}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if diff := cmp.Diff(tt.want, consistencyOf(tt.samples, tt.idle)); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestComputeSummary(t *testing.T) {
	// Idle: 1000 ms paused, then 3600 + 4200 ms away.
	idle := IdleSegments([]model.KeyStroke{keyAt(0), keyAt(1400), keyAt(5400)}, 10000)
	got := ComputeSummary([]SpeedSample{{}, sample(10000, 50, 50)}, idle)
	want := Summary{WPM: 60, RawWPM: 60, Accuracy: 100, PausedPercent: 10, AFKPercent: 78}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestComputeDetails(t *testing.T) {
	at := func(ms int64, typed, errors, text, correct, backspaces int) SpeedSample {
		return SpeedSample{ElapsedMs: ms, TypingCounters: model.TypingCounters{
			TypedChars: typed, ErrorChars: errors, TextChars: text, CorrectChars: correct, Backspaces: backspaces,
		}}
	}
	// Slow, then 30 characters in the 3 s before 6 s, then slow again.
	samples := []SpeedSample{{}, at(3000, 5, 1, 5, 4, 0), at(6000, 35, 3, 33, 32, 2), at(12000, 50, 4, 48, 46, 2)}
	idle := []IdleSegment{{model.Pause, 500, 900}, {model.AFK, 7000, 9000}}
	mistakes := []model.Mistake{
		{Index: 1, Type: model.Incorrect, TypedCharacter: "e", ExpectedCharacter: "h"},
		{Index: 2, Type: model.Incorrect, TypedCharacter: "h", ExpectedCharacter: "e"},
		{Index: 9, Type: model.Extra, TypedCharacter: "x"},
	}

	got := ComputeDetails(samples, idle, mistakes)
	want := Details{
		DurationMs:     12000,
		StrictWPM:      48.0 / 5 / 0.2 * (1 - 4.0/50),
		BurstWPM:       120, // 30 characters = 6 words in 0.05 min
		StrictAccuracy: 92,
		Errors:         4,
		Corrected:      2,
		Uncorrected:    2,
		MistakesByType: map[model.MistakeType]int{model.Transposed: 2, model.Extra: 1},
		Backspaces:     2,
		PauseCount:     2,
	}
	if diff := cmp.Diff(want, got, cmpopts.EquateApprox(0, 1e-9)); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestDetailsWithoutMistakesEncodeAnEmptyObject(t *testing.T) {
	if got := ComputeDetails([]SpeedSample{{}, sample(1000, 5, 5)}, nil, nil).MistakesByType; got == nil {
		t.Error("MistakesByType is nil and would encode as null, want {}")
	}
}
