package ingest

import (
	"slices"
	"strings"
	"time"

	"github.com/MyXtreme/MyX/services/core/internal/typing/model"
)

// Ticket is what the server remembers of a passage it issued for a ranked run.
type Ticket struct {
	Mode    Mode
	Text    string
	Age     time.Duration // since it was issued, by the server's clock
	Expired bool
}

// Signs that a ranked run can't be compared with the others. Like the
// plausibility flags they keep the run in the history and off the board.
const (
	NoTicket    Flag = "no-ticket"    // none, unknown, or already used
	WrongTicket Flag = "wrong-ticket" // issued for another mode or passage
	Late        Flag = "late"         // enough time to rehearse the passage
	TooSoon     Flag = "too-soon"     // took longer than the ticket has existed
)

// maxLead is how much longer a run may claim to be than its ticket has
// existed: the two lengths come from different clocks.
const maxLead = time.Second

// CheckTicket adds the flags of a ranked run, whose ticket is nil when it has
// none. Runs of other activities need no ticket.
func (c *Checked) CheckTicket(ticket *Ticket) {
	if c.Mode.Activity != model.Compete {
		return
	}
	if ticket == nil {
		c.Flags = append(c.Flags, NoTicket)
		return
	}
	// A timed run uses as much of the passage as it needs.
	passageFits := c.Text == ticket.Text
	if c.Mode.CompleteOn == model.TimeEnd {
		passageFits = strings.HasPrefix(ticket.Text, c.Text)
	}
	if c.Mode != ticket.Mode || !passageFits {
		c.Flags = append(c.Flags, WrongTicket)
	}
	if ticket.Expired {
		c.Flags = append(c.Flags, Late)
	}
	elapsedMs := c.Body.TimeLine[len(c.Body.TimeLine)-1].ElapsedTimeMs
	if time.Duration(elapsedMs)*time.Millisecond > ticket.Age+maxLead {
		c.Flags = append(c.Flags, TooSoon)
	}
}

// Ranks reports whether the run belongs on a board. Call it after CheckTicket.
func (c *Checked) Ranks() bool {
	return c.Mode.Activity == model.Compete && c.Completed() && len(c.Flags) == 0
}

// Offered reports whether the apps offer the mode's duration or word count.
func (m Mode) Offered() bool {
	switch m.CompleteOn {
	case model.TimeEnd:
		return slices.Contains(durations, m.Amount)
	case model.TextEnd:
		return slices.Contains(wordRanges, m.Amount)
	}
	return false
}
