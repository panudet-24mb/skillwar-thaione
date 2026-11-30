package api

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"thaione/backend/internal/ai"
	"thaione/backend/internal/auth"
	"thaione/backend/internal/forms"
	"thaione/backend/internal/model"
	"thaione/backend/internal/requests"
)

// memStore is an in-memory Store for handler tests.
type memStore struct {
	mu          sync.Mutex
	pingErr     error
	users       map[int64]model.User
	templates   []model.FormTemplate
	submissions map[int64]model.Submission
	requests    map[int64]model.RequestDetail
	obs         []model.CCTVObservation
	chat        []model.ChatMessage
	alertsData  memAlerts
	// byNationalID maps the national ID HMAC to a user id.
	byNationalID map[string]int64
}

func newMemStore() *memStore {
	tpls := forms.Templates()
	for i := range tpls {
		tpls[i].ID = int64(i + 1)
	}
	return &memStore{users: map[int64]model.User{}, templates: tpls, submissions: map[int64]model.Submission{}, requests: map[int64]model.RequestDetail{}}
}

func (m *memStore) Ping(context.Context) error { return m.pingErr }
func (m *memStore) LoginUser(_ context.Context, phone, name string) (model.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id, u := range m.users {
		if u.Phone == phone {
			if name != "" {
				u.Name = name
				m.users[id] = u
			}
			return u, nil
		}
	}
	u := model.User{ID: int64(len(m.users) + 1), Phone: phone, Name: name, Role: model.RoleCitizen}
	m.users[u.ID] = u
	return u, nil
}
func (m *memStore) LoginByNationalID(_ context.Context, lookup, sealed, name, nameEn string) (model.User, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.byNationalID == nil {
		m.byNationalID = map[string]int64{}
	}
	if id, ok := m.byNationalID[lookup]; ok {
		u := m.users[id]
		if name != "" {
			u.Name = name
		}
		if nameEn != "" {
			u.NameEn = nameEn
		}
		m.users[id] = u
		return u, false, nil
	}
	u := model.User{ID: int64(len(m.users) + 1), Name: name, NameEn: nameEn, Role: model.RoleCitizen, NationalIDSealed: sealed}
	m.users[u.ID] = u
	m.byNationalID[lookup] = u.ID
	return u, true, nil
}
func (m *memStore) FindByNationalID(_ context.Context, lookup string) (model.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if id, ok := m.byNationalID[lookup]; ok {
		return m.users[id], nil
	}
	return model.User{}, model.ErrNotFound
}
func (m *memStore) GetUser(_ context.Context, id int64) (model.User, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	u, ok := m.users[id]
	if !ok {
		return u, model.ErrNotFound
	}
	return u, nil
}
func (m *memStore) SaveChatMessage(_ context.Context, _ int64, _ string, msg model.ChatMessage) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.chat = append(m.chat, msg)
	return nil
}
func (m *memStore) ChatSessions(context.Context, int64, int) ([]model.ChatSession, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.chat) == 0 {
		return []model.ChatSession{}, nil
	}
	title := ""
	for _, c := range m.chat {
		if c.Role == "user" {
			title = c.Content
			break
		}
	}
	return []model.ChatSession{{SessionID: "s1", Title: title, MessageCount: len(m.chat)}}, nil
}
func (m *memStore) ChatHistory(context.Context, int64, string, int) ([]model.ChatMessage, error) {
	return append([]model.ChatMessage{}, m.chat...), nil
}
func (m *memStore) InsertObservation(_ context.Context, o model.CCTVObservation) (model.CCTVObservation, error) {
	o.ID = int64(len(m.obs) + 1)
	m.obs = append(m.obs, o)
	return o, nil
}
func (m *memStore) LatestObservations(context.Context) ([]model.CCTVObservation, error) {
	return m.obs, nil
}
func (m *memStore) ListForms(context.Context) ([]model.FormTemplate, error) { return m.templates, nil }
func (m *memStore) GetForm(_ context.Context, id int64) (model.FormTemplate, error) {
	for _, t := range m.templates {
		if t.ID == id {
			return t, nil
		}
	}
	return model.FormTemplate{}, model.ErrNotFound
}
func (m *memStore) CreateSubmission(_ context.Context, userID, templateID int64, data model.FormData) (model.Submission, error) {
	s := model.Submission{ID: int64(len(m.submissions) + 1), TemplateID: templateID, UserID: userID, Data: data, CreatedAt: time.Now()}
	m.submissions[s.ID] = s
	return s, nil
}
func (m *memStore) GetSubmission(_ context.Context, id int64) (model.Submission, error) {
	s, ok := m.submissions[id]
	if !ok {
		return s, model.ErrNotFound
	}
	return s, nil
}
func (m *memStore) ListSubmissions(context.Context, int64) ([]model.Submission, error) {
	return nil, nil
}
func (m *memStore) CreateRequest(_ context.Context, userID, submissionID int64, service string, now time.Time) (model.Request, error) {
	r := model.Request{ID: int64(len(m.requests) + 1), UserID: userID, SubmissionID: submissionID, Service: service, Status: requests.StatusSubmitted, CreatedAt: now, UpdatedAt: now}
	r.RequestNo = requests.FormatNumber(now, int(r.ID))
	m.requests[r.ID] = model.RequestDetail{Request: r, History: []model.StatusChange{}}
	return r, nil
}
func (m *memStore) ListRequests(context.Context, int64) ([]model.Request, error) { return nil, nil }
func (m *memStore) GetRequest(_ context.Context, id int64) (model.RequestDetail, error) {
	r, ok := m.requests[id]
	if !ok {
		return r, model.ErrNotFound
	}
	return r, nil
}
func (m *memStore) ListAdminRequests(context.Context, string) ([]model.AdminRequest, error) {
	return []model.AdminRequest{}, nil
}
func (m *memStore) UpdateRequestStatus(_ context.Context, id, _ int64, to, _ string, now time.Time) (model.Request, error) {
	d, ok := m.requests[id]
	if !ok {
		return model.Request{}, model.ErrNotFound
	}
	if err := requests.CheckTransition(d.Status, to); err != nil {
		return model.Request{}, err
	}
	d.Status, d.UpdatedAt = to, now
	m.requests[id] = d
	return d.Request, nil
}

