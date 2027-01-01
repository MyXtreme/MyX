package leaderboard

import "time"

// Period is how far back a board looks.
type Period string

const (
	Day     Period = "day"
	Week    Period = "week"
	AllTime Period = "all"
)

// Periods is every period; a run counts in all of them.
var Periods = []Period{Day, Week, AllTime}

// span is one day, one week or all time. Days and weeks are those of UTC, so
// everyone's board starts over at the same moment; weeks start on Monday.
type span struct {
	key  string    // 'day:2027-01-01', 'week:2026-12-28' or 'all'
	ends time.Time // zero for all time
}

// spanAt returns the period's span that at falls in.
func (p Period) spanAt(at time.Time) span {
	at = at.UTC()
	start := time.Date(at.Year(), at.Month(), at.Day(), 0, 0, 0, 0, time.UTC)
	days := 1
	switch p {
	case AllTime:
		return span{key: string(AllTime)}
	case Week:
		start = start.AddDate(0, 0, -(int(start.Weekday())+6)%7)
		days = 7
	}
	return span{key: string(p) + ":" + start.Format(time.DateOnly), ends: start.AddDate(0, 0, days)}
}
