// Package ingesttest records runs for tests, the way the client does.
package ingesttest

import (
	"math/rand/v2"
	"strings"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/recording"
)

// Run is a run to record. The zero value of a field picks a default.
type Run struct {
	ID       string         // 0195f000-0000-7000-8000-000000000001
	Text     string         // Words(25)
	Typed    string         // Text; "\b" is a backspace
	GapMs    int64          // the mean time between keys: 150
	Even     bool           // every gap the same, as a script types
	Duration int            // seconds, for a timed run; otherwise the text ends it
	EndedAt  int64          // Unix ms: 2026-12-28T12:00:00Z
	Activity model.Activity // model.Measure
}

// Words is a passage of n words.
func Words(n int) string {
	return strings.TrimSuffix(strings.Repeat("the quick brown fox jumps ", n/5), " ")
}

// Record types the run and returns what the client would upload.
func Record(run Run) model.TypingSession {
	if run.ID == "" {
		run.ID = "0195f000-0000-7000-8000-000000000001"
	}
	if run.Text == "" {
		run.Text = Words(25)
	}
	if run.Typed == "" {
		run.Typed = run.Text
	}
	if run.GapMs == 0 {
		run.GapMs = 150
	}
	if run.Activity == "" {
		run.Activity = model.Measure
	}
	if run.EndedAt == 0 {
		run.EndedAt = 1_798_459_200_000
	}
	random := rand.New(rand.NewPCG(1, 2)) // the same run every time

	var keys []model.KeyStroke
	at := int64(0)
	for _, char := range run.Typed {
		key := string(char)
		if key == "\b" {
			key = "Backspace"
		}
		if len(keys) > 0 && run.Even {
			at += run.GapMs
		} else if len(keys) > 0 {
			at += run.GapMs/2 + random.Int64N(run.GapMs+1)
		}
		if run.Duration > 0 && at >= int64(run.Duration)*1000 {
			break
		}
		keys = append(keys, model.KeyStroke{ElapsedMs: at, Key: key})
	}
	end := keys[len(keys)-1].ElapsedMs
	config := model.TypingConfiguration{Duration: 30, WordRange: len(strings.Fields(run.Text)), CompleteOn: model.TextEnd}
	reason := model.EndText
	if run.Duration > 0 {
		end = int64(run.Duration) * 1000
		config = model.TypingConfiguration{Duration: run.Duration, WordRange: 25, CompleteOn: model.TimeEnd}
		reason = model.EndTime
	}
	start := run.EndedAt - end
	for i := range keys {
		keys[i].Timestamp = start + keys[i].ElapsedMs
	}

	replayed := recording.Replay(run.Text, keys)
	var timeline []model.TimeLineSnapshot
	snapshot := func(ms int64) {
		typed := 0
		for typed < len(keys) && keys[typed].ElapsedMs <= ms {
			typed++
		}
		timeline = append(timeline, model.TimeLineSnapshot{
			TimeStamp: start + ms, ElapsedTimeMs: ms, DeltaTimeMs: model.LoopTickMs,
			TypingCounters: replayed.After[typed],
		})
	}
	for ms := int64(model.LoopTickMs); ms < end; ms += model.LoopTickMs {
		snapshot(ms)
	}
	snapshot(end)

	mistakes := replayed.Mistakes
	if mistakes == nil {
		mistakes = []model.Mistake{} // the client sends [], never null
	}
	return model.TypingSession{
		Header: model.TypingSessionHeader{
			RecordVersion: model.RecordVersion, Activity: run.Activity, ID: &run.ID,
			StartTimestamp: &start, EndTimestamp: &run.EndedAt, Configuration: config, Reason: reason,
		},
		Body: model.TypingSessionBody{
			Text: &run.Text, Typed: &replayed.Typed, TimeLine: timeline, PauseEvent: []model.PauseSegment{},
			MistakeEvent: mistakes, KeyEvent: replayed.KeyEvent,
			Summary: recording.Summarize(replayed.After[len(keys)]),
		},
	}
}