type fakeAssistant struct{ err error }

func (f fakeAssistant) Run(_ context.Context, in ai.Input, emit ai.Emitter) (ai.Output, error) {
	sources := []model.Source{{ID: "h1", Title: "ทะเบียนสมรส", Agency: "กรมการปกครอง"}}
	_ = emit("sources", map[string]any{"sources": sources})
	if f.err != nil {
		return ai.Output{}, f.err
	}
	_ = emit("token", map[string]string{"text": "ตอบ: " + in.Message})
	return ai.Output{Answer: "ตอบ: " + in.Message, Sources: sources}, nil
}

type fakeHealth struct{ err error }

func (f fakeHealth) Check(context.Context) error { return f.err }

const testKey = "cctv-test-key"

type fixture struct {
	store   *memStore
	handler http.Handler
	tokens  *auth.Issuer
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	st := newMemStore()
	tokens := auth.NewIssuer("handler-test-secret-123")
	h := New(Deps{
		Store: st, Assistant: fakeAssistant{}, AIHealth: fakeHealth{}, Tokens: tokens, CCTVAPIKey: testKey,
		WebOrigins: []string{"http://localhost:3000"}, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	return &fixture{store: st, handler: h, tokens: tokens}
}

func (f *fixture) login(t *testing.T, phone string, role string) string {
	t.Helper()
	u, _ := f.store.LoginUser(context.Background(), phone, "")
	if role == model.RoleStaff {
		u.Role = model.RoleStaff
		f.store.users[u.ID] = u
	}
	token, err := f.tokens.Issue(u.ID, u.Role)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

func (f *fixture) do(method, path, body, token string, headers ...string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("body is not JSON: %q", rec.Body.String())
	}
	return m
}

func expectError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d; body %s", rec.Code, status, rec.Body.String())
	}
	body := decodeBody(t, rec)
	if body["code"] != code || body["message"] == "" {
		t.Errorf("error body = %v, want code %s with a message", body, code)
	}
}

