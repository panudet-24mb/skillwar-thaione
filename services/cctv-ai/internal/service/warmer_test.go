package service

import (
	"context"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/apperr"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/model"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/store"
)

// countingCams counts fetches per camera and can fail one camera.
type countingCams struct {
	cams    []model.Camera
	frame   []byte
	failID  string
	fetches atomic.Int64
}

func (c *countingCams) FetchCameras(context.Context) ([]model.Camera, error) { return c.cams, nil }
func (c *countingCams) FetchFrame(_ context.Context, id string) ([]byte, error) {
	c.fetches.Add(1)
	if id == c.failID {
		return nil, apperr.Upstreamf("bmatraffic", "camera %s down", id)
	}
	return c.frame, nil
}

func warmSvc(t *testing.T, cams *countingCams, sts []model.WaterStation) (*Service, *store.Store) {
	t.Helper()
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	svc, err := New(map[string]CameraSource{"bmatraffic": cams, "itic": cams}, fakeStations{sts: sts}, st, Options{
		FrameCache: 90 * time.Second, CatalogCache: time.Hour, StationCache: time.Hour,
		FrameRetention: 30 * time.Minute, FrameKeep: 3, MaxConcurrent: 4, FrameURLPrefix: "/v1/frames",
	})
	if err != nil {
		t.Fatal(err)
	}
	return svc, st
}

func TestWarmerFillsCacheAndKeepsGoingPastFailures(t *testing.T) {
	cams := &countingCams{frame: testJPEG(t), failID: "2", cams: []model.Camera{
		{Key: "bmatraffic:1", ID: "1", Source: "bmatraffic", Lat: 13.7, Lng: 100.5},
		{Key: "bmatraffic:2", ID: "2", Source: "bmatraffic", Lat: 13.71, Lng: 100.5},
		{Key: "bmatraffic:3", ID: "3", Source: "bmatraffic", Lat: 13.72, Lng: 100.5},
	}}
	svc, st := warmSvc(t, cams, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	w := NewWarmer(svc, []string{"bmatraffic:1", "bmatraffic:2", "bmatraffic:3"}, time.Hour, "list")
	go w.Run(ctx)
	deadline := time.Now().Add(5 * time.Second)
	for w.Status().LastRoundAt == nil && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	s := w.Status()
	if s.LastRoundAt == nil || s.LastOK != 2 || s.LastFailed != 1 {
		t.Fatalf("status = %+v", s)
	}
	// The AI's call now hits the cache instead of the camera.
	before := cams.fetches.Load()
	f, err := svc.Frame(ctx, "bmatraffic:1", "ai")
	if err != nil || !f.Cached || cams.fetches.Load() != before {
		t.Fatalf("frame after warm: %+v err=%v fetches %d to %d", f, err, before, cams.fetches.Load())
	}
	if !svc.WarmStatus().Enabled || len(svc.WarmStatus().Keys) != 3 {
		t.Fatalf("service warm status = %+v", svc.WarmStatus())
	}
	// Only the failure reached the audit log.
	data, _ := os.ReadFile(st.Root() + "/audit.jsonl")
	lines := strings.Count(string(data), "\n")
	if !strings.Contains(string(data), `"caller":"warmer","camera":"bmatraffic:2","action":"frame","outcome":"error"`) ||
		strings.Contains(string(data), `"caller":"warmer","camera":"bmatraffic:1"`) || lines != 2 {
		t.Fatalf("audit log:\n%s", data)
	}
}

func TestWarmerSkipsOverlappingRounds(t *testing.T) {
	svc, _ := warmSvc(t, &countingCams{frame: testJPEG(t)}, nil)
	w := NewWarmer(svc, nil, time.Hour, "list")
	w.running = true // a round is still going
	w.round(context.Background())
	if w.Status().Skipped != 1 {
		t.Fatalf("skipped = %d, want 1", w.Status().Skipped)
	}
}

// Every warm round must refetch, even though callers still get the longer cache.
func TestWarmerRefreshesEveryRoundDespiteLongerCache(t *testing.T) {
	cams := &countingCams{frame: testJPEG(t), cams: []model.Camera{{Key: "bmatraffic:1", ID: "1", Source: "bmatraffic"}}}
	st, _ := store.New(t.TempDir())
	clk := &clock{t: time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)}
	svc, _ := New(map[string]CameraSource{"bmatraffic": cams}, nil, st, Options{
		FrameCache: 90 * time.Second, CatalogCache: time.Hour, FrameRetention: time.Hour, FrameKeep: 3, Now: clk.now,
	})
	NewWarmer(svc, []string{"bmatraffic:1"}, 50*time.Second, "list")
	ctx := context.Background()
	if _, err := svc.Frame(ctx, "1", WarmerCaller); err != nil {
		t.Fatal(err)
	}
	clk.t = clk.t.Add(50 * time.Second) // next round
	if f, _ := svc.Frame(ctx, "1", WarmerCaller); f.Cached || cams.fetches.Load() != 2 {
		t.Fatalf("second round used the cache: %+v fetches=%d", f, cams.fetches.Load())
	}
	clk.t = clk.t.Add(45 * time.Second) // a caller between rounds
	if f, _ := svc.Frame(ctx, "1", "ai"); !f.Cached || cams.fetches.Load() != 2 {
		t.Fatalf("caller must get the cached frame: %+v fetches=%d", f, cams.fetches.Load())
	}
}

