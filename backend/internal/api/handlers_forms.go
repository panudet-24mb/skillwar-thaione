package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"thaione/backend/internal/forms"
	"thaione/backend/internal/model"
)

func pathID(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, errNotFound
	}
	return id, nil
}

// storeErr maps model.ErrNotFound to a 404.
func storeErr(err error) error {
	if errors.Is(err, model.ErrNotFound) {
		return errNotFound
	}
	return err
}

func (s *Server) handleListForms(w http.ResponseWriter, r *http.Request) {
	templates, err := s.Store.ListForms(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	items := make([]model.FormSummary, 0, len(templates))
	for _, t := range templates {
		items = append(items, t.Summary())
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleGetForm(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	t, err := s.Store.GetForm(r.Context(), id)
	if err != nil {
		s.writeError(w, r, storeErr(err))
		return
	}
	writeJSON(w, http.StatusOK, t)
}

type submissionRequest struct {
	TemplateID int64          `json:"template_id"`
	Data       model.FormData `json:"data"`
}

// handleCreateSubmission saves a form the user confirmed (FR5.3, FR5.4).
func (s *Server) handleCreateSubmission(w http.ResponseWriter, r *http.Request, u model.User) {
	var req submissionRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		s.writeError(w, r, err)
		return
	}
	if req.TemplateID <= 0 {
		s.writeError(w, r, badRequest("validation_failed", "ต้องระบุ template_id", "template_id"))
		return
	}
	t, err := s.Store.GetForm(r.Context(), req.TemplateID)
	if err != nil {
		s.writeError(w, r, storeErr(err))
		return
	}
	data := forms.Prefill(t, forms.Clean(t, req.Data), &u)
	if err := forms.Validate(t, data); err != nil {
		var fe *forms.FieldError
		if errors.As(err, &fe) {
			s.writeError(w, r, badRequest("validation_failed", fe.Error(), fe.Field))
			return
		}
		s.writeError(w, r, err)
		return
	}
	sub, err := s.Store.CreateSubmission(r.Context(), u.ID, t.ID, data)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, sub)
}

func (s *Server) handleListSubmissions(w http.ResponseWriter, r *http.Request, u model.User) {
	items, err := s.Store.ListSubmissions(r.Context(), u.ID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// visibleSubmission loads a submission the user may see: their own, or any for staff (FR2.4).
func (s *Server) visibleSubmission(r *http.Request, u model.User) (model.Submission, error) {
	id, err := pathID(r)
	if err != nil {
		return model.Submission{}, err
	}
	sub, err := s.Store.GetSubmission(r.Context(), id)
	if err != nil {
		return model.Submission{}, storeErr(err)
	}
	if sub.UserID != u.ID && !u.IsStaff() {
		return model.Submission{}, errNotFound
	}
	return sub, nil
}

func (s *Server) handleGetSubmission(w http.ResponseWriter, r *http.Request, u model.User) {
	sub, err := s.visibleSubmission(r, u)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, sub)
}

// handleDocument renders the printable form (FR5.4).
func (s *Server) handleDocument(w http.ResponseWriter, r *http.Request, u model.User) {
	sub, err := s.visibleSubmission(r, u)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	t, err := s.Store.GetForm(r.Context(), sub.TemplateID)
	if err != nil {
		s.writeError(w, r, storeErr(err))
		return
	}
	page, err := forms.RenderDocument(t, sub)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	h := w.Header()
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; frame-ancestors 'self' "+strings.Join(s.WebOrigins, " "))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(page)
}