func TestHealthReportsEachCheck(t *testing.T) {
	f := newFixture(t)
	rec := f.do("GET", "/api/v1/health", "", "")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("health = %d %s", rec.Code, rec.Body.String())
	}
	f.store.pingErr = errors.New("down")
	rec = f.do("GET", "/api/v1/health", "", "")
	body := decodeBody(t, rec)
	checks := body["checks"].(map[string]any)
	if rec.Code != 503 || body["status"] != "degraded" || !strings.HasPrefix(checks["db"].(string), "error:") || checks["ai"] != "ok" {
		t.Errorf("degraded health = %d %v", rec.Code, body)
	}
}

func TestLoginValidatesPhoneAndReturnsToken(t *testing.T) {
	f := newFixture(t)
	rec := f.do("POST", "/api/v1/auth/login", `{"phone":"0212345678"}`, "")
	expectError(t, rec, 400, "validation_failed")
	if decodeBody(t, rec)["field"] != "phone" {
		t.Error("400 does not name the phone field")
	}
	rec = f.do("POST", "/api/v1/auth/login", `{"phone":"081-234-5678","name":"สมชาย"}`, "")
	body := decodeBody(t, rec)
	user := body["user"].(map[string]any)
	if rec.Code != 200 || body["token"] == "" || user["phone"] != "0812345678" || user["role"] != "citizen" {
		t.Fatalf("login = %d %v", rec.Code, body)
	}
	me := f.do("GET", "/api/v1/me", "", body["token"].(string))
	if me.Code != 200 || decodeBody(t, me)["name"] != "สมชาย" {
		t.Errorf("/me = %d %s", me.Code, me.Body.String())
	}
	expectError(t, f.do("GET", "/api/v1/me", "", "bad-token"), 401, "unauthorized")
}

func TestAdminEndpointsRejectCitizens(t *testing.T) {
	f := newFixture(t)
	citizen := f.login(t, "0811111111", model.RoleCitizen)
	expectError(t, f.do("GET", "/api/v1/admin/requests", "", citizen), 403, "forbidden")
	expectError(t, f.do("PATCH", "/api/v1/admin/requests/1/status", `{"status":"in_review"}`, citizen), 403, "forbidden")
	expectError(t, f.do("GET", "/api/v1/admin/requests", "", ""), 401, "unauthorized")
	staff := f.login(t, "0900000001", model.RoleStaff)
	if rec := f.do("GET", "/api/v1/admin/requests?status=submitted", "", staff); rec.Code != 200 {
		t.Errorf("staff list = %d", rec.Code)
	}
}

const validObservation = `{"camera_id":"BKK-01","location_name":"แยกศาลาแดง","lat":13.72,"lng":100.53,"observed_at":"2026-11-30T10:15:00+07:00","vehicle_count":42,"person_count":15,"congestion_level":"high","events":[{"type":"accident","description":"ชนท้าย"}]}`

