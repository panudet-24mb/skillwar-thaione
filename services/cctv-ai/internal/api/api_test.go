package api

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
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
