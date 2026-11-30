package api

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"thaione/backend/internal/alerts"
	"thaione/backend/internal/cctvai"
	"thaione/backend/internal/model"
)

// Alert storage for memStore (kept here so api_test.go stays on Steps 9 and 10).
type memAlerts struct {
	subs   []model.AlertSubscription
	alerts []model.Alert
}

func (m *memStore) alertState() *memAlerts { return &m.alertsData }

func (m *memStore) CreateSubscription(_ context.Context, userID int64, place, cameraKey string) (model.AlertSubscription, error) {
	st := m.alertState()
	sub := model.AlertSubscription{ID: int64(len(st.subs) + 1), UserID: userID, Place: place, CameraKey: cameraKey, CreatedAt: time.Now()}
	st.subs = append(st.subs, sub)
	return sub, nil
}

func (m *memStore) ListSubscriptions(_ context.Context, userID int64) ([]model.AlertSubscription, error) {
	out := []model.AlertSubscription{}
	for _, s := range m.alertState().subs {
		if s.UserID == userID {
			out = append(out, s)
		}
	}
	return out, nil
}

func (m *memStore) DeleteSubscription(_ context.Context, userID, id int64) error {
	st := m.alertState()
	for i, s := range st.subs {
		if s.ID == id && s.UserID == userID {
			st.subs = append(st.subs[:i], st.subs[i+1:]...)
			return nil
		}
	}
	return model.ErrNotFound
}

func (m *memStore) ListAlerts(_ context.Context, userID *int64, _ int) ([]model.Alert, error) {
	out := []model.Alert{}
	for _, a := range m.alertState().alerts {
		if a.UserID == nil || (userID != nil && *a.UserID == *userID) {
			a.Public = a.UserID == nil
			out = append(out, a)
		}
	}
	return out, nil
}

func (m *memStore) MarkAlertRead(_ context.Context, userID, id int64) error {
	for i, a := range m.alertState().alerts {
		if a.ID == id && a.UserID != nil && *a.UserID == userID {
			m.alertState().alerts[i].Read = true
			return nil
		}
	}
	return model.ErrNotFound
}

type fakeCCTV struct {
	down    bool
	cameras []cctvai.Camera
}

func (f fakeCCTV) SearchCameras(context.Context, string, int) ([]cctvai.Camera, error) {
	if f.down {
		return nil, cctvai.ErrUnavailable
	}
	return f.cameras, nil
}

func (f fakeCCTV) Frame(_ context.Context, key string) ([]byte, error) {
	if f.down {
		return nil, cctvai.ErrUnavailable
	}
	if key != "bmatraffic:1787" {
		return nil, cctvai.ErrNotFound
	}
	return []byte{0xff, 0xd8, 0xff}, nil
}

func (f fakeCCTV) Check(context.Context) error {
	if f.down {
		return errors.New("cctv-ai unavailable")
	}
	return nil
}

type fakeAlerts struct{ runs, ingests int }

func (f *fakeAlerts) RunOnce(context.Context) alerts.Result {
	f.runs++
	return alerts.Result{CheckedCameras: 1, Created: []model.Alert{}, Errors: []string{}}
}

func (f *fakeAlerts) OnObservation(context.Context, model.CCTVObservation) []model.Alert {
	f.ingests++
	return nil
}

func newCCTVFixture(t *testing.T, cctv fakeCCTV) (*fixture, *fakeAlerts) {
	t.Helper()
	f := newFixture(t)
	al := &fakeAlerts{}
	f.handler = New(Deps{Store: f.store, Assistant: fakeAssistant{}, AIHealth: fakeHealth{}, Tokens: f.tokens, CCTVAPIKey: testKey,
		CCTV: cctv, Alerts: al, Log: slog.New(slog.NewTextHandler(io.Discard, nil))})
	return f, al
}

var asok = cctvai.Camera{Key: "bmatraffic:1787", NameTH: "TF-RW-03 อโศก-เพชร"}

func TestFrameProxyReturnsJPEG(t *testing.T) {
	f, _ := newCCTVFixture(t, fakeCCTV{cameras: []cctvai.Camera{asok}})
	rec := f.do("GET", "/api/v1/cctv/frames/bmatraffic:1787", "", "")
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "image/jpeg" || !strings.Contains(rec.Header().Get("Cache-Control"), "max-age=") || rec.Body.Len() != 3 {
		t.Fatalf("frame = %d %v", rec.Code, rec.Header())
	}
	expectError(t, f.do("GET", "/api/v1/cctv/frames/nope:1", "", ""), 404, "not_found")
	expectError(t, f.do("GET", "/api/v1/cctv/frames/bad%20key", "", ""), 400, "validation_failed")
	down, _ := newCCTVFixture(t, fakeCCTV{down: true})
	expectError(t, down.do("GET", "/api/v1/cctv/frames/bmatraffic:1787", "", ""), 503, "cctv_unavailable")
}

