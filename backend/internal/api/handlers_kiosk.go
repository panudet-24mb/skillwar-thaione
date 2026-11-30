package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"thaione/backend/internal/ai"
	"thaione/backend/internal/forms"
	"thaione/backend/internal/kiosk"
	"thaione/backend/internal/model"
	"thaione/backend/internal/sealbox"
)

// KioskStore is the persistence of the kiosk endpoints (research/kiosk/kiosk-steps.md Phase 1-2).
type KioskStore interface {
	SearchHandbook(ctx context.Context, query string, limit int, minScore float64) ([]model.HandbookEntry, error)
	GetHandbookEntry(ctx context.Context, id string) (model.HandbookEntry, error)
	InsertUsage(ctx context.Context, kioskCode, event, category string, at time.Time) error
	CreateJourney(ctx context.Context, j model.Journey, first model.JourneyEvent) (model.Journey, error)
	GetJourney(ctx context.Context, id int64) (model.Journey, error)
	ListJourneys(ctx context.Context, userID int64, since time.Time) ([]model.Journey, error)
	UpdateJourney(ctx context.Context, id int64, u model.JourneyUpdate, now time.Time) (model.Journey, error)
	RecordConsent(ctx context.Context, j model.Journey, method string, u model.JourneyUpdate, now time.Time) (model.Journey, error)
	AddJourneyEvents(ctx context.Context, journeyID int64, events []model.JourneyEvent, now time.Time) error
	ExpireJourneys(ctx context.Context, now time.Time) (int64, error)
	ListAdminJourneys(ctx context.Context, status string) ([]model.AdminJourney, error)
	JourneyEvents(ctx context.Context, journeyID int64) ([]model.JourneyEvent, error)
	LogAccess(ctx context.Context, staffID, journeyID int64, reason string, now time.Time) error
}

var (
	errNotEditable = &apiError{Status: http.StatusConflict, Code: "journey_closed", Message: "เรื่องนี้ส่งแล้ว ยกเลิกแล้ว หรือหมดอายุแล้ว แก้ไขไม่ได้"}
	errNoConsent   = &apiError{Status: http.StatusConflict, Code: "consent_required", Message: "ต้องให้ความยินยอมก่อนกรอกข้อมูล"}
)

func (s *Server) kioskRoutes(mux *http.ServeMux, p string) {
	if s.Kiosk == nil || s.Seal == nil {
		return
	}
	mux.HandleFunc("GET "+p+"/handbook/search", s.handleHandbookSearch)
	mux.HandleFunc("GET "+p+"/handbook/{id}", s.handleHandbookGet)
	mux.HandleFunc("POST "+p+"/kiosk/usage", s.handleKioskUsage)
	mux.HandleFunc("POST "+p+"/kiosk/journeys", s.withUser(s.handleCreateJourney))
	mux.HandleFunc("GET "+p+"/kiosk/journeys", s.withUser(s.handleListJourneys))
	mux.HandleFunc("GET "+p+"/kiosk/journeys/{id}", s.withUser(s.handleGetJourney))
	mux.HandleFunc("PATCH "+p+"/kiosk/journeys/{id}", s.withUser(s.handleUpdateJourney))
	mux.HandleFunc("POST "+p+"/kiosk/journeys/{id}/consent", s.withUser(s.handleJourneyConsent))
	mux.HandleFunc("POST "+p+"/kiosk/journeys/{id}/events", s.withUser(s.handleJourneyEvent))
	mux.HandleFunc("POST "+p+"/kiosk/journeys/{id}/submit", s.withUser(s.handleSubmitJourney))
	mux.HandleFunc("POST "+p+"/kiosk/journeys/{id}/discard", s.withUser(s.handleDiscardJourney))
	mux.HandleFunc("GET "+p+"/admin/kiosk/journeys", s.withStaff(s.handleAdminListJourneys))
	mux.HandleFunc("GET "+p+"/admin/kiosk/journeys/{id}/events", s.withStaff(s.handleAdminJourneyEvents))
}

/* ---------- Phase 1: public, no login ---------- */

func (s *Server) handleHandbookSearch(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" || utf8.RuneCountInString(q) > 200 {
		s.writeError(w, r, badRequest("validation_failed", "ช่อง q: ต้องระบุคำค้น ไม่เกิน 200 ตัวอักษร", "q"))
		return
	}
	limit := 5
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 10 {
			s.writeError(w, r, badRequest("validation_failed", "ช่อง limit: ต้องเป็นตัวเลข 1 ถึง 10", "limit"))
			return
		}
		limit = n
	}
	entries, err := s.Kiosk.SearchHandbook(r.Context(), ai.SearchQuery(q), limit, ai.MinSourceScore)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]model.HandbookItem, 0, len(entries))
	for _, e := range entries {
		items = append(items, e.ToItem())
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleHandbookGet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" || len(id) > 64 {
		s.writeError(w, r, errNotFound)
		return
	}
	e, err := s.Kiosk.GetHandbookEntry(r.Context(), id)
	if err != nil {
		s.writeError(w, r, storeErr(err))
		return
	}
	writeJSON(w, http.StatusOK, e.ToItem())
}

