package metrics

import "github.com/MyXtreme/MyX/services/core/internal/typing/model"

// TotalsOf ports totalsOf: the counters as of the last timeline snapshot.
//
// TODO(port): packages/typing-core/src/metrics/totals.ts. One line: the
// snapshot embeds model.TypingCounters, so you can return that field.
func TotalsOf(timeLine []model.TimeLineSnapshot) model.TypingCounters {
	return model.TypingCounters{}
}
