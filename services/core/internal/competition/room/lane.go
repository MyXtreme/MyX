package room

import (
	"cmp"
	"errors"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/MyXtreme/MyX/services/core/internal/typing/ingest"
	"github.com/MyXtreme/MyX/services/core/internal/typing/metrics"
	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
	"github.com/MyXtreme/MyX/services/core/internal/typing/recording"
)

const (
	// maxLag is how long a key may be on its way. One that took longer counts
	// as typed maxLag before it came, or a player could type slowly and claim
	// to have been fast.
	maxLag = time.Second

	// slowestWord is the time a race gives per word: 10 WPM.
	slowestWord = 6 * time.Second
)

// ErrOutOfOrder means that a batch is missing, or came before the start. Drop
// the connection: a client that comes back sends everything after State.Seq.
var ErrOutOfOrder = errors.New("a batch of keys is missing or too early")

// Batch is the keys a racer typed since the last batch.
type Batch struct {
	Seq  int   `json:"seq"` // from 1, one higher each time
	Keys []Key `json:"keys"`
}

// Key is one key: a character or "Backspace".
type Key struct {
	Key string `json:"key"`
	At  int64  `json:"at"` // milliseconds since the start, by the client's clock
}

// Status is how a racer is doing.
type Status string

const (
	Typing   Status = "typing"
	Finished Status = "finished"
	Out      Status = "out" // left, stayed away, stopped typing, ran out of time, or cheated
)

// Lane is one player's run in a race. It types their keys again and times them
// itself, so nothing a client claims about its run is believed. Every now is
// the time since the start of the race. Like all of the room, a lane belongs
// to one goroutine.
type Lane struct {
	Player   Player
	Recorded bool // types itself again, from a recording

	mode    Mode
	typist  *recording.Typist
	status  Status
	seq     int
	keys    int           // how many came
	lastKey time.Duration // when the last key was typed
	heard   time.Duration // when the last batch came
	back    time.Duration // when the player came back; 0 if they were never away
}

// NewLane puts a player at the start of the text.
func NewLane(player Player, text string, mode Mode) *Lane {
	return &Lane{Player: player, mode: mode, typist: recording.NewTypist(text), status: Typing}
}

// Type types a batch. One that came before is skipped, so a client can send a
// batch twice. After any error the connection has to go.
func (l *Lane) Type(batch Batch, now time.Duration) error {
	if batch.Seq <= l.seq {
		return nil
	}
	if batch.Seq != l.seq+1 || now < 0 {
		return ErrOutOfOrder
	}
	l.seq, l.heard = batch.Seq, now

	lag := maxLag
	if l.back > 0 && now <= l.back+maxLag {
		lag += AwayLimit // typed while the connection was gone
	}
	for _, key := range batch.Keys {
		if l.keys++; l.keys > metrics.MaxKeys {
			l.Stop() // nobody types this much, and every key takes memory
		}
		if l.Done(now) {
			break
		}
		at := time.Duration(key.At) * time.Millisecond
		at = min(max(at, l.lastKey, now-lag), now)
		if l.timed() && at >= l.timeLimit() {
			break // after time was up
		}
		if key.Key != "Backspace" && utf8.RuneCountInString(key.Key) != 1 {
			continue // types nothing
		}
		l.lastKey = at
		l.typist.Press(key.Key, recording.KeyTime{ElapsedMs: at.Milliseconds()})
		if !l.timed() && l.typist.Completed() {
			l.finish(now)
		}
	}
	return nil
}

// Return notes that the player was away and came back: what they typed meanwhile
// comes now, and may be older than keys are otherwise. Before the start there
// was nothing to miss.
func (l *Lane) Return(now time.Duration) { l.back = max(l.back, now) }

// Stop takes a player who is still typing out of the race.
func (l *Lane) Stop() {
	if l.status == Typing {
		l.status = Out
	}
}

// Done reports whether the run is over: the text or the time ended, or the
// player is out.
func (l *Lane) Done(now time.Duration) bool {
	l.checkTime(now)
	return l.status != Typing
}

// finish ends the run with a place, unless nobody can have typed that fast.
func (l *Lane) finish(now time.Duration) {
	l.status = Finished
	if l.summary(now).WPM > ingest.MaxWPM {
		l.status = Out
	}
}

// checkTime ends the run when its time is up and the last keys have had time to
// arrive. That is how a timed race finishes, and how a slow one runs out.
func (l *Lane) checkTime(now time.Duration) {
	if l.status != Typing || now < l.timeLimit()+maxLag {
		return
	}
	if l.timed() {
		l.finish(now)
	} else {
		l.status = Out
	}
}

// Quiet is how long ago the player's last keys came.
func (l *Lane) Quiet(now time.Duration) time.Duration { return now - l.heard }

// Seq is the last batch that came.
func (l *Lane) Seq() int { return l.seq }

func (l *Lane) racer() Racer {
	return Racer{ID: l.Player.ID, Name: l.Player.Name, Recorded: l.Recorded}
}

func (l *Lane) timed() bool { return l.mode.CompleteOn == model.TimeEnd }

func (l *Lane) timeLimit() time.Duration {
	if l.timed() {
		return time.Duration(l.mode.Amount) * time.Second
	}
	return time.Duration(l.mode.Amount) * slowestWord
}

// LaneState is a racer's progress.
type LaneState struct {
	ID       string  `json:"id"` // the racer's
	Status   Status  `json:"status"`
	Position int     `json:"position"` // the text index of their caret
	WPM      float64 `json:"wpm"`      // since the start
}

// State is what the others see of the run.
func (l *Lane) State(now time.Duration) LaneState {
	l.checkTime(now)
	return LaneState{ID: l.Player.ID, Status: l.status, Position: l.typist.Position(), WPM: l.summary(now).WPM}
}

// summary computes the same numbers as for any run, up to now or its end.
func (l *Lane) summary(now time.Duration) metrics.Summary {
	end := max(now, 0)
	if l.timed() {
		end = min(end, l.timeLimit())
	} else if l.status == Finished {
		end = l.lastKey
	}
	return metrics.ComputeSummary([]metrics.SpeedSample{
		metrics.OriginSample,
		{ElapsedMs: end.Milliseconds(), TypingCounters: l.typist.Counters()},
	}, nil)
}

// Place is how somebody did in a race that is over.
type Place struct {
	Racer
	Place    int     `json:"place"` // from 1; 0 for one who didn't finish
	WPM      float64 `json:"wpm"`
	Accuracy float64 `json:"accuracy"`
}

// Standings ranks the lanes of a race that took until now: the fastest first,
// and last whoever didn't finish.
func Standings(lanes []*Lane, now time.Duration) []Place {
	ranked := slices.Clone(lanes)
	for _, lane := range ranked {
		lane.checkTime(now)
	}
	slices.SortStableFunc(ranked, func(a, b *Lane) int {
		if a.status != b.status && (a.status == Finished || b.status == Finished) {
			if a.status == Finished {
				return -1
			}
			return 1
		}
		return cmp.Compare(b.summary(now).WPM, a.summary(now).WPM)
	})
	places := make([]Place, len(ranked))
	for i, lane := range ranked {
		summary := lane.summary(now)
		places[i] = Place{Racer: lane.racer(), WPM: summary.WPM, Accuracy: summary.Accuracy}
		if lane.status == Finished {
			places[i].Place = i + 1
		}
	}
	return places
}
