package ingest

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/MyXtreme/MyX/services/core/internal/typing/ingest/ingesttest"
	"github.com/MyXtreme/MyX/services/core/internal/typing/metrics"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/recording"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
)

func TestHonestRunsAreAccepted(t *testing.T) {
	words := ingesttest.Words(100)
	tests := []struct {
		name string
		run  ingesttest.Run
		mode Mode
	}{
		{"words", ingesttest.Run{}, Mode{model.Measure, model.TextEnd, 25, model.Difficulty{}}},
		{"time", ingesttest.Run{Text: words, Duration: 15}, Mode{model.Measure, model.TimeEnd, 15, model.Difficulty{}}},
		{"with a typo fixed", ingesttest.Run{Typed: "tha\b" + ingesttest.Words(25)[2:]}, Mode{model.Measure, model.TextEnd, 25, model.Difficulty{}}},
		{"a last word cut short", ingesttest.Run{Typed: strings.TrimSuffix(ingesttest.Words(25), "ps") + " "}, Mode{model.Measure, model.TextEnd, 25, model.Difficulty{}}},
		{"as fast as people get", ingesttest.Run{Text: words, GapMs: 40, Duration: 15}, Mode{model.Measure, model.TimeEnd, 15, model.Difficulty{}}},
		{"words of their own number", ingesttest.Run{Text: ingesttest.Words(40)}, Mode{model.Measure, model.TextEnd, 40, model.Difficulty{}}},
		{"ten minutes", ingesttest.Run{Text: ingesttest.Words(1500), Duration: 600}, Mode{model.Measure, model.TimeEnd, 600, model.Difficulty{}}},
		{"very slow", ingesttest.Run{GapMs: 2500}, Mode{model.Measure, model.TextEnd, 25, model.Difficulty{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Check(ingesttest.Record(tt.run))
			if err != nil {
				t.Fatal(err)
			}
			if len(got.Flags) != 0 {
				t.Errorf("flags = %v (%.0f WPM)", got.Flags, got.Metrics.Summary.RawWPM)
			}
			if got.Mode != tt.mode {
				t.Errorf("mode = %+v, want %+v", got.Mode, tt.mode)
			}
			if got.Metrics.Summary.WPM <= 0 || !got.Completed() {
				t.Errorf("wpm = %v, completed = %v", got.Metrics.Summary.WPM, got.Completed())
			}
		})
	}
}

func TestInvalidSessions(t *testing.T) {
	timed := ingesttest.Run{Text: ingesttest.Words(100), Duration: 15}
	tests := []struct {
		name   string
		run    ingesttest.Run
		breaks func(s *model.TypingSession)
		want   metrics.SessionProblem
	}{
		{"too long a time", ingesttest.Run{Text: ingesttest.Words(1500), Duration: 601}, nil, UnknownMode},
		{"too short a time", ingesttest.Run{Text: ingesttest.Words(100), Duration: 4}, nil, UnknownMode},
		{"too many words", ingesttest.Run{Text: ingesttest.Words(505)}, nil, UnknownMode},
		{"too few words", ingesttest.Run{Text: "the quick brown fox"}, nil, UnknownMode},
		{"fewer words than the mode says", ingesttest.Run{}, func(s *model.TypingSession) { s.Header.Configuration.WordRange = 50 }, WrongText},
		{"stopped halfway", ingesttest.Run{Typed: ingesttest.Words(15)}, nil, NotCompleted},
		{"a key after the end", ingesttest.Run{}, func(s *model.TypingSession) {
			s.Body.KeyEvent[len(s.Body.KeyEvent)-1].ElapsedMs += 5
		}, EventOutsideRun},
		// The timer may fire late, but the client types nothing more.
		{"a key after the time is up", timed, func(s *model.TypingSession) {
			s.Body.TimeLine[len(s.Body.TimeLine)-1].ElapsedTimeMs = 16_000
			s.Body.KeyEvent[len(s.Body.KeyEvent)-1].ElapsedMs = 15_001
		}, EventOutsideRun},
		{"a broken shape", ingesttest.Run{}, func(s *model.TypingSession) { s.Body.TimeLine = nil }, metrics.NoSamples},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := ingesttest.Record(tt.run)
			if tt.breaks != nil {
				tt.breaks(&s)
			}
			_, err := Check(s)
			if invalid, ok := errors.AsType[*metrics.InvalidSessionError](err); !ok || invalid.Problem != tt.want {
				t.Errorf("Check = %v, want %s", err, tt.want)
			}
		})
	}
}

