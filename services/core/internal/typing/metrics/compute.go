package metrics

import (
	"github.com/MyXtreme/MyX/services/core/internal/typing/jsstr"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

// SchemaVersion is TypingMetrics.schemaVersion: bump it when the stored
// metrics change shape or meaning.
const SchemaVersion = 1

// TypingMetrics is the stored record of a run (computeMetrics.ts). Field
// order follows the TS, so the JSON reads the same on both sides.
type TypingMetrics struct {
	SchemaVersion int                       `json:"schemaVersion"`
	SessionID     string                    `json:"sessionId"`
	StartedAt     int64                     `json:"startedAt"`
	EndedAt       int64                     `json:"endedAt"`
	Mode          model.TypingConfiguration `json:"mode"`
	Totals        model.TypingCounters      `json:"totals"`
	Speed         SpeedSection              `json:"speed"`
	Accuracy      AccuracyMetrics           `json:"accuracy"`
	Consistency   ConsistencyAnalysis       `json:"consistency"`
	Engagement    EngagementAnalysis        `json:"engagement"`
	Progress      ProgressAnalysis          `json:"progress"`
	Derived       DerivedMetrics            `json:"derived"`
}

type SpeedSection struct {
	Windows SpeedWindows `json:"windows"`
	Summary SpeedValues  `json:"summary"`
}

// ComputeMetrics ports computeMetrics: build the samples once, then hand
// each analysis exactly what it needs.
func ComputeMetrics(session FinishedSession, windows SpeedWindows) TypingMetrics {
	header, body := session.Header, session.Body
	samples := ToSamples(session.TypingSession)
	final := FinalSample(samples)
	mistakes := DetectTranspositions(body.MistakeEvent)

	totals := TotalsOf(body.TimeLine)
	speed := AnalyzeSpeed(samples, windows)
	accuracy := AnalyzeAccuracy(final, mistakes)
	engagement := AnalyzeEngagement(body.PauseEvent)
	// text.length in JS: UTF-16 units, not len(session.Text), which is bytes.
	progress := AnalyzeProgress(header, jsstr.Len(session.Text), final)
	consistency := AnalyzeConsistency(samples)

	return TypingMetrics{
		SchemaVersion: SchemaVersion,
		SessionID:     session.ID,
		StartedAt:     session.StartTimestamp,
		EndedAt:       session.EndTimestamp,
		Mode:          header.Configuration,
		Totals:        totals,
		Speed:         SpeedSection{Windows: windows, Summary: speed},
		Accuracy:      accuracy,
		Consistency:   consistency,
		Engagement:    engagement,
		Progress:      progress,
		Derived:       DeriveCrossMetrics(speed, totals, engagement, progress),
	}
}
