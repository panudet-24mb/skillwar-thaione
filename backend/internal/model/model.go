// Package model holds the domain types shared by the store, services and API.
package model

import (
	"encoding/json"
	"errors"
	"net/url"
	"time"
)

// Roles (FR2.3).
const (
	RoleCitizen = "citizen"
	RoleStaff   = "staff"
)

// ErrNotFound is returned by the store when a row does not exist or is not visible.
var ErrNotFound = errors.New("not found")

// User is a citizen or staff account (FR2).
type User struct {
	ID     int64  `json:"id"`
	Phone  string `json:"phone"`
	Name   string `json:"name"`
	NameEn string `json:"name_en,omitempty"`
	Role   string `json:"role"`
	// NationalIDMasked is shown to the user (x-xxxx-xxxxx-12-3).
	NationalIDMasked string `json:"national_id_masked,omitempty"`
	// NationalIDSealed is the AES-GCM copy from the database; NationalID is it decrypted
	// for filling forms. Neither is ever sent in JSON.
	NationalIDSealed string    `json:"-"`
	NationalID       string    `json:"-"`
	CreatedAt        time.Time `json:"-"`
}

// IsStaff reports whether the user may call the admin endpoints.
func (u User) IsStaff() bool { return u.Role == RoleStaff }

// HandbookEntry is one row of the OPDC citizen handbook (FR3.2).
type HandbookEntry struct {
	ID            string
	Ministry      string
	Agency        string
	ProcedureName string
	ProcedureType string
	Category      string
	Days          float64
	Fee           float64
	DocCount      int
	Criteria      string
	UpdatedAt     *time.Time
	SearchText    string
	Score         float64
}

// Source is the citation shape sent to clients.
type Source struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Agency string  `json:"agency"`
	Days   float64 `json:"days"`
	Fee    float64 `json:"fee"`
}

// ToSource converts a handbook row to its client citation.
func (h HandbookEntry) ToSource() Source {
	return Source{ID: h.ID, Title: h.ProcedureName, Agency: h.Agency, Days: h.Days, Fee: h.Fee}
}

// ChatMessage is one saved turn of a logged-in user's conversation (FR3.6).
type ChatMessage struct {
	Role      string    `json:"role"`
	Content   string    `json:"content"`
	Sources   []Source  `json:"sources"`
	CreatedAt time.Time `json:"created_at"`
}

// CCTVEvent is one event reported with an observation.
type CCTVEvent struct {
	Type        string `json:"type"`
	Description string `json:"description,omitempty"`
}

// CCTVObservation is aggregated camera metadata; it never carries images or identities (FR4).
type CCTVObservation struct {
	ID              int64       `json:"id"`
	CameraID        string      `json:"camera_id"`
	LocationName    string      `json:"location_name"`
	Lat             float64     `json:"lat"`
	Lng             float64     `json:"lng"`
	ObservedAt      time.Time   `json:"observed_at"`
	VehicleCount    int         `json:"vehicle_count"`
	PersonCount     int         `json:"person_count"`
	CongestionLevel string      `json:"congestion_level"`
	Events          []CCTVEvent `json:"events"`
	Source          string      `json:"source"`
	ReceivedAt      time.Time   `json:"received_at"`
}

// Observation sources: the CCTV team's ingest or the core's own vision check.
const (
	SourceIngest = "ingest"
	SourceVision = "vision"
)

// Alert kinds.
const (
	AlertTraffic = "traffic"
	AlertFlood   = "flood"
)

// Alert is a notice for one user, or for everyone when UserID is nil (FR4.1, FR3.4).
type Alert struct {
	ID         int64      `json:"id"`
	UserID     *int64     `json:"-"`
	Kind       string     `json:"kind"`
	Place      string     `json:"place"`
	Level      string     `json:"level"`
	Message    string     `json:"message"`
	CameraKey  string     `json:"camera_key"`
	FrameURL   string     `json:"frame_url"`
	ObservedAt time.Time  `json:"observed_at"`
	CreatedAt  time.Time  `json:"created_at"`
	ReadAt     *time.Time `json:"-"`
	Read       bool       `json:"read"`
	Public     bool       `json:"public"`
}

