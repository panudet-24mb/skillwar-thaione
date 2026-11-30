// Package kiosk holds the rules of kiosk journeys (research/kiosk/kiosk-steps.md Phase 2):
// the step order, which statuses can change to which, and the allowed log events.
package kiosk

import (
	"crypto/rand"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Steps in the order a person goes through them.
const (
	StepConsent   = "consent"
	StepDocuments = "documents"
	StepForm      = "form"
	StepReview    = "review"
	StepDone      = "done"
)

// Steps lists every step in order.
var Steps = []string{StepConsent, StepDocuments, StepForm, StepReview, StepDone}

// Journey statuses.
const (
	StatusActive    = "active"
	StatusPaused    = "paused"
	StatusSubmitted = "submitted"
	StatusAbandoned = "abandoned"
	StatusExpired   = "expired"
)

// Retention is how long an unfinished journey keeps its draft (assumption in kiosk-steps.md 2.4).
const Retention = 90 * 24 * time.Hour

// ConsentVersion is the version of the consent text shown on the kiosk.
const ConsentVersion = "kiosk-consent-2026-11-v1"

// ConsentPurpose is what the consent covers.
const ConsentPurpose = "เก็บข้อมูลที่กรอกและขั้นตอนที่ทำ เพื่อทำเรื่องต่อและยื่นคำขอ"

// Client events a kiosk may log against a journey (server-made events are added by the API).
var ClientEvents = []string{"help_requested", "assisted", "printed", "read_aloud", "language_changed", "text_size_changed", "timeout_warning"}

// Server events written by the API itself.
const (
	EventStarted    = "started"
	EventConsented  = "consented"
	EventStep       = "step_entered"
	EventFieldSaved = "field_saved"
	EventPaused     = "paused"
	EventResumed    = "resumed"
	EventSubmitted  = "submitted"
	EventDiscarded  = "discarded"
	EventViewed     = "viewed"
)

// UsageEvents are the anonymous counts of Phase 1.
var UsageEvents = []string{"visit", "search", "view_service", "print", "help", "talk", "start_task", "reset"}

// InputModes say how the person used the kiosk.
var InputModes = []string{"", "touch", "voice", "keypad", "volunteer"}

// Actors who can act on a journey.
var Actors = []string{"", "self", "volunteer", "staff", "proxy"}

// ConsentMethods say how consent was given.
var ConsentMethods = []string{"touch", "voice", "sign", "volunteer_read"}

// StepIndex returns the position of a step, or -1.
func StepIndex(step string) int { return slices.Index(Steps, step) }

// ValidStep reports whether a client may move a journey to step. "done" is set only by submit.
func ValidStep(step string) bool { return step != StepDone && StepIndex(step) >= 0 }

// CanEdit reports whether the journey can still change.
func CanEdit(status string) bool { return status == StatusActive || status == StatusPaused }

// Open reports whether a journey should appear as unfinished work.
func Open(status string) bool { return status == StatusActive || status == StatusPaused }

// CheckStepMove rejects skipping consent: any step after consent needs consent first.
func CheckStepMove(to string, consented bool) error {
	if !ValidStep(to) {
		return fmt.Errorf("ขั้นตอน %q ไม่ถูกต้อง", to)
	}
	if to != StepConsent && !consented {
		return fmt.Errorf("ต้องให้ความยินยอมก่อนไปขั้น %q", to)
	}
	return nil
}

// CleanKiosk trims a kiosk code to a safe label (letters, digits, dash, underscore, max 40).
func CleanKiosk(code string) string {
	code = strings.TrimSpace(code)
	var b strings.Builder
	for _, r := range code {
		if r == '-' || r == '_' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' {
			b.WriteRune(r)
		}
		if b.Len() >= 40 {
			break
		}
	}
	return b.String()
}

// CleanLabel trims free-form category or service labels and caps their length.
func CleanLabel(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}

// refAlphabet avoids look-alike characters (0/O, 1/I) so people can read the code aloud.
const refAlphabet = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"

// NewRefCode makes the reference printed on the summary slip, e.g. K-7Q4M-2ZP9.
func NewRefCode() (string, error) {
	buf := make([]byte, 8)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, 0, 11)
	out = append(out, 'K', '-')
	for i, v := range buf {
		if i == 4 {
			out = append(out, '-')
		}
		out = append(out, refAlphabet[int(v)%len(refAlphabet)])
	}
	return string(out), nil
}
