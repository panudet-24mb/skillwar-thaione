package api

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/apperr"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/model"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/service"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/store"
)

type fakeCams struct{ fail bool }

func (f fakeCams) FetchCameras(context.Context) ([]model.Camera, error) {
	return []model.Camera{{Key: "bmatraffic:603", ID: "603", Source: "bmatraffic", Kind: "traffic", NameTH: "แยกสีลม", Lat: 13.7262, Lng: 100.528}}, nil
}

func (f fakeCams) FetchFrame(context.Context, string) ([]byte, error) {
	if f.fail {
		return nil, apperr.Upstreamf("bmatraffic", "down")
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil)
	return buf.Bytes(), nil
}

func newServer(t *testing.T, apiKey string, fail bool) http.Handler {
	t.Helper()
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	svc, err := service.New(map[string]service.CameraSource{"bmatraffic": fakeCams{fail: fail}}, nil, st,
		service.Options{FrameCache: time.Minute, CatalogCache: time.Hour, FrameRetention: time.Hour, PrivacyBlock: 4, FrameURLPrefix: FramesPrefix})
	if err != nil {
		t.Fatal(err)
	}
	return New(svc, st.FramesRoot(), apiKey, nil)
}

func do(h http.Handler, path, auth string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if auth != "" {
		req.Header.Set("Authorization", "Bearer "+auth)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestFrameMetadataThenFileByURL(t *testing.T) {
	h := newServer(t, "", false)
	rec := do(h, "/v1/cameras/bmatraffic:603/frame", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var f model.Frame
	if err := json.Unmarshal(rec.Body.Bytes(), &f); err != nil {
		t.Fatal(err)
	}
	img := do(h, f.URL, "")
	if img.Code != http.StatusOK || img.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("frame file: %d %s", img.Code, img.Header().Get("Content-Type"))
	}
	if raw := do(h, "/v1/cameras/603/frame?format=jpeg", ""); raw.Header().Get("X-Frame-Privacy") == "" {
		t.Fatal("jpeg response must say which privacy filter was applied")
	}
}

func TestWaterEndpointsValidate(t *testing.T) {
	h := newServer(t, "", false)
	cases := map[string]int{
		"/v1/flood-watch?radius_km=0":  http.StatusBadRequest,
		"/v1/flood-watch?radius_km=50": http.StatusBadRequest,
		"/v1/flood-watch?cameras=11":   http.StatusBadRequest,
		"/v1/water-stations/WL.NONE":   http.StatusNotFound,
		"/v1/flood-watch":              http.StatusOK, // no stations at all is an empty answer
	}
	for path, want := range cases {
		if got := do(h, path, "").Code; got != want {
			t.Errorf("%s: status %d, want %d", path, got, want)
		}
	}
}

func TestStatusCodes(t *testing.T) {
	h := newServer(t, "", false)
	cases := map[string]int{
		"/healthz":                    http.StatusOK,
		"/v1/tools":                   http.StatusOK,
		"/v1/cameras?q=สีลม":          http.StatusOK,
		"/v1/cameras/nope":            http.StatusNotFound,
		"/v1/cameras?lat=abc&lng=100": http.StatusBadRequest,
		"/v1/cameras?lat=13.7":        http.StatusBadRequest,
		"/v1/cameras?limit=0":         http.StatusBadRequest,
		"/v1/frames/bmatraffic/603/..%2F..%2Fsecret.jpg":     http.StatusBadRequest,
		"/v1/frames/bmatraffic/603/x.png":                    http.StatusBadRequest,
		"/v1/frames/bmatraffic/603/20200101T000000.000Z.jpg": http.StatusNotFound,
	}
	for path, want := range cases {
		if got := do(h, path, "").Code; got != want {
			t.Errorf("%s: status %d, want %d", path, got, want)
		}
	}
}

func TestUpstreamFailureIsBadGateway(t *testing.T) {
	h := newServer(t, "", true)
	if got := do(h, "/v1/cameras/603/frame", "").Code; got != http.StatusBadGateway {
		t.Fatalf("status %d, want 502", got)
	}
	// Context still answers, with the frame error inside.
	rec := do(h, "/v1/cameras/603/context", "")
	var out model.Context
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if rec.Code != http.StatusOK || out.FrameError == "" {
		t.Fatalf("context: %d %+v", rec.Code, out)
	}
}

func TestAPIKey(t *testing.T) {
	h := newServer(t, "secret", false)
	if got := do(h, "/v1/cameras", "").Code; got != http.StatusUnauthorized {
		t.Fatalf("no key: %d", got)
	}
	if got := do(h, "/v1/cameras", "wrong").Code; got != http.StatusUnauthorized {
		t.Fatalf("wrong key: %d", got)
	}
	if got := do(h, "/v1/cameras", "secret").Code; got != http.StatusOK {
		t.Fatalf("right key: %d", got)
	}
	if got := do(h, "/healthz", "").Code; got != http.StatusOK {
		t.Fatalf("healthz must stay open: %d", got)
	}
}

func post(h http.Handler, path, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestToolsEndpoints(t *testing.T) {
	h := newServer(t, "", false)
	var defs struct {
		Format       string           `json:"format"`
		SystemPrompt string           `json:"system_prompt"`
		Tools        []map[string]any `json:"tools"`
	}
	if err := json.Unmarshal(do(h, "/v1/tools", "").Body.Bytes(), &defs); err != nil {
		t.Fatal(err)
	}
	if defs.Format != "openai" || defs.SystemPrompt == "" || len(defs.Tools) != 5 {
		t.Fatalf("tools = %+v", defs)
	}
	rec := post(h, "/v1/tools/call", `{"name":"get_camera_context","arguments":"{\"key\":\"603\"}"}`)
	var res struct {
		Content string `json:"content"`
		Images  []struct {
			DataURL string `json:"data_url"`
		} `json:"images"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if len(res.Images) != 1 || !strings.HasPrefix(res.Images[0].DataURL, "data:image/jpeg;base64,") {
		t.Fatalf("images = %+v", res.Images)
	}
	for body, want := range map[string]int{
		`not json`:                      http.StatusBadRequest,
		`{"arguments":{}}`:              http.StatusBadRequest,
		`{"name":"nope"}`:               http.StatusNotFound,
		`{"name":"get_camera_context"}`: http.StatusBadRequest,
	} {
		if got := post(h, "/v1/tools/call", body).Code; got != want {
			t.Errorf("%s: status %d, want %d", body, got, want)
		}
	}
}

func TestDashboardAndSources(t *testing.T) {
	h := newServer(t, "secret", false)
	page := do(h, "/", "")
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "ตารางกล้อง") || !strings.Contains(page.Body.String(), "ตารางระดับน้ำ") {
		t.Fatalf("dashboard page: %d", page.Code)
	}
	if do(h, "/v1/sources", "").Code != http.StatusUnauthorized {
		t.Fatal("sources must need the key when one is set")
	}
	// Fetch one frame so the audit log has an entry for bmatraffic.
	if got := do(h, "/v1/cameras/603/frame", "secret").Code; got != http.StatusOK {
		t.Fatalf("frame: %d", got)
	}
	var out struct {
		Sources []struct {
			ID      string `json:"id"`
			Items   int    `json:"items"`
			Fetched int    `json:"frames_fetched"`
		} `json:"sources"`
		Unusable []struct {
			ID    string `json:"id"`
			Notes string `json:"notes"`
		} `json:"unusable"`
	}
	rec := do(h, "/v1/sources", "secret")
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || rec.Code != http.StatusOK {
		t.Fatalf("sources: %d %s", rec.Code, rec.Body)
	}
	byID := map[string]int{}
	for _, s := range out.Sources {
		byID[s.ID] = s.Items
		if s.ID == "bmatraffic" && s.Fetched != 1 {
			t.Errorf("bmatraffic frames_fetched = %d, want 1", s.Fetched)
		}
	}
	if byID["bmatraffic"] != 1 || len(out.Sources) != 3 || len(out.Unusable) == 0 {
		t.Fatalf("sources = %+v", out)
	}
	if do(h, "/v1/dashboard/stations", "secret").Code != http.StatusOK {
		t.Fatal("station table must answer even with no station source")
	}
}

func TestMapPageAndStatic(t *testing.T) {
	h := newServer(t, "secret", false)
	for path, want := range map[string]int{
		"/map":                                http.StatusOK,
		"/map/static/provinces.json":          http.StatusOK,
		"/map/static/vendor/three.module.js":  http.StatusOK,
		"/map/static/vendor/OrbitControls.js": http.StatusOK,
		"/map/static/":                        http.StatusNotFound,
		"/map/static/map.html":                http.StatusNotFound,
		"/map/static/../api.go":               http.StatusNotFound,
	} {
		rec := do(h, path, "")
		if rec.Code != want && !(want == http.StatusNotFound && rec.Code >= 300 && rec.Code < 500) {
			t.Errorf("%s: status %d, want %d", path, rec.Code, want)
		}
	}
	var geo struct {
		Provinces []struct {
			ISO string `json:"iso"`
		} `json:"provinces"`
	}
	if err := json.Unmarshal(do(h, "/map/static/provinces.json", "").Body.Bytes(), &geo); err != nil || len(geo.Provinces) != 77 {
		t.Fatalf("provinces: %d err=%v", len(geo.Provinces), err)
	}
}
