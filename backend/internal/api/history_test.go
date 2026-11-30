package api

import (
	"net/http"
	"strings"
	"testing"

	"thaione/backend/internal/model"
)

func TestChatSessionsNeedsLoginAndListsSessions(t *testing.T) {
	f := newFixture(t)
	if rec := f.do("GET", "/api/v1/chat/sessions", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous = %d", rec.Code)
	}
	token := f.login(t, "0811111111", model.RoleCitizen)
	f.store.chat = append(f.store.chat, model.ChatMessage{Role: "user", Content: "ต่อใบขับขี่ทำยังไง"}, model.ChatMessage{Role: "assistant", Content: "ตอบ"})
	rec := f.do("GET", "/api/v1/chat/sessions", "", token)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ต่อใบขับขี่ทำยังไง") || !strings.Contains(rec.Body.String(), `"message_count":2`) {
		t.Errorf("sessions = %d %s", rec.Code, rec.Body)
	}
}

func TestFormsCarryCategory(t *testing.T) {
	f := newFixture(t)
	rec := f.do("GET", "/api/v1/forms", "", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"category":"มอบอำนาจ"`) || !strings.Contains(rec.Body.String(), `"category":"คำร้อง"`) {
		t.Errorf("forms = %d %s", rec.Code, rec.Body)
	}
}
