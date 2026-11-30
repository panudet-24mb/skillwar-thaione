package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"thaione/backend/internal/ai"
	"thaione/backend/internal/model"
)

const (
	maxChatMessageLength = 2000
	historyTurns         = 12
	chatTimeout          = 150 * time.Second
)

var sessionIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)

type chatRequest struct {
	Message   string `json:"message"`
	SessionID string `json:"session_id"`
}

// handleChat streams the assistant answer as SSE (FR3, NFR2). Auth is optional;
// history is persisted only for logged-in users (FR3.6).
func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	user, err := s.optionalUser(r, false)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	req, err := parseChatRequest(w, r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		s.writeError(w, r, errors.New("response writer does not support streaming"))
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), chatTimeout)
	defer cancel()
	history := s.loadHistory(ctx, user, req.SessionID)

	h := w.Header()
	h.Set("Content-Type", "text/event-stream; charset=utf-8")
	h.Set("Cache-Control", "no-cache")
	h.Set("Connection", "keep-alive")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	emit := func(event string, data any) error { return writeEvent(w, flusher, event, data) }

	out, err := s.Assistant.Run(ctx, ai.Input{Message: req.Message, History: history, User: user}, emit)
	if err != nil {
		if r.Context().Err() == nil {
			s.log.Error("chat failed", "err", err)
			_ = emit("error", apiError{Code: "ai_unavailable", Message: "ผู้ช่วย AI ไม่พร้อมใช้งานชั่วคราว กรุณาลองใหม่ หรือโทรสายด่วน 1111"})
		}
		return
	}
	s.saveHistory(ctx, user, req.SessionID, req.Message, out)
	_ = emit("done", map[string]string{"session_id": req.SessionID})
}

func parseChatRequest(w http.ResponseWriter, r *http.Request) (chatRequest, error) {
	var req chatRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		return req, err
	}
	req.Message = strings.TrimSpace(req.Message)
	if req.Message == "" {
		return req, badRequest("validation_failed", "ช่อง message: ต้องพิมพ์ข้อความ", "message")
	}
	if utf8.RuneCountInString(req.Message) > maxChatMessageLength {
		return req, badRequest("validation_failed", "ช่อง message: ยาวเกิน 2000 ตัวอักษร", "message")
	}
	if req.SessionID == "" {
		req.SessionID = newSessionID()
	} else if !sessionIDPattern.MatchString(req.SessionID) {
		return req, badRequest("validation_failed", "ช่อง session_id: ใช้ได้เฉพาะ A-Z a-z 0-9 _ - ยาว 8 ถึง 64 ตัว", "session_id")
	}
	return req, nil
}

func newSessionID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func writeEvent(w http.ResponseWriter, f http.Flusher, event string, data any) error {
	payload, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("encode %s event: %w", event, err)
	}
	if _, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, payload); err != nil {
		return err
	}
	f.Flush()
	return nil
}

func (s *Server) loadHistory(ctx context.Context, user *model.User, sessionID string) []model.ChatMessage {
	if user == nil {
		return s.sessions.get(sessionID)
	}
	history, err := s.Store.ChatHistory(ctx, user.ID, sessionID, historyTurns)
	if err != nil {
		s.log.Error("load chat history", "err", err)
		return nil
	}
	return history
}

func (s *Server) saveHistory(ctx context.Context, user *model.User, sessionID, question string, out ai.Output) {
	now := s.Now()
	turns := []model.ChatMessage{
		{Role: "user", Content: question, Sources: []model.Source{}, CreatedAt: now},
		{Role: "assistant", Content: out.Answer, Sources: out.Sources, CreatedAt: now},
	}
	if user == nil {
		s.sessions.append(sessionID, turns...)
		return
	}
	for _, t := range turns {
		if err := s.Store.SaveChatMessage(ctx, user.ID, sessionID, t); err != nil {
			s.log.Error("save chat history", "err", err)
			return
		}
	}
}

func (s *Server) handleChatHistory(w http.ResponseWriter, r *http.Request, u model.User) {
	sessionID := r.URL.Query().Get("session_id")
	if !sessionIDPattern.MatchString(sessionID) {
		s.writeError(w, r, badRequest("validation_failed", "ต้องระบุ session_id ที่ถูกต้อง", "session_id"))
		return
	}
	items, err := s.Store.ChatHistory(r.Context(), u.ID, sessionID, 200)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// handleChatSessions lists the signed-in user's past conversations, most recent first.
func (s *Server) handleChatSessions(w http.ResponseWriter, r *http.Request, u model.User) {
	items, err := s.Store.ChatSessions(r.Context(), u.ID, 50)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