func TestSubscribeResolvesPlaceToACamera(t *testing.T) {
	f, _ := newCCTVFixture(t, fakeCCTV{cameras: []cctvai.Camera{asok}})
	expectError(t, f.do("POST", "/api/v1/alerts/subscriptions", `{"place":"อโศก"}`, ""), 401, "unauthorized")
	token := f.login(t, "0811111111", model.RoleCitizen)
	rec := f.do("POST", "/api/v1/alerts/subscriptions", `{"place":" อโศก "}`, token)
	body := decodeBody(t, rec)
	if rec.Code != 201 || body["place"] != "อโศก" || body["camera_key"] != "bmatraffic:1787" || body["id"] == nil {
		t.Fatalf("subscribe = %d %v", rec.Code, body)
	}
	list := f.do("GET", "/api/v1/alerts/subscriptions", "", token)
	if list.Code != 200 || !strings.Contains(list.Body.String(), "bmatraffic:1787") {
		t.Errorf("list = %d %s", list.Code, list.Body.String())
	}
	if del := f.do("DELETE", "/api/v1/alerts/subscriptions/1", "", token); del.Code != 204 {
		t.Errorf("delete = %d", del.Code)
	}
	expectError(t, f.do("DELETE", "/api/v1/alerts/subscriptions/1", "", token), 404, "not_found")
	expectError(t, f.do("POST", "/api/v1/alerts/subscriptions", `{"place":"x"}`, token), 400, "validation_failed")

	none, _ := newCCTVFixture(t, fakeCCTV{})
	expectError(t, none.do("POST", "/api/v1/alerts/subscriptions", `{"place":"ดาวอังคาร"}`, none.login(t, "0811111111", model.RoleCitizen)), 404, "camera_not_found")
}

func TestAlertsListPublicWithoutTokenAndOwnWithToken(t *testing.T) {
	f, _ := newCCTVFixture(t, fakeCCTV{})
	token := f.login(t, "0811111111", model.RoleCitizen)
	uid, other := int64(1), int64(2)
	f.store.alertState().alerts = []model.Alert{
		{ID: 1, Kind: model.AlertFlood, Place: "ค.พิทยาฯ", Level: "critical", Message: "ระดับน้ำวิกฤต"},
		{ID: 2, UserID: &uid, Kind: model.AlertTraffic, Place: "อโศก", Level: "high", Message: "ตอนนี้อโศกรถติดนะ", CameraKey: "bmatraffic:1787"},
		{ID: 3, UserID: &other, Kind: model.AlertTraffic, Place: "สีลม", Level: "high", Message: "ตอนนี้สีลมรถติดนะ"},
	}
	public := f.do("GET", "/api/v1/alerts", "", "").Body.String()
	if !strings.Contains(public, "ระดับน้ำวิกฤต") || strings.Contains(public, "อโศก") {
		t.Errorf("public alerts = %s", public)
	}
	mine := f.do("GET", "/api/v1/alerts", "", token).Body.String()
	if !strings.Contains(mine, `"frame_url":"/api/v1/cctv/frames/bmatraffic:1787"`) || !strings.Contains(mine, `"public":true`) || strings.Contains(mine, "สีลม") {
		t.Errorf("my alerts = %s", mine)
	}
	if rec := f.do("POST", "/api/v1/alerts/2/read", "", token); rec.Code != 200 {
		t.Errorf("read = %d", rec.Code)
	}
	expectError(t, f.do("POST", "/api/v1/alerts/3/read", "", token), 404, "not_found")
}

func TestAdminRunAlertsIsStaffOnlyAndIngestTriggersAlerts(t *testing.T) {
	f, al := newCCTVFixture(t, fakeCCTV{})
	expectError(t, f.do("GET", "/api/v1/admin/alerts/run", "", f.login(t, "0811111111", model.RoleCitizen)), 403, "forbidden")
	rec := f.do("GET", "/api/v1/admin/alerts/run", "", f.login(t, "0900000001", model.RoleStaff))
	if rec.Code != 200 || al.runs != 1 || decodeBody(t, rec)["checked_cameras"] != float64(1) {
		t.Errorf("run = %d %s", rec.Code, rec.Body.String())
	}
	if rec := f.do("POST", "/api/v1/cctv/observations", validObservation, "", "X-API-Key", testKey); rec.Code != 201 || al.ingests != 1 {
		t.Errorf("ingest = %d, alert hook calls = %d", rec.Code, al.ingests)
	}
}

func TestHealthReportsCCTVWithoutFailing(t *testing.T) {
	f, _ := newCCTVFixture(t, fakeCCTV{down: true})
	rec := f.do("GET", "/api/v1/health", "", "")
	body := decodeBody(t, rec)
	checks := body["checks"].(map[string]any)
	if rec.Code != 200 || body["status"] != "ok" || !strings.HasPrefix(checks["cctv_ai"].(string), "error:") {
		t.Errorf("health = %d %v", rec.Code, body)
	}
	up, _ := newCCTVFixture(t, fakeCCTV{})
	if checks := decodeBody(t, up.do("GET", "/api/v1/health", "", ""))["checks"].(map[string]any); checks["cctv_ai"] != "ok" {
		t.Errorf("cctv_ai = %v", checks["cctv_ai"])
	}
}
