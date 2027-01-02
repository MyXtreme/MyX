package room

import "time"

// replay types a recording into its lane, at the times it was typed.
type replay struct {
	lane *Lane
	keys []Key // still to come
}

func newReplay(recording Recording, script Script) *replay {
	lane := NewLane(recording.Player, script.Text, script.Mode)
	lane.Recorded = true
	return &replay{lane: lane, keys: recording.Keys}
}

// play types what the recording has up to now, the time since the start.
func (r *replay) play(now time.Duration) {
	due := 0
	for due < len(r.keys) && time.Duration(r.keys[due].At)*time.Millisecond <= now {
		due++
	}
	if due > 0 {
		_ = r.lane.Type(Batch{Seq: r.lane.Seq() + 1, Keys: r.keys[:due]}, now) // in order, by construction
		r.keys = r.keys[due:]
	}
}
