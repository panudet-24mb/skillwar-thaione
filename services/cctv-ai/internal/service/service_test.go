package service

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/apperr"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/model"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/store"
)

func testJPEG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 16, 12))
	for y := 0; y < 12; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 16), uint8(y * 20), 90, 255})
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type fakeCams struct {
	mu       sync.Mutex
	cams     []model.Camera
	camErr   error
	frame    []byte
	frameErr error
	frames   int
}

func (f *fakeCams) FetchCameras(context.Context) ([]model.Camera, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.cams, f.camErr
}

func (f *fakeCams) FetchFrame(context.Context, string) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.frames++
	return f.frame, f.frameErr
}

type fakeStations struct{ sts []model.WaterStation }

func (f fakeStations) FetchStations(context.Context) ([]model.WaterStation, error) { return f.sts, nil }

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func setup(t *testing.T) (*Service, *fakeCams, *clock, *store.Store) {
	t.Helper()
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cams := &fakeCams{
		cams: []model.Camera{
			{Key: "bmatraffic:603", ID: "603", Source: "bmatraffic", Kind: "traffic", NameTH: "แยกสีลม-นราธิวาส", NameEN: "Silom-Naradhiwas", Lat: 13.7262, Lng: 100.52797},
			{Key: "bmatraffic:1282", ID: "1282", Source: "bmatraffic", Kind: "traffic", NameTH: "ถนนพระราม 9 ตัด ถนนตัดใหม่", Lat: 13.74133, Lng: 100.61593},
		},
		frame: testJPEG(t),
	}
	level := 1.5
	stations := fakeStations{sts: []model.WaterStation{
		{Code: "WL.NEAR", Lat: 13.727, Lng: 100.529, LevelM: &level},
		{Code: "WL.FAR", Lat: 14.2, Lng: 100.9},
	}}
	clk := &clock{t: time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)}
	svc, err := New(map[string]CameraSource{"bmatraffic": cams}, stations, st, Options{
		FrameCache: time.Minute, CatalogCache: time.Hour, StationCache: 5 * time.Minute,
		FrameRetention: 24 * time.Hour, PrivacyBlock: 4, MaxConcurrent: 2, FrameURLPrefix: "/v1/frames", Now: clk.now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return svc, cams, clk, st
}

func TestNewRejectsBlockOne(t *testing.T) {
	st, _ := store.New(t.TempDir())
	if _, err := New(nil, nil, st, Options{PrivacyBlock: 1}); err == nil {
		t.Fatal("privacy block 1 must be refused")
	}
	if _, err := New(nil, nil, st, Options{PrivacyBlock: 0}); err != nil {
		t.Fatalf("privacy block 0 (off) must be accepted: %v", err)
	}
}

func TestFrameFetchesThenCaches(t *testing.T) {
	svc, cams, clk, _ := setup(t)
	ctx := context.Background()
	f1, err := svc.Frame(ctx, "603", "test")
	if err != nil {
		t.Fatal(err)
	}
	if f1.Cached || f1.Width != 16 || !strings.HasPrefix(f1.URL, "/v1/frames/bmatraffic/603/") {
		t.Fatalf("first frame = %+v", f1)
	}
	if _, err := os.Stat(f1.Path); err != nil {
		t.Fatalf("frame not on disk: %v", err)
	}
	clk.t = clk.t.Add(30 * time.Second)
	f2, err := svc.Frame(ctx, "bmatraffic:603", "test")
	if err != nil || !f2.Cached || f2.Path != f1.Path || f2.Width != 16 {
		t.Fatalf("second frame = %+v err=%v", f2, err)
	}
	if cams.frames != 1 {
		t.Fatalf("camera asked %d times, want 1", cams.frames)
	}
	clk.t = clk.t.Add(2 * time.Minute)
	if f3, _ := svc.Frame(ctx, "603", "test"); f3.Cached || cams.frames != 2 {
		t.Fatalf("expired cache not refreshed: %+v asks=%d", f3, cams.frames)
	}
}

func TestFrameFallsBackToStaleOnUpstreamFailure(t *testing.T) {
	svc, cams, clk, _ := setup(t)
	ctx := context.Background()
	if _, err := svc.Frame(ctx, "603", "test"); err != nil {
		t.Fatal(err)
	}
	cams.frameErr = apperr.Upstreamf("bmatraffic", "connection reset")
	clk.t = clk.t.Add(10 * time.Minute)
	f, err := svc.Frame(ctx, "603", "test")
	if err != nil || !f.Stale {
		t.Fatalf("want stale frame, got %+v err=%v", f, err)
	}
	if _, err := svc.Frame(ctx, "1282", "test"); !errors.Is(err, apperr.ErrUpstream) {
		t.Fatalf("no earlier frame: err = %v, want ErrUpstream", err)
	}
}

func TestFrameRejectsNonImage(t *testing.T) {
	svc, cams, _, _ := setup(t)
	cams.frame = []byte("<html>camera offline</html>")
	if _, err := svc.Frame(context.Background(), "603", "test"); !errors.Is(err, apperr.ErrUpstream) {
		t.Fatalf("err = %v, want ErrUpstream", err)
	}
}

func TestUnknownCamera(t *testing.T) {
	svc, _, _, _ := setup(t)
	if _, err := svc.Frame(context.Background(), "999999", "test"); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

func TestSearchByTextAndDistance(t *testing.T) {
	svc, _, _, _ := setup(t)
	ctx := context.Background()
	res, err := svc.Search(ctx, SearchQuery{Text: "สีลม"})
	if err != nil || len(res) != 1 || res[0].Camera.ID != "603" {
		t.Fatalf("text search: %+v err=%v", res, err)
	}
	lat, lng := 13.74, 100.615
	res, err = svc.Search(ctx, SearchQuery{Lat: &lat, Lng: &lng, Limit: 1})
	if err != nil || len(res) != 1 || res[0].Camera.ID != "1282" {
		t.Fatalf("distance search: %+v err=%v", res, err)
	}
	if _, err := svc.Search(ctx, SearchQuery{Lat: &lat}); !errors.Is(err, apperr.ErrBadRequest) {
		t.Fatalf("lat without lng: err = %v", err)
	}
}

func TestCatalogFallsBackToDiskSnapshot(t *testing.T) {
	svc, cams, clk, st := setup(t)
	ctx := context.Background()
	if _, err := svc.Cameras(ctx, false); err != nil {
		t.Fatal(err)
	}
	// A new process with the site down still serves the last snapshot.
	cams.camErr = apperr.Upstreamf("bmatraffic", "down")
	clk.t = clk.t.Add(48 * time.Hour)
	fresh, _ := New(map[string]CameraSource{"bmatraffic": cams}, nil, st, Options{PrivacyBlock: 4, CatalogCache: time.Hour, Now: clk.now})
	got, err := fresh.Cameras(ctx, false)
	if err != nil || len(got) != 2 {
		t.Fatalf("snapshot fallback: %d cameras err=%v", len(got), err)
	}
}

func TestContextIncludesNearbyWater(t *testing.T) {
	svc, cams, _, _ := setup(t)
	out, err := svc.Context(context.Background(), "603", "test", 3)
	if err != nil {
		t.Fatal(err)
	}
	if out.Frame == nil || len(out.WaterStations) != 1 || out.WaterStations[0].Station.Code != "WL.NEAR" || out.Notice == "" {
		t.Fatalf("context = %+v", out)
	}
	// A failed frame is reported, not fatal.
	cams.frameErr = apperr.Upstreamf("bmatraffic", "down")
	out, err = svc.Context(context.Background(), "1282", "test", 3)
	if err != nil || out.Frame != nil || out.FrameError == "" {
		t.Fatalf("context with failed frame = %+v err=%v", out, err)
	}
}
