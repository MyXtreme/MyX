package metrics

import (
	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
)

// SpeedSample is the counters at a moment, plus the words completed so far.
type SpeedSample struct {
	ElapsedMs int64
	model.TypingCounters
	Words int
}

// OriginSample is ORIGIN_SAMPLE: the zero value already is all zeros.
var OriginSample = SpeedSample{}

// ToSamples ports toSamples: the timeline as samples every metric is
// measured between. It starts at the origin; ticks closer than
// MinPointGapMs replace the previous one, and a time-end test never runs
// past its duration.
func ToSamples(session model.TypingSession) []SpeedSample {
	var wordEnds []int
	if t := session.Body.Text; t != nil && *t != "" { // JS: `text ? ... : []`
		wordEnds = text.FindWordEnds(jsstr.From(*t))
	}

	samples := []SpeedSample{OriginSample}
	for _, tick := range session.Body.TimeLine {
		sample := SpeedSample{
			ElapsedMs:      tick.ElapsedTimeMs,
			TypingCounters: tick.TypingCounters,
			Words:          text.CountWordsCompleted(wordEnds, tick.TextChars),
		}
		last := samples[len(samples)-1]
		if len(samples) > 1 && sample.ElapsedMs-last.ElapsedMs < model.MinPointGapMs {
			samples[len(samples)-1] = sample
		} else {
			samples = append(samples, sample)
		}
	}

	header := session.Header
	if header.Reason == model.EndTime && len(samples) > 1 {
		// A pointer into the slice: `final := samples[i]` would change a copy.
		final := &samples[len(samples)-1]
		final.ElapsedMs = min(final.ElapsedMs, int64(header.Configuration.Duration)*1000)
	}
	return samples
}

// FinalSample is the last sample: the end of the run.
func FinalSample(samples []SpeedSample) SpeedSample { return samples[len(samples)-1] }