// AlertSubscription is a place a user follows.
type AlertSubscription struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"-"`
	Place     string    `json:"place"`
	CameraKey string    `json:"camera_key"`
	CreatedAt time.Time `json:"created_at"`
}

// Form field types (FR5.2).
const (
	FieldText     = "text"
	FieldDate     = "date"
	FieldTextarea = "textarea"
	FieldIDCard   = "id_card"
	FieldPhone    = "phone"
)

// FormField is one input of a form template.
type FormField struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Type     string `json:"type"`
	Required bool   `json:"required"`
}

// FormTemplate is a government form layout (FR5.1).
type FormTemplate struct {
	ID    int64  `json:"id"`
	Code  string `json:"code"`
	Title string `json:"title"`
	// Category groups documents by type, e.g. "มอบอำนาจ" or "คำร้อง".
	Category  string      `json:"category"`
	Agency    string      `json:"agency"`
	SourceURL string      `json:"source_url"`
	Fields    []FormField `json:"fields"`
}

// FormSummary is the list view of a template.
type FormSummary struct {
	ID        int64  `json:"id"`
	Code      string `json:"code"`
	Title     string `json:"title"`
	Category  string `json:"category"`
	Agency    string `json:"agency"`
	SourceURL string `json:"source_url"`
}

// Summary drops the fields of a template.
func (t FormTemplate) Summary() FormSummary {
	return FormSummary{ID: t.ID, Code: t.Code, Title: t.Title, Category: t.Category, Agency: t.Agency, SourceURL: t.SourceURL}
}

// ChatSession is one conversation in a user's chat history.
type ChatSession struct {
	SessionID string `json:"session_id"`
	// Title is the first question the user asked in the session.
	Title        string    `json:"title"`
	MessageCount int       `json:"message_count"`
	StartedAt    time.Time `json:"started_at"`
	LastAt       time.Time `json:"last_at"`
}

// FormData maps field keys to values.
type FormData map[string]string

// Submission is a filled form saved after the user confirmed it (FR5.4).
type Submission struct {
	ID               int64     `json:"id"`
	TemplateID       int64     `json:"template_id"`
	TemplateTitle    string    `json:"template_title"`
	TemplateCode     string    `json:"template_code"`
	TemplateCategory string    `json:"template_category"`
	UserID           int64     `json:"-"`
	Data             FormData  `json:"data"`
	CreatedAt        time.Time `json:"created_at"`
}

// FormDraft is a chat-built draft; it is never persisted by the backend (FR3.5).
type FormDraft struct {
	TemplateID    int64    `json:"template_id"`
	TemplateTitle string   `json:"template_title"`
	Data          FormData `json:"data"`
	MissingFields []string `json:"missing_fields"`
}

// Request is a submitted service request (FR6).
type Request struct {
	ID           int64     `json:"id"`
	RequestNo    string    `json:"request_no"`
	UserID       int64     `json:"-"`
	SubmissionID int64     `json:"submission_id"`
	Service      string    `json:"service"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// StatusChange is one row of a request's status history (FR6.2).
type StatusChange struct {
	FromStatus string    `json:"from_status"`
	ToStatus   string    `json:"to_status"`
	ChangedBy  string    `json:"changed_by"`
	Note       string    `json:"note"`
	ChangedAt  time.Time `json:"changed_at"`
}

// RequestDetail is a request with its history.
type RequestDetail struct {
	Request
	History []StatusChange `json:"history"`
}

// AdminRequest is a request as listed for staff.
type AdminRequest struct {
	Request
	UserPhone     string `json:"user_phone"`
	TemplateTitle string `json:"template_title"`
}

// MarshalSources encodes sources for a JSONB column, never null.
func MarshalSources(s []Source) []byte {
	if s == nil {
		s = []Source{}
	}
	b, _ := json.Marshal(s)
	return b
}

// FrameURL is the core API path that proxies a cctv-ai camera's latest JPEG.
func FrameURL(cameraKey string) string {
	if cameraKey == "" {
		return ""
	}
	return "/api/v1/cctv/frames/" + url.PathEscape(cameraKey)
}
