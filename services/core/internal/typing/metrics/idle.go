package metrics

import "github.com/MyXtreme/MyX/services/core/internal/typing/model"

// IdleSegment is a stretch without typing.
type IdleSegment struct {
	Type           model.PauseType
	StartMs, EndMs int64
}

// IdleSegments ports idleSegments: the idle stretches of a run, from the
// gaps between its keys. It reads the key log and not the uploaded
// pauseEvent, because recording.Verify checks the key log and can't check
// pauseEvent. Shortcuts are not activity.
func IdleSegments(keys []model.KeyStroke, endMs int64) []IdleSegment {
	var segments []IdleSegment
	last := int64(0) // the first key starts the run

	activityAt := func(ms int64) {
		gap := ms - last
		if gap > model.PauseMs {
			kind := model.Pause
			if gap >= model.AFKMs {
				kind = model.AFK
			}
			segments = append(segments, IdleSegment{Type: kind, StartMs: last + model.PauseMs, EndMs: ms})
		}
		last = ms
	}

	for _, key := range keys {
		if key.Action != model.ActionShortcut {
			activityAt(min(key.ElapsedMs, endMs))
		}
	}
	activityAt(endMs)
	return segments
}

// idleMsOf is the total idle time of one type.
func idleMsOf(segments []IdleSegment, kind model.PauseType) int64 {
	total := int64(0)
	for _, s := range segments {
		if s.Type == kind {
			total += s.EndMs - s.StartMs
		}
	}
	return total
}

// idleMsBetween is the idle time of any type inside [fromMs, toMs].
func idleMsBetween(segments []IdleSegment, fromMs, toMs int64) int64 {
	total := int64(0)
	for _, s := range segments {
		total += max(0, min(s.EndMs, toMs)-max(s.StartMs, fromMs))
	}
	return total
}
