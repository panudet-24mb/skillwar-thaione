// Package requests holds the request number format and the status state machine (FR6).
package requests

import (
	"fmt"
	"time"
	_ "time/tzdata" // embed tz data so Asia/Bangkok loads in minimal containers
)

// Statuses (FR6.2).
const (
	StatusSubmitted = "submitted"
	StatusInReview  = "in_review"
	StatusApproved  = "approved"
	StatusRejected  = "rejected"
	StatusCompleted = "completed"
)

// transitions lists the allowed next statuses for each status.
var transitions = map[string][]string{
	StatusSubmitted: {StatusInReview},
	StatusInReview:  {StatusApproved, StatusRejected},
	StatusApproved:  {StatusCompleted},
	StatusRejected:  {StatusCompleted},
	StatusCompleted: {},
}

// TransitionError reports an illegal status change.
type TransitionError struct{ From, To string }

func (e *TransitionError) Error() string {
	return fmt.Sprintf("เปลี่ยนสถานะจาก %s เป็น %s ไม่ได้", e.From, e.To)
}

// IsValidStatus reports whether s is a known status.
func IsValidStatus(s string) bool {
	_, ok := transitions[s]
	return ok
}

// CheckTransition returns a *TransitionError unless from may move to to.
func CheckTransition(from, to string) error {
	for _, next := range transitions[from] {
		if next == to {
			return nil
		}
	}
	return &TransitionError{From: from, To: to}
}

var bangkok = loadBangkok()

func loadBangkok() *time.Location {
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		return time.FixedZone("ICT", 7*3600)
	}
	return loc
}

// NumberPrefix is the per-day prefix TH1-YYYYMMDD- in Bangkok time.
func NumberPrefix(now time.Time) string {
	return "TH1-" + now.In(bangkok).Format("20060102") + "-"
}

// FormatNumber builds a request number TH1-YYYYMMDD-NNNN (FR6.1).
func FormatNumber(now time.Time, seq int) string {
	return fmt.Sprintf("%s%04d", NumberPrefix(now), seq)
}
