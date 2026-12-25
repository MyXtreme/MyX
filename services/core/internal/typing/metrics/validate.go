package metrics

import (
	"errors"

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
	NoTimestamps   SessionProblem = "no-timestamps"
	TooShort       SessionProblem = "too-short"
	ForceExit      SessionProblem = "force-exit"
	NoKeystrokes   SessionProblem = "no-keystrokes"
	IncompleteData SessionProblem = "incomplete-data"
	NoSamples      SessionProblem = "no-samples"
)

// MinSessionMs is MIN_SESSION_MS.
const MinSessionMs = 500

// InvalidSessionError carries the problem, so the API can answer
// 422 {"error": "invalid-session", "problem": "..."}.
type InvalidSessionError struct {
	Problem SessionProblem
}

func (e *InvalidSessionError) Error() string {
	return "invalid session: " + string(e.Problem)
}

// errNotPorted makes the stub below fail loudly instead of passing.
var errNotPorted = errors.New("ValidateSession: not ported yet")

// ValidateSession ports validateSession: whether a session can be analysed,
// and why not. On success it returns the FinishedSession; on failure an
// *InvalidSessionError, checked in the same order as the TS.
//
// TODO(port): packages/typing-core/src/metrics/validateSession.ts.
// Go returns (value, error) where TS returns a tagged union
// `{valid: true, ...} | {valid: false, ...}`.
func ValidateSession(s model.TypingSession) (FinishedSession, error) {
	return FinishedSession{}, errNotPorted
}