func TestAutoWarmList(t *testing.T) {
	cams := &countingCams{cams: []model.Camera{
		{Key: "bmatraffic:near", ID: "1", Source: "bmatraffic", NameTH: "ท่าเรือ", Lat: 13.7400, Lng: 100.5600},
		{Key: "bmatraffic:far", ID: "2", Source: "bmatraffic", NameTH: "ถนน", Lat: 13.9000, Lng: 100.6000},
		{Key: "bmatraffic:junction", ID: "3", Source: "bmatraffic", NameTH: "แยกอโศก", Lat: 13.7370, Lng: 100.5600},
		{Key: "itic:bkk", ID: "A", Source: "itic", Lat: 13.72, Lng: 100.54},
		{Key: "itic:chachoengsao", ID: "B", Source: "itic", Lat: 13.69, Lng: 101.06},
	}}
	sts := []model.WaterStation{
		{Code: "WL.NEAR", Lat: 13.7401, Lng: 100.5601},
		{Code: "WL.DOWN", Lat: 13.9001, Lng: 100.6001, StatusEN: "out of order"},
	}
	svc, _ := warmSvc(t, cams, sts)
	keys, err := svc.AutoWarmList(context.Background(), 4)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"bmatraffic:near", "itic:bkk", "bmatraffic:junction", "bmatraffic:far"}
	if strings.Join(keys, ",") != strings.Join(want, ",") {
		t.Fatalf("auto list = %v, want %v (station pair, Bangkok iTIC, intersection, rest of Bangkok)", keys, want)
	}
	if short, _ := svc.AutoWarmList(context.Background(), 1); len(short) != 1 || short[0] != "bmatraffic:near" {
		t.Fatalf("n=1 list = %v", short)
	}
}

func TestResolveWarmList(t *testing.T) {
	cams := &countingCams{cams: []model.Camera{{Key: "bmatraffic:603", ID: "603", Source: "bmatraffic"}}}
	svc, _ := warmSvc(t, cams, nil)
	keys, unknown, err := svc.ResolveWarmList(context.Background(), []string{"603", " bmatraffic:603 ", "nope", ""})
	if err != nil || len(keys) != 1 || keys[0] != "bmatraffic:603" || len(unknown) != 1 {
		t.Fatalf("keys=%v unknown=%v err=%v", keys, unknown, err)
	}
	if _, _, err := svc.ResolveWarmList(context.Background(), []string{"nope"}); err == nil {
		t.Fatal("a list with no known camera must be an error")
	}
}

func TestFrameKeepLimitsFilesPerCamera(t *testing.T) {
	cams := &countingCams{frame: testJPEG(t), cams: []model.Camera{{Key: "bmatraffic:1", ID: "1", Source: "bmatraffic"}}}
	st, _ := store.New(t.TempDir())
	clk := &clock{t: time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)}
	svc, _ := New(map[string]CameraSource{"bmatraffic": cams}, nil, st, Options{
		FrameCache: time.Second, CatalogCache: time.Hour, FrameRetention: time.Hour, FrameKeep: 3, Now: clk.now,
	})
	for i := 0; i < 6; i++ {
		clk.t = clk.t.Add(2 * time.Second)
		if _, err := svc.Frame(context.Background(), "1", "test"); err != nil {
			t.Fatal(err)
		}
	}
	entries, _ := os.ReadDir(st.FramesRoot() + "/bmatraffic/1")
	if len(entries) != 3 {
		t.Fatalf("%d frames on disk, want 3", len(entries))
	}
}
