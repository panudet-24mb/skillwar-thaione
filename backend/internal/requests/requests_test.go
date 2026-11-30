package requests

import (
	"errors"
	"testing"
	"time"
)

func TestFormatNumberUsesBangkokDate(t *testing.T) {
	// 2026-11-30 18:30 UTC is already 2026-12-01 in Bangkok.
	now := time.Date(2026, 11, 30, 18, 30, 0, 0, time.UTC)
	if got := FormatNumber(now, 7); got != "TH1-20261201-0007" {
		t.Errorf("FormatNumber = %s", got)
	}
}

func TestCheckTransitionAllowsTheDocumentedFlow(t *testing.T) {
	allowed := [][2]string{
		{StatusSubmitted, StatusInReview}, {StatusInReview, StatusApproved}, {StatusInReview, StatusRejected},
		{StatusApproved, StatusCompleted}, {StatusRejected, StatusCompleted},
	}
	for _, p := range allowed {
		if err := CheckTransition(p[0], p[1]); err != nil {
			t.Errorf("%s to %s rejected: %v", p[0], p[1], err)
		}
	}
}

func TestCheckTransitionRejectsIllegalChanges(t *testing.T) {
	illegal := [][2]string{
		{StatusSubmitted, StatusApproved}, {StatusSubmitted, StatusCompleted}, {StatusCompleted, StatusInReview},
		{StatusApproved, StatusRejected}, {StatusInReview, StatusInReview}, {"unknown", StatusInReview},
	}
	for _, p := range illegal {
		var te *TransitionError
		if err := CheckTransition(p[0], p[1]); !errors.As(err, &te) {
			t.Errorf("%s to %s allowed, want TransitionError", p[0], p[1])
		}
	}
	if IsValidStatus("cancelled") || !IsValidStatus(StatusCompleted) {
		t.Error("IsValidStatus wrong")
	}
}
