package metrics

import (
	"slices"
	"unicode/utf8"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

// FinishedSession is a session ValidateSession accepted. TS narrows the
// type in place (`header.id: string` instead of `string | null`); Go can't,
// so the checked values are copied out of their pointers into plain fields.
// The embedded TypingSession still gives s.Header and s.Body.
type FinishedSession struct {
	model.TypingSession
	ID             string
	StartTimestamp int64
	EndTimestamp   int64
	Text           string
	Typed          string
}

// SessionProblem is why a session can't be analysed.
type SessionProblem string

// The server only ever validates finished uploads, so the TS "not-finished"
// problem (a client UI state) has no Go counterpart.
const (
	UnsupportedVersion   SessionProblem = "unsupported-version"
	NoTimestamps         SessionProblem = "no-timestamps"
	TooShort             SessionProblem = "too-short"
	ForceExit            SessionProblem = "force-exit"
	InvalidActivity      SessionProblem = "invalid-activity"
	InvalidReason        SessionProblem = "invalid-reason"
	InvalidConfiguration SessionProblem = "invalid-configuration"
	NoKeystrokes         SessionProblem = "no-keystrokes"
	IncompleteData       SessionProblem = "incomplete-data"
	NoSamples            SessionProblem = "no-samples"
	BadTimeline          SessionProblem = "bad-timeline"
	InvalidEvent         SessionProblem = "invalid-event"
	TooLarge             SessionProblem = "too-large"
)

const (
	// MinSessionMs is MIN_SESSION_MS.
	MinSessionMs = 500

	// The client snapshots every LoopTickMs, but browsers delay timers
	// (busy or hidden tabs), so both limits leave slack to avoid rejecting
	// honest runs. Tune them on real data.
	maxSnapshotGapMs = 3 * model.LoopTickMs
	timedToleranceMs = 1500

	// Far above any honest run. Replaying reads the text once per key, so
	// without limits a small upload could keep the server busy for minutes.
	maxTextBytes = 10_000
	maxKeys      = 10_000
)

// InvalidSessionError is why an upload was refused (422 invalid-session).
type InvalidSessionError struct {
	Problem SessionProblem
}

func (e *InvalidSessionError) Error() string {
	return "invalid session: " + string(e.Problem)
}

// ValidateSession reports whether an uploaded session is complete and well
// formed enough to analyse. It is stricter than the client's
// validateSession: the server can't assume the recorder worked or that
// nothing was lost or removed on the way.
//
// Only pauseEvent and mistakeEvent may be empty, and even they must be
// present ([], not missing or null). Whether the events agree with each
// other is recording.Verify's job, and whether they look human is the
// anti-cheat's.
//
// The error is always an *InvalidSessionError.
func ValidateSession(s model.TypingSession) (FinishedSession, error) {
	if problem := findProblem(s); problem != "" {
		return FinishedSession{}, &InvalidSessionError{Problem: problem}
	}
	return FinishedSession{
		TypingSession:  s,
		ID:             *s.Header.ID,
		StartTimestamp: *s.Header.StartTimestamp,
		EndTimestamp:   *s.Header.EndTimestamp,
		Text:           *s.Body.Text,
		Typed:          *s.Body.Typed,
	}, nil
}

// findProblem returns the first problem, or "" when there is none. The
// order matters: later checks rely on earlier ones (pointers are non-nil).
func findProblem(s model.TypingSession) SessionProblem {
	h, b := s.Header, s.Body

	if h.RecordVersion != model.RecordVersion {
		return UnsupportedVersion
	}
	if h.StartTimestamp == nil || h.EndTimestamp == nil || *h.StartTimestamp <= 0 {
		return NoTimestamps
	}
	if *h.EndTimestamp-*h.StartTimestamp < MinSessionMs {
		return TooShort
	}
	switch h.Activity {
	case model.Measure, model.Practice, model.Compete, model.Explore:
	default:
		return InvalidActivity
	}
	if problem := checkConfiguration(h); problem != "" {
		return problem
	}
	if b.Summary.Gross.TotalKeyPresses <= 0 || len(b.KeyEvent) == 0 {
		return NoKeystrokes
	}
	// Typed may be "" (everything was deleted again), but not missing.
	// A nil slice means the field was missing or null; [] decodes non-nil.
	if h.ID == nil || *h.ID == "" || b.Text == nil || *b.Text == "" || b.Typed == nil ||
		b.MistakeEvent == nil || b.PauseEvent == nil {
		return IncompleteData
	}
	if len(*b.Text) > maxTextBytes || len(b.KeyEvent) > maxKeys {
		return TooLarge
	}
	if len(b.TimeLine) == 0 {
		return NoSamples
	}
	if !timelineCovers(h, b.TimeLine) {
		return BadTimeline
	}
	if !eventsWellFormed(b) {
		return InvalidEvent
	}
	return ""
}

// checkConfiguration checks the end reason and the settings it depends on.
// A missing configuration decodes to zero values, so it fails here.
// Which durations an activity offers is an integrity check, not a shape one.
func checkConfiguration(h model.TypingSessionHeader) SessionProblem {
	c := h.Configuration
	switch c.CompleteOn {
	case model.TimeEnd:
		if c.Duration <= 0 {
			return InvalidConfiguration
		}
	case model.TextEnd:
		if c.WordRange <= 0 {
			return InvalidConfiguration
		}
	default:
		return InvalidConfiguration
	}

	switch h.Reason {
	case model.EndExit: // the user ended it on purpose
		return ""
	case model.EndForceExit: // cut off from outside: not a result
		return ForceExit
	case model.EndTime:
		if c.CompleteOn == model.TimeEnd {
			return ""
		}
	case model.EndText:
		if c.CompleteOn == model.TextEnd {
			return ""
		}
	}
	return InvalidReason
}

// timelineCovers reports whether the snapshots cover the whole run at about
// one per tick: no holes, no padding, and a length that fits the duration.
func timelineCovers(h model.TypingSessionHeader, timeline []model.TimeLineSnapshot) bool {
	previous := int64(0)
	for _, snap := range timeline {
		gap := snap.ElapsedTimeMs - previous
		if gap < 0 || gap > maxSnapshotGapMs {
			return false
		}
		previous = snap.ElapsedTimeMs
	}
	last := previous

	// One per tick, plus the one taken at stop, plus one spare.
	if int64(len(timeline)) > last/model.LoopTickMs+2 {
		return false
	}

	if h.Configuration.CompleteOn != model.TimeEnd {
		return true
	}
	limit := int64(h.Configuration.Duration) * 1000
	if last > limit+timedToleranceMs {
		return false
	}
	// Only a run that timed out must reach the limit; an exit may stop early.
	return h.Reason != model.EndTime || last >= limit-timedToleranceMs
}

// eventsWellFormed checks each event on its own.
func eventsWellFormed(b model.TypingSessionBody) bool {
	for _, k := range b.KeyEvent {
		switch k.Action {
		case model.ActionInsert, model.ActionDelete, model.ActionBlock,
			model.ActionIgnore, model.ActionShortcut:
		default:
			return false
		}
		if k.Key == "" || k.ElapsedMs < 0 {
			return false
		}
		// Only a shortcut has a longer name ("Enter"); routeKey.ts sends
		// every other key on as a single character.
		if k.Action != model.ActionShortcut && k.Key != "Backspace" && utf8.RuneCountInString(k.Key) != 1 {
			return false
		}
	}
	for _, m := range b.MistakeEvent {
		if !slices.Contains(model.MistakeTypes, m.Type) || m.ElapsedMs < 0 || m.Index < 0 {
			return false
		}
	}
	// The recorder closes every pause at stop, so none may be left open.
	for _, p := range b.PauseEvent {
		if p.Type != model.Pause && p.Type != model.AFK {
			return false
		}
		if p.StartElapsedMs < 0 || p.EndElapsedMs == nil || p.DurationMs == nil || *p.DurationMs < 0 {
			return false
		}
	}
	return true
}