type usageBody struct {
	Kiosk    string `json:"kiosk"`
	Event    string `json:"event"`
	Category string `json:"category"`
}

// handleKioskUsage stores an anonymous count. It never accepts query text or personal data.
func (s *Server) handleKioskUsage(w http.ResponseWriter, r *http.Request) {
	var b usageBody
	if err := decodeJSON(w, r, &b, true); err != nil {
		s.writeError(w, r, err)
		return
	}
	if !slices.Contains(kiosk.UsageEvents, b.Event) {
		s.writeError(w, r, badRequest("validation_failed", "ช่อง event: ไม่รู้จักเหตุการณ์นี้", "event"))
		return
	}
	code := kiosk.CleanKiosk(b.Kiosk)
	if code == "" {
		code = "unknown"
	}
	if err := s.Kiosk.InsertUsage(r.Context(), code, b.Event, kiosk.CleanLabel(b.Category, 60), s.Now()); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

/* ---------- Phase 2: journeys of a signed-in person ---------- */

// journeyView is a journey as its owner sees it.
type journeyView struct {
	model.Journey
	MissingFields []string `json:"missing_fields"`
}

func draftAAD(id int64) []byte { return []byte("kiosk-journey:" + strconv.FormatInt(id, 10)) }

func openDraft(box *sealbox.Box, j model.Journey) (model.FormData, error) {
	data := model.FormData{}
	if len(j.SealedDraft) == 0 {
		return data, nil
	}
	plain, err := box.Open(j.SealedDraft, draftAAD(j.ID))
	if err != nil {
		return nil, fmt.Errorf("open journey %d draft: %w", j.ID, err)
	}
	if err := json.Unmarshal(plain, &data); err != nil {
		return nil, fmt.Errorf("decode journey %d draft: %w", j.ID, err)
	}
	return data, nil
}

func sealDraft(box *sealbox.Box, id int64, data model.FormData) ([]byte, error) {
	if len(data) == 0 {
		return nil, nil
	}
	plain, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	return box.Seal(plain, draftAAD(id))
}

func filledKeys(t model.FormTemplate, data model.FormData) []string {
	keys := []string{}
	for _, f := range t.Fields {
		if data[f.Key] != "" {
			keys = append(keys, f.Key)
		}
	}
	return keys
}

// ownJourney loads a journey the user owns; another person's journey is a 404.
func (s *Server) ownJourney(r *http.Request, u model.User) (model.Journey, error) {
	id, err := pathID(r)
	if err != nil {
		return model.Journey{}, err
	}
	if _, err := s.Kiosk.ExpireJourneys(r.Context(), s.Now()); err != nil {
		s.log.Warn("expire journeys", "err", err)
	}
	j, err := s.Kiosk.GetJourney(r.Context(), id)
	if err != nil {
		return model.Journey{}, storeErr(err)
	}
	if j.UserID != u.ID {
		return model.Journey{}, errNotFound
	}
	return j, nil
}

func (s *Server) view(ctx context.Context, j model.Journey) (journeyView, error) {
	data, err := openDraft(s.Seal, j)
	if err != nil {
		return journeyView{}, err
	}
	j.Data = data
	j.SealedDraft = nil
	v := journeyView{Journey: j, MissingFields: []string{}}
	if t, err := s.Store.GetForm(ctx, j.TemplateID); err == nil {
		v.MissingFields = forms.MissingFields(t, data)
	}
	return v, nil
}

func (s *Server) writeJourney(w http.ResponseWriter, r *http.Request, status int, j model.Journey) {
	v, err := s.view(r.Context(), j)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, status, v)
}

// meta is the part every kiosk call sends about where and how the person acted.
type meta struct {
	Kiosk     string `json:"kiosk"`
	InputMode string `json:"input_mode"`
	Actor     string `json:"actor"`
}

func (m meta) check() (meta, error) {
	m.Kiosk = kiosk.CleanKiosk(m.Kiosk)
	if !slices.Contains(kiosk.InputModes, m.InputMode) {
		return m, badRequest("validation_failed", "ช่อง input_mode ไม่ถูกต้อง", "input_mode")
	}
	if !slices.Contains(kiosk.Actors, m.Actor) {
		return m, badRequest("validation_failed", "ช่อง actor ไม่ถูกต้อง", "actor")
	}
	return m, nil
}

