package api

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"thaione/backend/internal/auth"
	"thaione/backend/internal/model"
)

const maxNameLength = 100

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	checks := map[string]string{"db": "ok", "ai": "ok"}
	status, code := "ok", http.StatusOK
	if err := s.Store.Ping(ctx); err != nil {
		checks["db"] = "error: database unreachable"
		s.log.Warn("health db", "err", err)
	}
	if err := s.AIHealth.Check(ctx); err != nil {
		checks["ai"] = "error: " + err.Error()
	}
	if checks["db"] != "ok" || checks["ai"] != "ok" {
		status, code = "degraded", http.StatusServiceUnavailable
	}
	// cctv_ai is reported but does not fail the check: chat degrades to DB observations.
	checks["cctv_ai"] = "disabled"
	if s.CCTV != nil {
		checks["cctv_ai"] = "ok"
		if err := s.CCTV.Check(ctx); err != nil {
			checks["cctv_ai"] = "error: " + err.Error()
		}
	}
	writeJSON(w, code, map[string]any{"status": status, "checks": checks})
}

type loginRequest struct {
	Phone string `json:"phone"`
	Name  string `json:"name"`
}

// handleLogin signs in with a phone number only; there is no OTP (FR2.1, demo only).
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		s.writeError(w, r, err)
		return
	}
	phone, err := auth.NormalizePhone(req.Phone)
	if err != nil {
		s.writeError(w, r, badRequest("validation_failed", "ช่อง phone: "+err.Error(), "phone"))
		return
	}
	name := strings.TrimSpace(req.Name)
	if utf8.RuneCountInString(name) > maxNameLength {
		s.writeError(w, r, badRequest("validation_failed", "ช่อง name: ยาวเกิน 100 ตัวอักษร", "name"))
		return
	}
	user, err := s.Store.LoginUser(r.Context(), phone, name)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	token, err := s.Tokens.Issue(user.ID, user.Role)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.log.Info("login", "user_id", user.ID, "role", user.Role)
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": user})
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request, u model.User) {
	writeJSON(w, http.StatusOK, u)
}
