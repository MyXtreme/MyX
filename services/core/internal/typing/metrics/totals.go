package metrics

import "github.com/MyXtreme/MyX/services/core/internal/typing/model"

// TotalsOf ports totalsOf: the counters as of the last timeline snapshot.
func TotalsOf(timeLine []model.TimeLineSnapshot) model.TypingCounters {
	return timeLine[len(timeLine)-1].TypingCounters
}