func TestCCTVRequiresKeyAndRejectsUnknownFields(t *testing.T) {
	f := newFixture(t)
	expectError(t, f.do("POST", "/api/v1/cctv/observations", validObservation, ""), 401, "unauthorized")
	expectError(t, f.do("POST", "/api/v1/cctv/observations", validObservation, "", "X-API-Key", "wrong"), 401, "unauthorized")
	withFace := strings.Replace(validObservation, `"person_count":15`, `"person_count":15,"face_image":"base64"`, 1)
	rec := f.do("POST", "/api/v1/cctv/observations", withFace, "", "X-API-Key", testKey)
	expectError(t, rec, 400, "unknown_field")
	if decodeBody(t, rec)["field"] != "face_image" {
		t.Error("unknown_field does not name the field")
	}
	nested := strings.Replace(validObservation, `"description":"ชนท้าย"`, `"description":"ชนท้าย","plate":"กข1234"`, 1)
	expectError(t, f.do("POST", "/api/v1/cctv/observations", nested, "", "X-API-Key", testKey), 400, "unknown_field")
	badLevel := strings.Replace(validObservation, `"high"`, `"jam"`, 1)
	expectError(t, f.do("POST", "/api/v1/cctv/observations", badLevel, "", "X-API-Key", testKey), 400, "validation_failed")

	rec = f.do("POST", "/api/v1/cctv/observations", validObservation, "", "X-API-Key", testKey)
	if rec.Code != 201 {
		t.Fatalf("valid observation = %d %s", rec.Code, rec.Body.String())
	}
	latest := f.do("GET", "/api/v1/cctv/observations/latest", "", "")
	if latest.Code != 200 || !strings.Contains(latest.Body.String(), "BKK-01") {
		t.Errorf("latest = %d %s", latest.Code, latest.Body.String())
	}
}

func TestRequestsOfAnotherUserAreNotFound(t *testing.T) {
	f := newFixture(t)
	owner := f.login(t, "0811111111", model.RoleCitizen)
	other := f.login(t, "0822222222", model.RoleCitizen)
	sub := f.do("POST", "/api/v1/submissions", `{"template_id":2,"data":{"written_at":"เขตบางรัก","date":"2026-11-30","addressee":"ผอ.เขต","id_card":"1103701234567","address":"กรุงเทพฯ","subject":"ต่ออายุบัตร","details":"ขอต่ออายุบัตรประจำตัวประชาชน","applicant_name":"สมชาย"}}`, owner)
	if sub.Code != 201 {
		t.Fatalf("submission = %d %s", sub.Code, sub.Body.String())
	}
	if data := decodeBody(t, sub)["data"].(map[string]any); data["phone"] != "0811111111" {
		t.Errorf("phone not prefilled from profile: %v", data)
	}
	req := f.do("POST", "/api/v1/requests", `{"submission_id":1,"service":"ต่ออายุบัตรประจำตัวประชาชน"}`, owner)
	if req.Code != 201 || !strings.HasPrefix(decodeBody(t, req)["request_no"].(string), "TH1-") {
		t.Fatalf("request = %d %s", req.Code, req.Body.String())
	}
	if rec := f.do("GET", "/api/v1/requests/1", "", owner); rec.Code != 200 {
		t.Errorf("owner view = %d", rec.Code)
	}
	expectError(t, f.do("GET", "/api/v1/requests/1", "", other), 404, "not_found")
	expectError(t, f.do("GET", "/api/v1/submissions/1", "", other), 404, "not_found")
	expectError(t, f.do("GET", "/api/v1/submissions/1/document?token="+other, "", ""), 404, "not_found")
	expectError(t, f.do("POST", "/api/v1/requests", `{"submission_id":1,"service":"x"}`, other), 404, "not_found")

	doc := f.do("GET", "/api/v1/submissions/1/document?token="+owner, "", "")
	if doc.Code != 200 || !strings.HasPrefix(doc.Header().Get("Content-Type"), "text/html") || !strings.Contains(doc.Body.String(), "คำร้องทั่วไป") {
		t.Errorf("document = %d %s", doc.Code, doc.Header().Get("Content-Type"))
	}
}

func TestSubmissionValidationNamesTheField(t *testing.T) {
	f := newFixture(t)
	token := f.login(t, "0811111111", model.RoleCitizen)
	rec := f.do("POST", "/api/v1/submissions", `{"template_id":1,"data":{"grantor_id_card":"123"}}`, token)
	expectError(t, rec, 400, "validation_failed")
	expectError(t, f.do("POST", "/api/v1/submissions", `{"template_id":99,"data":{}}`, token), 404, "not_found")
}

