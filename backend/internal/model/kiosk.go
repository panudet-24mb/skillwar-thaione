package model

import "time"

// HandbookItem is a handbook row as shown on a kiosk service card.
type HandbookItem struct {
	ID            string     `json:"id"`
	Title         string     `json:"title"`
	Agency        string     `json:"agency"`
	Ministry      string     `json:"ministry"`
	Category      string     `json:"category"`
	ProcedureType string     `json:"procedure_type"`
	Days          float64    `json:"days"`
	Fee           float64    `json:"fee"`
	DocCount      int        `json:"doc_count"`
	Criteria      string     `json:"criteria"`
	UpdatedAt     *time.Time `json:"updated_at"`
	Score         float64    `json:"score,omitempty"`
}

// ToItem converts a handbook row for the kiosk.
func (h HandbookEntry) ToItem() HandbookItem {
	return HandbookItem{
		ID: h.ID, Title: h.ProcedureName, Agency: h.Agency, Ministry: h.Ministry, Category: h.Category,
		ProcedureType: h.ProcedureType, Days: h.Days, Fee: h.Fee, DocCount: h.DocCount,
		Criteria: h.Criteria, UpdatedAt: h.UpdatedAt, Score: h.Score,
	}
}

// Journey is one service a person is working on at a kiosk. SealedDraft never leaves the store layer.
type Journey struct {
	ID            int64      `json:"id"`
	RefCode       string     `json:"ref_code"`
	UserID        int64      `json:"-"`
	Service       string     `json:"service"`
	HandbookID    string     `json:"handbook_id"`
	TemplateID    int64      `json:"template_id"`
	TemplateTitle string     `json:"template_title"`
	Step          string     `json:"step"`
	Status        string     `json:"status"`
	FilledKeys    []string   `json:"filled_keys"`
	SubmissionID  *int64     `json:"submission_id"`
	RequestID     *int64     `json:"request_id"`
	RequestNo     string     `json:"request_no,omitempty"`
	StartedKiosk  string     `json:"started_kiosk"`
	LastKiosk     string     `json:"last_kiosk"`
	ConsentAt     *time.Time `json:"consent_at"`
	ExpiresAt     time.Time  `json:"expires_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	SealedDraft   []byte     `json:"-"`
	// Data is the decrypted draft, filled only for the journey's owner.
	Data FormData `json:"data,omitempty"`
}

// JourneyEvent is one row of the append-only step log. It never carries field values.
type JourneyEvent struct {
	ID        int64     `json:"id"`
	JourneyID int64     `json:"journey_id"`
	Kiosk     string    `json:"kiosk"`
	Event     string    `json:"event"`
	Step      string    `json:"step"`
	FieldKey  string    `json:"field_key"`
	Actor     string    `json:"actor"`
	InputMode string    `json:"input_mode"`
	CreatedAt time.Time `json:"created_at"`
}

// AdminJourney is a journey as listed for staff, without form values.
type AdminJourney struct {
	Journey
	UserPhone string `json:"user_phone"`
	UserName  string `json:"user_name"`
}

// JourneyUpdate is one change to a journey with the log rows it produces.
type JourneyUpdate struct {
	Step         string
	Status       string
	SealedDraft  []byte
	SetDraft     bool
	FilledKeys   []string
	ConsentAt    *time.Time
	LastKiosk    string
	ExpiresAt    time.Time
	SubmissionID *int64
	RequestID    *int64
	Events       []JourneyEvent
}
