package service

import (
	"context"
	"errors"
	"testing"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/apperr"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/model"
)

func f(v float64) *float64 { return &v }

func TestFloodLevel(t *testing.T) {
	cases := []struct {
		name   string
		st     model.WaterStation
		want   string
		margin *float64
	}{
		{"critical", model.WaterStation{LevelM: f(1.5), WarningM: f(1.2), CriticalM: f(1.4)}, model.FloodCritical, f(-0.1)},
		{"warning", model.WaterStation{LevelM: f(1.3), WarningM: f(1.2), CriticalM: f(1.4)}, model.FloodWarning, f(0.1)},
		{"normal", model.WaterStation{LevelM: f(-0.71), WarningM: f(0), CriticalM: f(0.2)}, model.FloodNormal, f(0.91)},
		{"no reading", model.WaterStation{WarningM: f(1), CriticalM: f(2)}, model.FloodUnknown, nil},
		{"out of order", model.WaterStation{LevelM: f(3), CriticalM: f(1), StatusEN: "out of order"}, model.FloodUnknown, nil},
		{"no thresholds", model.WaterStation{LevelM: f(1)}, model.FloodUnknown, nil},
	}
	for _, c := range cases {
		got, margin := FloodLevel(c.st)
		if got != c.want {
			t.Errorf("%s: level %q, want %q", c.name, got, c.want)
		}
		if (margin == nil) != (c.margin == nil) || (margin != nil && *margin != *c.margin) {
			t.Errorf("%s: margin %v, want %v", c.name, margin, c.margin)
		}
	}
}

// waterSetup has a critical station next to camera 603, a normal one far
// from every camera, and an alert station next to camera 1282.
func waterSetup(t *testing.T) (*Service, *fakeCams) {
	t.Helper()
	svc, cams, clk, st := setup(t)
	stations := fakeStations{sts: []model.WaterStation{
		{Code: "WL.CRIT", Lat: 13.7265, Lng: 100.5281, LevelM: f(1.5), WarningM: f(1.2), CriticalM: f(1.4)},
		{Code: "WL.FAR", Lat: 14.2, Lng: 100.9, LevelM: f(0.1), WarningM: f(1), CriticalM: f(2)},
		{Code: "WL.ALERT", Lat: 13.7414, Lng: 100.6160, LevelM: f(0.5), WarningM: f(1), CriticalM: f(2), StatusEN: "Alert"},
	}}
	s, err := New(map[string]CameraSource{"bmatraffic": cams}, stations, st, Options{
		FrameCache: svc.opt.FrameCache, CatalogCache: svc.opt.CatalogCache, StationCache: svc.opt.StationCache,
		FrameRetention: svc.opt.FrameRetention, PrivacyBlock: 0, MaxConcurrent: 2, FrameURLPrefix: "/v1/frames", Now: clk.now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return s, cams
}

func TestWaterContextPairsNearbyCameras(t *testing.T) {
	svc, _ := waterSetup(t)
	wc, err := svc.WaterContext(context.Background(), "wl.crit", "test", 1, 3)
	if err != nil {
		t.Fatal(err)
	}
	if wc.FloodLevel != model.FloodCritical || len(wc.Cameras) != 1 || wc.Cameras[0].Camera.ID != "603" || wc.Cameras[0].Frame == nil {
		t.Fatalf("water context = %+v", wc)
	}
	far, err := svc.WaterContext(context.Background(), "WL.FAR", "test", 1, 3)
	if err != nil || len(far.Cameras) != 0 {
		t.Fatalf("far station: %+v err=%v", far, err)
	}
	if _, err := svc.WaterContext(context.Background(), "WL.NONE", "test", 1, 3); !errors.Is(err, apperr.ErrNotFound) {
		t.Fatalf("unknown station: err = %v", err)
	}
}

func TestWaterContextReportsCameraFailure(t *testing.T) {
	svc, cams := waterSetup(t)
	cams.frameErr = apperr.Upstreamf("bmatraffic", "down")
	wc, err := svc.WaterContext(context.Background(), "WL.CRIT", "test", 1, 3)
	if err != nil || len(wc.Cameras) != 1 || wc.Cameras[0].Frame != nil || wc.Cameras[0].FrameError == "" {
		t.Fatalf("want the camera error inside the answer, got %+v err=%v", wc, err)
	}
}

func TestFloodWatchWorstFirst(t *testing.T) {
	svc, _ := waterSetup(t)
	list, err := svc.FloodWatch(context.Background(), "test", 1, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Station.Code != "WL.CRIT" || list[1].Station.Code != "WL.ALERT" {
		codes := []string{}
		for _, w := range list {
			codes = append(codes, w.Station.Code)
		}
		t.Fatalf("flood watch = %v, want WL.CRIT then WL.ALERT", codes)
	}
	if len(list[1].Cameras) != 1 || list[1].Cameras[0].Camera.ID != "1282" {
		t.Fatalf("alert station cameras = %+v", list[1].Cameras)
	}
}

func TestFrameWithPrivacyOffKeepsOriginal(t *testing.T) {
	svc, cams := waterSetup(t)
	fr, err := svc.Frame(context.Background(), "603", "test")
	if err != nil {
		t.Fatal(err)
	}
	stored, ok, _ := svc.store.LatestFrame("bmatraffic", "603")
	if !ok || stored.Bytes != len(cams.frame) || fr.Privacy != "none: original camera frame" {
		t.Fatalf("stored %d bytes, camera sent %d; privacy %q", stored.Bytes, len(cams.frame), fr.Privacy)
	}
}