func TestAdminStatusChangeRejectsIllegalTransition(t *testing.T) {
	f := newFixture(t)
	staff := f.login(t, "0900000001", model.RoleStaff)
	_, _ = f.store.CreateRequest(context.Background(), 1, 1, "x", time.Now())
	expectError(t, f.do("PATCH", "/api/v1/admin/requests/1/status", `{"status":"approved"}`, staff), 409, "invalid_transition")
	expectError(t, f.do("PATCH", "/api/v1/admin/requests/1/status", `{"status":"cancelled"}`, staff), 400, "validation_failed")
	rec := f.do("PATCH", "/api/v1/admin/requests/1/status", `{"status":"in_review","note":"รับเรื่อง"}`, staff)
	if rec.Code != 200 || decodeBody(t, rec)["status"] != "in_review" {
		t.Errorf("legal transition = %d %s", rec.Code, rec.Body.String())
	}
}

func TestChatStreamsEventsAndSavesHistoryOnlyWhenLoggedIn(t *testing.T) {
	f := newFixture(t)
	rec := f.do("POST", "/api/v1/chat", `{"message":"จดทะเบียนสมรส"}`, "")
	body := rec.Body.String()
	if rec.Code != 200 || !strings.HasPrefix(rec.Header().Get("Content-Type"), "text/event-stream") {
		t.Fatalf("chat = %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	for _, want := range []string{"event: sources\ndata: {\"sources\":[", "event: token\ndata: {\"text\":", "event: done\ndata: {\"session_id\":\""} {
		if !strings.Contains(body, want) {
			t.Errorf("stream missing %q:\n%s", want, body)
		}
	}
	if len(f.store.chat) != 0 {
		t.Error("anonymous chat was persisted")
	}
	token := f.login(t, "0811111111", model.RoleCitizen)
	f.do("POST", "/api/v1/chat", `{"message":"สวัสดี","session_id":"session-0001"}`, token)
	if len(f.store.chat) != 2 || f.store.chat[0].Role != "user" || f.store.chat[1].Role != "assistant" {
		t.Errorf("saved history = %+v", f.store.chat)
	}
	hist := f.do("GET", "/api/v1/chat/history?session_id=session-0001", "", token)
	if hist.Code != 200 || !strings.Contains(hist.Body.String(), `"items":[`) {
		t.Errorf("history = %d %s", hist.Code, hist.Body.String())
	}
	expectError(t, f.do("POST", "/api/v1/chat", `{"message":"  "}`, ""), 400, "validation_failed")
}

func TestChatSendsErrorEventWhenModelFails(t *testing.T) {
	f := newFixture(t)
	f.handler = New(Deps{Store: f.store, Assistant: fakeAssistant{err: errors.New("ollama down")}, AIHealth: fakeHealth{},
		Tokens: f.tokens, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	body := f.do("POST", "/api/v1/chat", `{"message":"สวัสดี"}`, "").Body.String()
	if !strings.Contains(body, "event: error\ndata: {\"code\":\"ai_unavailable\"") || strings.Contains(body, "ollama down") {
		t.Errorf("error stream = %s", body)
	}
}

func TestCORSAllowsTheWebOriginOnly(t *testing.T) {
	f := newFixture(t)
	rec := f.do("OPTIONS", "/api/v1/chat", "", "", "Origin", "http://localhost:3000", "Access-Control-Request-Method", "POST")
	if rec.Code != 204 || rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Errorf("preflight = %d %v", rec.Code, rec.Header())
	}
	rec = f.do("GET", "/api/v1/forms", "", "", "Origin", "http://evil.example")
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("foreign origin allowed")
	}
	expectError(t, f.do("GET", "/api/v1/nope", "", ""), 404, "not_found")
}

func TestBodyLargerThan1MBIsRejected(t *testing.T) {
	f := newFixture(t)
	big := `{"phone":"` + strings.Repeat("0", maxBodyBytes+10) + `"}`
	expectError(t, f.do("POST", "/api/v1/auth/login", big, ""), 413, "body_too_large")
}
