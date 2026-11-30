package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"thaione/backend/internal/model"
	"thaione/backend/internal/requests"
)

func TestHandbookIndexRanksOfficialNameFirstAndDropsUnrelated(t *testing.T) {
	idx := NewHandbookIndex([]model.HandbookEntry{
		{ID: "a", ProcedureName: "การขอมีบัตรประจำตัวประชาชนใหม่กรณีบัตรเดิมหมดอายุ (N)", Agency: "กรมการปกครอง"},
		{ID: "b", ProcedureName: "การออกบัตรประจำตัวคนพิการ กรณี บัตรหมดอายุ", Agency: "กรมส่งเสริมและพัฒนาคุณภาพชีวิตคนพิการ"},
		{ID: "c", ProcedureName: "ทะเบียนสมรส (N)", Agency: "กรมการปกครอง"},
	})
	hits := idx.Search("บัตรประจำตัวประชาชน หมดอายุ", 5, 0.3)
	if len(hits) == 0 || hits[0].ID != "a" {
		t.Fatalf("top hit = %+v, want id a", hits)
	}
	if got := idx.Search("สูตรทำต้มยำกุ้ง", 5, 0.5); len(got) != 0 {
		t.Errorf("unrelated query returned %d hits", len(got))
	}
	if got := idx.Search("ทะเบียนสมรส", 1, 0.3); len(got) != 1 || got[0].ID != "c" {
		t.Errorf("exact name search = %+v", got)
	}
}

// testStore connects to TEST_DATABASE_URL; tests are skipped without it.
func testStore(t *testing.T) *Store {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping PostgreSQL store tests")
	}
	ctx := context.Background()
	st, err := Open(ctx, url)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if err := st.Migrate(ctx); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(st.Close)
	return st
}

// uniquePhone returns a valid Thai mobile number unlikely to collide between runs.
func uniquePhone() string {
	return fmt.Sprintf("09%08d", time.Now().UnixNano()%100000000)
}

func TestStoreUsersLoginAndStaff(t *testing.T) {
	st, ctx := testStore(t), context.Background()
	phone := uniquePhone()
	u, err := st.LoginUser(ctx, phone, "สมชาย")
	if err != nil || u.Role != model.RoleCitizen || u.Name != "สมชาย" {
		t.Fatalf("first login = %+v, %v", u, err)
	}
	again, err := st.LoginUser(ctx, phone, "")
	if err != nil || again.ID != u.ID || again.Name != "สมชาย" {
		t.Fatalf("second login without name = %+v, %v", again, err)
	}
	if err := st.EnsureStaff(ctx, phone); err != nil {
		t.Fatal(err)
	}
	staff, _ := st.GetUser(ctx, u.ID)
	if staff.Role != model.RoleStaff {
		t.Errorf("role after EnsureStaff = %s", staff.Role)
	}
	if _, err := st.GetUser(ctx, -1); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("missing user err = %v", err)
	}
}

func TestStoreChatHistoryKeepsOrderPerUserAndSession(t *testing.T) {
	st, ctx := testStore(t), context.Background()
	u, _ := st.LoginUser(ctx, uniquePhone(), "")
	session := fmt.Sprintf("s-%d", time.Now().UnixNano())
	src := []model.Source{{ID: "x", Title: "ทะเบียนสมรส", Agency: "กรมการปกครอง"}}
	_ = st.SaveChatMessage(ctx, u.ID, session, model.ChatMessage{Role: "user", Content: "ถาม"})
	_ = st.SaveChatMessage(ctx, u.ID, session, model.ChatMessage{Role: "assistant", Content: "ตอบ", Sources: src})
	items, err := st.ChatHistory(ctx, u.ID, session, 10)
	if err != nil || len(items) != 2 || items[0].Role != "user" || items[1].Sources[0].ID != "x" {
		t.Fatalf("history = %+v, %v", items, err)
	}
	other, _ := st.LoginUser(ctx, uniquePhone(), "")
	if items, _ := st.ChatHistory(ctx, other.ID, session, 10); len(items) != 0 {
		t.Errorf("another user sees %d messages", len(items))
	}

	// Sessions list: newest first, titled by the first question, only the user's own.
	later := session + "-b"
	_ = st.SaveChatMessage(ctx, u.ID, later, model.ChatMessage{Role: "user", Content: "คำถามใหม่"})
	sessions, err := st.ChatSessions(ctx, u.ID, 10)
	if err != nil || len(sessions) != 2 || sessions[0].SessionID != later || sessions[1].Title != "ถาม" || sessions[1].MessageCount != 2 {
		t.Fatalf("sessions = %+v, %v", sessions, err)
	}
	if theirs, _ := st.ChatSessions(ctx, other.ID, 10); len(theirs) != 0 {
		t.Errorf("another user sees %d sessions", len(theirs))
	}
}

