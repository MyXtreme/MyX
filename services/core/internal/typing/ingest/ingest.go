// Package ingest decides whether an uploaded run can be stored, and computes
// its numbers (docs/DATA_FLOW.md, "What the server checks"). It knows neither
// HTTP nor the database.
package ingest

import (
	"github.com/MyXtreme/MyX/services/core/internal/typing/metrics"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/recording"
	"github.com/MyXtreme/MyX/services/core/internal/typing/text"
)

// Checked is a run whose key log explains everything it claims.
type Checked struct {
	metrics.FinishedSession
	Mode Mode
	// The quote or story it was typed on; nil for random words. Only runs on
	// random words have bests and boards: a quote can be learned by heart.
	Passage *text.Passage
	// Why the run doesn't look typed by hand; empty for most runs.
	Flags   []Flag
	Metrics metrics.SessionMetrics
}

// Completed reports whether the run went to its end. One the user cut short
// is stored, but its speed doesn't compare with a full run's.
func (c Checked) Completed() bool { return c.Header.Reason != model.EndExit }

// Check runs the stages in order, cheapest first. The error is a
// *metrics.InvalidSessionError when the session is broken or impossible, or a
// *recording.Mismatch when its key log doesn't explain the rest of it.
func Check(session model.TypingSession) (Checked, error) {
	finished, err := metrics.ValidateSession(session)
	if err != nil {
		return Checked{}, err
	}
	if problem := findIntegrityProblem(finished); problem != "" {
		return Checked{}, &metrics.InvalidSessionError{Problem: problem}
	}
	if err := recording.Verify(session); err != nil {
		return Checked{}, err
	}
	return Checked{
		FinishedSession: finished,
		Mode:            modeOf(session.Header),
		Passage:         text.PassageOf(finished.Text),
		Flags:           findFlags(finished),
		Metrics:         metrics.ComputeMetrics(finished),
	}, nil
}