func (m meta) event(name, step, field string) model.JourneyEvent {
	return model.JourneyEvent{Kiosk: m.Kiosk, Event: name, Step: step, FieldKey: field, Actor: m.Actor, InputMode: m.InputMode}
}

type createJourneyBody struct {
	meta
	TemplateID int64  `json:"template_id"`
	Service    string `json:"service"`
	HandbookID string `json:"handbook_id"`
}

func (s *Server) handleCreateJourney(w http.ResponseWriter, r *http.Request, u model.User) {
	var b createJourneyBody
	if err := decodeJSON(w, r, &b, true); err != nil {
		s.writeError(w, r, err)
		return
	}
	m, err := b.meta.check()
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	service := kiosk.CleanLabel(b.Service, 200)
	switch {
	case b.TemplateID <= 0:
		s.writeError(w, r, badRequest("validation_failed", "ต้องระบุ template_id", "template_id"))
		return
	case service == "":
		s.writeError(w, r, badRequest("validation_failed", "ช่อง service: ต้องระบุชื่อบริการ", "service"))
		return
	case len(b.HandbookID) > 64:
		s.writeError(w, r, badRequest("validation_failed", "ช่อง handbook_id ยาวเกินไป", "handbook_id"))
		return
	}
	if _, err := s.Store.GetForm(r.Context(), b.TemplateID); err != nil {
		s.writeError(w, r, storeErr(err))
		return
	}
	now := s.Now()
	j, err := s.Kiosk.CreateJourney(r.Context(), model.Journey{
		UserID: u.ID, Service: service, HandbookID: b.HandbookID, TemplateID: b.TemplateID,
		Step: kiosk.StepConsent, Status: kiosk.StatusActive, StartedKiosk: m.Kiosk,
		ExpiresAt: now.Add(kiosk.Retention), CreatedAt: now,
	}, m.event(kiosk.EventStarted, kiosk.StepConsent, ""))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.log.Info("journey started", "journey_id", j.ID, "user_id", u.ID, "kiosk", m.Kiosk)
	s.writeJourney(w, r, http.StatusCreated, j)
}