func TestStoreLatestObservationPerCamera(t *testing.T) {
	st, ctx := testStore(t), context.Background()
	camera := fmt.Sprintf("TEST-%d", time.Now().UnixNano())
	base := time.Now().Add(-time.Hour).Truncate(time.Second)
	for i, level := range []string{"low", "severe"} {
		_, err := st.InsertObservation(ctx, model.CCTVObservation{CameraID: camera, LocationName: "จุดทดสอบ", Lat: 13.7, Lng: 100.5,
			ObservedAt: base.Add(time.Duration(i) * time.Minute), VehicleCount: i, CongestionLevel: level})
		if err != nil {
			t.Fatal(err)
		}
	}
	latest, err := st.LatestObservations(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, o := range latest {
		if o.CameraID == camera {
			found++
			if o.CongestionLevel != "severe" {
				t.Errorf("latest level = %s, want severe", o.CongestionLevel)
			}
		}
	}
	if found != 1 {
		t.Errorf("camera appears %d times, want 1", found)
	}
}

func TestStoreSubmissionRequestAndStatusFlow(t *testing.T) {
	st, ctx := testStore(t), context.Background()
	tpl := model.FormTemplate{Code: "test_form", Title: "แบบทดสอบ", Fields: []model.FormField{{Key: "a", Label: "A", Type: "text", Required: true}}}
	if err := st.UpsertFormTemplate(ctx, tpl); err != nil {
		t.Fatal(err)
	}
	tpl, _ = st.GetFormByCode(ctx, "test_form")
	u, _ := st.LoginUser(ctx, uniquePhone(), "")
	staff, _ := st.LoginUser(ctx, uniquePhone(), "")
	sub, err := st.CreateSubmission(ctx, u.ID, tpl.ID, model.FormData{"a": "1"})
	if err != nil || sub.TemplateTitle != "แบบทดสอบ" || sub.Data["a"] != "1" {
		t.Fatalf("submission = %+v, %v", sub, err)
	}
	now := time.Now()
	r1, err := st.CreateRequest(ctx, u.ID, sub.ID, "ต่ออายุบัตรประจำตัวประชาชน", now)
	if err != nil || r1.Status != requests.StatusSubmitted {
		t.Fatalf("request = %+v, %v", r1, err)
	}
	r2, err := st.CreateRequest(ctx, u.ID, sub.ID, "อีกเรื่อง", now)
	if err != nil || r2.RequestNo <= r1.RequestNo {
		t.Fatalf("second number %s not after %s (%v)", r2.RequestNo, r1.RequestNo, err)
	}
	if _, err := st.UpdateRequestStatus(ctx, r1.ID, staff.ID, requests.StatusApproved, "", now); !errors.As(err, new(*requests.TransitionError)) {
		t.Errorf("submitted to approved err = %v, want TransitionError", err)
	}
	updated, err := st.UpdateRequestStatus(ctx, r1.ID, staff.ID, requests.StatusInReview, "รับเรื่อง", now)
	if err != nil || updated.Status != requests.StatusInReview {
		t.Fatalf("update = %+v, %v", updated, err)
	}
	detail, _ := st.GetRequest(ctx, r1.ID)
	if len(detail.History) != 2 || detail.History[1].ChangedBy != staff.Phone || detail.History[1].Note != "รับเรื่อง" {
		t.Errorf("history = %+v", detail.History)
	}
	admin, err := st.ListAdminRequests(ctx, requests.StatusInReview)
	if err != nil || len(admin) == 0 || admin[0].TemplateTitle == "" || admin[0].UserPhone == "" {
		t.Errorf("admin list = %+v, %v", admin, err)
	}
}
