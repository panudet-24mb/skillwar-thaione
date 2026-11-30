package api

import (
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"thaione/backend/internal/model"
	"thaione/backend/internal/requests"
)

type createRequestBody struct {
	SubmissionID int64  `json:"submission_id"`
	Service      string `json:"service"`
}

// handleCreateRequest files the user's own submission as a request (FR6.1, FR6.4).
func (s *Server) handleCreateRequest(w http.ResponseWriter, r *http.Request, u model.User) {
	var body createRequestBody
	if err := decodeJSON(w, r, &body, false); err != nil {
		s.writeError(w, r, err)
		return
	}
	service := strings.TrimSpace(body.Service)
	switch {
	case body.SubmissionID <= 0:
		s.writeError(w, r, badRequest("validation_failed", "ต้องระบุ submission_id", "submission_id"))
		return
	case service == "" || utf8.RuneCountInString(service) > 200:
		s.writeError(w, r, badRequest("validation_failed", "ช่อง service: ต้องระบุชื่อบริการ ไม่เกิน 200 ตัวอักษร", "service"))
		return
	}
	sub, err := s.Store.GetSubmission(r.Context(), body.SubmissionID)
	if err != nil || sub.UserID != u.ID {
		s.writeError(w, r, errNotFound)
		return
	}
	req, err := s.Store.CreateRequest(r.Context(), u.ID, sub.ID, service, s.Now())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.log.Info("request created", "request_no", req.RequestNo, "user_id", u.ID)
	writeJSON(w, http.StatusCreated, req)
}

func (s *Server) handleListRequests(w http.ResponseWriter, r *http.Request, u model.User) {
	items, err := s.Store.ListRequests(r.Context(), u.ID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// handleGetRequest returns 404 for another citizen's request (FR2.4).
func (s *Server) handleGetRequest(w http.ResponseWriter, r *http.Request, u model.User) {
	id, err := pathID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	detail, err := s.Store.GetRequest(r.Context(), id)
	if err != nil {
		s.writeError(w, r, storeErr(err))
		return
	}
	if detail.UserID != u.ID && !u.IsStaff() {
		s.writeError(w, r, errNotFound)
		return
	}
	writeJSON(w, http.StatusOK, detail)
}

func (s *Server) handleAdminListRequests(w http.ResponseWriter, r *http.Request, u model.User) {
	status := r.URL.Query().Get("status")
	if status != "" && !requests.IsValidStatus(status) {
		s.writeError(w, r, badRequest("validation_failed", "status ไม่ถูกต้อง", "status"))
		return
	}
	items, err := s.Store.ListAdminRequests(r.Context(), status)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

type statusBody struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

// handleAdminUpdateStatus moves a request through the state machine (FR6.2).
func (s *Server) handleAdminUpdateStatus(w http.ResponseWriter, r *http.Request, u model.User) {
	id, err := pathID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var body statusBody
	if err := decodeJSON(w, r, &body, false); err != nil {
		s.writeError(w, r, err)
		return
	}
	note := strings.TrimSpace(body.Note)
	switch {
	case !requests.IsValidStatus(body.Status):
		s.writeError(w, r, badRequest("validation_failed", "status ต้องเป็น submitted, in_review, approved, rejected หรือ completed", "status"))
		return
	case utf8.RuneCountInString(note) > 1000:
		s.writeError(w, r, badRequest("validation_failed", "note ยาวเกิน 1000 ตัวอักษร", "note"))
		return
	}
	req, err := s.Store.UpdateRequestStatus(r.Context(), id, u.ID, body.Status, note, s.Now())
	var te *requests.TransitionError
	switch {
	case errors.As(err, &te):
		s.writeError(w, r, &apiError{Status: http.StatusConflict, Code: "invalid_transition", Message: te.Error()})
		return
	case err != nil:
		s.writeError(w, r, storeErr(err))
		return
	}
	s.log.Info("request status changed", "request_id", id, "to", body.Status, "staff_id", u.ID)
	writeJSON(w, http.StatusOK, req)
}