func (s *Server) handleListJourneys(w http.ResponseWriter, r *http.Request, u model.User) {
	now := s.Now()
	if _, err := s.Kiosk.ExpireJourneys(r.Context(), now); err != nil {
		s.log.Warn("expire journeys", "err", err)
	}
	items, err := s.Kiosk.ListJourneys(r.Context(), u.ID, now.Add(-kiosk.Retention))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	for i := range items {
		items[i].SealedDraft = nil
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleGetJourney(w http.ResponseWriter, r *http.Request, u model.User) {
	j, err := s.ownJourney(r, u)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.writeJourney(w, r, http.StatusOK, j)
}

type updateJourneyBody struct {
	meta
	Step   string            `json:"step"`
	Status string            `json:"status"`
	Data   map[string]string `json:"data"`
}

// handleUpdateJourney saves the step, pause/resume and changed fields, logging each change.
func (s *Server) handleUpdateJourney(w http.ResponseWriter, r *http.Request, u model.User) {
	var b updateJourneyBody
	if err := decodeJSON(w, r, &b, true); err != nil {
		s.writeError(w, r, err)
		return
	}
	m, err := b.meta.check()
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	j, err := s.ownJourney(r, u)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if !kiosk.CanEdit(j.Status) {
		s.writeError(w, r, errNotEditable)
		return
	}
	now := s.Now()
	upd := model.JourneyUpdate{LastKiosk: m.Kiosk, ExpiresAt: now.Add(kiosk.Retention)}

	switch b.Status {
	case "":
	case kiosk.StatusPaused:
		if j.Status != kiosk.StatusPaused {
			upd.Status = kiosk.StatusPaused
			upd.Events = append(upd.Events, m.event(kiosk.EventPaused, j.Step, ""))
		}
	case kiosk.StatusActive:
		if j.Status == kiosk.StatusPaused {
			upd.Status = kiosk.StatusActive
			upd.Events = append(upd.Events, m.event(kiosk.EventResumed, j.Step, ""))
		}
	default:
		s.writeError(w, r, badRequest("validation_failed", "ช่อง status: ใช้ได้เฉพาะ paused หรือ active", "status"))
		return
	}

	step := j.Step
	if b.Step != "" && b.Step != j.Step {
		if err := kiosk.CheckStepMove(b.Step, j.ConsentAt != nil); err != nil {
			s.writeError(w, r, &apiError{Status: http.StatusConflict, Code: "invalid_step", Message: err.Error(), Field: "step"})
			return
		}
		step = b.Step
		upd.Step = b.Step
		upd.Events = append(upd.Events, m.event(kiosk.EventStep, b.Step, ""))
	}

	if b.Data != nil {
		if j.ConsentAt == nil {
			s.writeError(w, r, errNoConsent)
			return
		}
		t, err := s.Store.GetForm(r.Context(), j.TemplateID)
		if err != nil {
			s.writeError(w, r, storeErr(err))
			return
		}
		current, err := openDraft(s.Seal, j)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		merged := model.FormData{}
		for k, v := range current {
			merged[k] = v
		}
		for k, v := range b.Data {
			merged[k] = v
		}
		cleaned := forms.Clean(t, merged)
		for _, f := range t.Fields {
			if _, sent := b.Data[f.Key]; !sent {
				continue
			}
			if err := forms.ValidateField(f, cleaned[f.Key]); err != nil {
				var fe *forms.FieldError
				if errors.As(err, &fe) {
					s.writeError(w, r, badRequest("validation_failed", fe.Error(), fe.Field))
					return
				}
				s.writeError(w, r, err)
				return
			}
			if cleaned[f.Key] != current[f.Key] {
				upd.Events = append(upd.Events, m.event(kiosk.EventFieldSaved, step, f.Key))
			}
		}
		sealed, err := sealDraft(s.Seal, j.ID, cleaned)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		upd.SetDraft, upd.SealedDraft, upd.FilledKeys = true, sealed, filledKeys(t, cleaned)
	}

	out, err := s.Kiosk.UpdateJourney(r.Context(), j.ID, upd, now)
	if err != nil {
		s.writeError(w, r, storeErr(err))
		return
	}
	s.writeJourney(w, r, http.StatusOK, out)
}

type consentBody struct {
	meta
	Method string `json:"method"`
}

func (s *Server) handleJourneyConsent(w http.ResponseWriter, r *http.Request, u model.User) {
	var b consentBody
	if err := decodeJSON(w, r, &b, true); err != nil {
		s.writeError(w, r, err)
		return
	}
	m, err := b.meta.check()
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if !slices.Contains(kiosk.ConsentMethods, b.Method) {
		s.writeError(w, r, badRequest("validation_failed", "ช่อง method: ใช้ touch, voice, sign หรือ volunteer_read", "method"))
		return
	}
	j, err := s.ownJourney(r, u)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if !kiosk.CanEdit(j.Status) {
		s.writeError(w, r, errNotEditable)
		return
	}
	if j.ConsentAt != nil {
		s.writeJourney(w, r, http.StatusOK, j)
		return
	}
	now := s.Now()
	out, err := s.Kiosk.RecordConsent(r.Context(), j, b.Method, model.JourneyUpdate{
		Step: kiosk.StepDocuments, Status: kiosk.StatusActive, ConsentAt: &now, LastKiosk: m.Kiosk,
		ExpiresAt: now.Add(kiosk.Retention),
		Events: []model.JourneyEvent{
			m.event(kiosk.EventConsented, kiosk.StepConsent, ""),
			m.event(kiosk.EventStep, kiosk.StepDocuments, ""),
		},
	}, now)
	if err != nil {
		s.writeError(w, r, storeErr(err))
		return
	}
	s.writeJourney(w, r, http.StatusOK, out)
}

type eventBody struct {
	meta
	Event string `json:"event"`
}

// handleJourneyEvent logs help, print and similar actions; printing is allowed after submit.
func (s *Server) handleJourneyEvent(w http.ResponseWriter, r *http.Request, u model.User) {
	var b eventBody
	if err := decodeJSON(w, r, &b, true); err != nil {
		s.writeError(w, r, err)
		return
	}
	m, err := b.meta.check()
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if !slices.Contains(kiosk.ClientEvents, b.Event) {
		s.writeError(w, r, badRequest("validation_failed", "ช่อง event: ไม่รู้จักเหตุการณ์นี้", "event"))
		return
	}
	j, err := s.ownJourney(r, u)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if j.Status == kiosk.StatusAbandoned || j.Status == kiosk.StatusExpired {
		s.writeError(w, r, errNotEditable)
		return
	}
	if err := s.Kiosk.AddJourneyEvents(r.Context(), j.ID, []model.JourneyEvent{m.event(b.Event, j.Step, "")}, s.Now()); err != nil {
		s.writeError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleSubmitJourney files the draft through the existing submission and request flow, then wipes the draft.
func (s *Server) handleSubmitJourney(w http.ResponseWriter, r *http.Request, u model.User) {
	var b meta
	if err := decodeJSON(w, r, &b, true); err != nil {
		s.writeError(w, r, err)
		return
	}
	m, err := b.check()
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	j, err := s.ownJourney(r, u)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if !kiosk.CanEdit(j.Status) {
		s.writeError(w, r, errNotEditable)
		return
	}
	if j.ConsentAt == nil {
		s.writeError(w, r, errNoConsent)
		return
	}
	t, err := s.Store.GetForm(r.Context(), j.TemplateID)
	if err != nil {
		s.writeError(w, r, storeErr(err))
		return
	}
	draft, err := openDraft(s.Seal, j)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	data := forms.Prefill(t, forms.Clean(t, draft), &u)
	if err := forms.Validate(t, data); err != nil {
		var fe *forms.FieldError
		if errors.As(err, &fe) {
			s.writeError(w, r, badRequest("validation_failed", fe.Error(), fe.Field))
			return
		}
		s.writeError(w, r, err)
		return
	}
	now := s.Now()
	sub, err := s.Store.CreateSubmission(r.Context(), u.ID, t.ID, data)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	req, err := s.Store.CreateRequest(r.Context(), u.ID, sub.ID, j.Service, now)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	out, err := s.Kiosk.UpdateJourney(r.Context(), j.ID, model.JourneyUpdate{
		Step: kiosk.StepDone, Status: kiosk.StatusSubmitted, SetDraft: true, SealedDraft: nil,
		FilledKeys: filledKeys(t, data), LastKiosk: m.Kiosk, SubmissionID: &sub.ID, RequestID: &req.ID,
		Events: []model.JourneyEvent{
			m.event(kiosk.EventSubmitted, kiosk.StepReview, ""),
			m.event(kiosk.EventStep, kiosk.StepDone, ""),
		},
	}, now)
	if err != nil {
		s.writeError(w, r, storeErr(err))
		return
	}
	s.log.Info("journey submitted", "journey_id", j.ID, "request_no", req.RequestNo)
	s.writeJourney(w, r, http.StatusOK, out)
}

func (s *Server) handleDiscardJourney(w http.ResponseWriter, r *http.Request, u model.User) {
	var b meta
	if err := decodeJSON(w, r, &b, true); err != nil {
		s.writeError(w, r, err)
		return
	}
	m, err := b.check()
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	j, err := s.ownJourney(r, u)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if !kiosk.CanEdit(j.Status) {
		s.writeError(w, r, errNotEditable)
		return
	}
	out, err := s.Kiosk.UpdateJourney(r.Context(), j.ID, model.JourneyUpdate{
		Status: kiosk.StatusAbandoned, SetDraft: true, SealedDraft: nil, FilledKeys: []string{}, LastKiosk: m.Kiosk,
		Events: []model.JourneyEvent{m.event(kiosk.EventDiscarded, j.Step, "")},
	}, s.Now())
	if err != nil {
		s.writeError(w, r, storeErr(err))
		return
	}
	s.writeJourney(w, r, http.StatusOK, out)
}

/* ---------- staff ---------- */

var journeyStatuses = []string{kiosk.StatusActive, kiosk.StatusPaused, kiosk.StatusSubmitted, kiosk.StatusAbandoned, kiosk.StatusExpired}

func (s *Server) handleAdminListJourneys(w http.ResponseWriter, r *http.Request, u model.User) {
	status := r.URL.Query().Get("status")
	if status != "" && !slices.Contains(journeyStatuses, status) {
		s.writeError(w, r, badRequest("validation_failed", "status ไม่ถูกต้อง", "status"))
		return
	}
	if _, err := s.Kiosk.ExpireJourneys(r.Context(), s.Now()); err != nil {
		s.log.Warn("expire journeys", "err", err)
	}
	items, err := s.Kiosk.ListAdminJourneys(r.Context(), status)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// handleAdminJourneyEvents shows a journey's step log (no form values) and records the access.
func (s *Server) handleAdminJourneyEvents(w http.ResponseWriter, r *http.Request, u model.User) {
	id, err := pathID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	j, err := s.Kiosk.GetJourney(r.Context(), id)
	if err != nil {
		s.writeError(w, r, storeErr(err))
		return
	}
	if err := s.Kiosk.LogAccess(r.Context(), u.ID, j.ID, "view_events", s.Now()); err != nil {
		s.writeError(w, r, err)
		return
	}
	events, err := s.Kiosk.JourneyEvents(r.Context(), j.ID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	j.SealedDraft = nil
	writeJSON(w, http.StatusOK, map[string]any{"journey": j, "events": events})
}