func TestTamperedRunIsAMismatch(t *testing.T) {
	s := ingesttest.Record(ingesttest.Run{})
	s.Body.TimeLine[2].CorrectChars += 10
	_, err := Check(s)
	if _, ok := errors.AsType[*recording.Mismatch](err); !ok {
		t.Errorf("Check = %v, want a mismatch", err)
	}
}

func TestFlags(t *testing.T) {
	tests := []struct {
		name   string
		run    ingesttest.Run
		change func(s *model.TypingSession)
		want   []Flag
	}{
		{"a script on a timer", ingesttest.Run{Even: true}, nil, []Flag{TooEven}},
		{"faster than anyone", ingesttest.Run{GapMs: 30}, nil, []Flag{TooFast}},
		{"pasted", ingesttest.Run{GapMs: 2}, nil, []Flag{TooFast, Burst}},
		{"clocks that disagree", ingesttest.Run{}, func(s *model.TypingSession) { *s.Header.StartTimestamp -= 5000 }, []Flag{ClockMismatch}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := ingesttest.Record(tt.run)
			if tt.change != nil {
				tt.change(&s)
			}
			// A pasted run is over at once; the length check would refuse it.
			if *s.Header.EndTimestamp-*s.Header.StartTimestamp < metrics.MinSessionMs {
				*s.Header.StartTimestamp = *s.Header.EndTimestamp - metrics.MinSessionMs
			}
			got, err := Check(s)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got.Flags, tt.want) {
				t.Errorf("flags = %v, want %v", got.Flags, tt.want)
			}
		})
	}
}

// One long stop in the middle must not hide a mechanical rhythm.
func TestAPauseDoesNotHideAScript(t *testing.T) {
	var typedAt []int64
	for i := range int64(60) {
		typedAt = append(typedAt, i*100+i/30*5000)
	}
	if !isTooEven(typedAt) {
		t.Error("not flagged")
	}
}

func TestWhatRanks(t *testing.T) {
	quotes := text.Passages()
	quote := quotes[slices.IndexFunc(quotes, func(p *text.Passage) bool { return p.Words == 50 })]
	for name, tt := range map[string]struct {
		passage string
		want    bool
	}{
		"random words":             {ingesttest.Words(50), true},
		"a length without a board": {ingesttest.Words(45), false},
		"a quote":                  {quote.Text, false},
	} {
		run, err := Check(ingesttest.Record(ingesttest.Run{Text: tt.passage, Activity: model.Compete}))
		if err != nil {
			t.Fatal(err)
		}
		run.CheckTicket(&Ticket{Mode: run.Mode, Text: tt.passage, Age: time.Hour})
		if got := run.Ranks(); got != tt.want {
			t.Errorf("%s: ranks = %t, want %t; flags %v", name, got, tt.want, run.Flags)
		}
	}
}

func TestRunCutShortIsNotCompleted(t *testing.T) {
	s := ingesttest.Record(ingesttest.Run{Typed: ingesttest.Words(15)})
	s.Header.Reason = model.EndExit
	got, err := Check(s)
	if err != nil {
		t.Fatal(err)
	}
	if got.Completed() {
		t.Error("counts as completed")
	}
}

// The most work one upload can ask for: as much text and as many keys as
// allowed. It has to stay cheap, since a user may send many.
func BenchmarkLargestUpload(b *testing.B) {
	passage := strings.Repeat("aa ", 6666)
	for name, typed := range map[string]string{
		"typed to the end": passage,
		"one long word":    strings.Repeat("x\b", 9999),
	} {
		b.Run(name, func(b *testing.B) {
			s := ingesttest.Record(ingesttest.Run{Text: passage, Typed: typed, Duration: 600, GapMs: 20})
			for b.Loop() {
				if err := recording.Verify(s); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
