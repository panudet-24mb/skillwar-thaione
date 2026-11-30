package alerts

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"thaione/backend/internal/ai"
	"thaione/backend/internal/cctvai"
	"thaione/backend/internal/model"
)

// memStore keeps alerts in memory and answers the dedupe query the way the SQL does.
type memStore struct {
	subs   []model.AlertSubscription
	alerts []model.Alert
}

func (m *memStore) AllSubscriptions(context.Context) ([]model.AlertSubscription, error) {
	return m.subs, nil
}

func (m *memStore) RecentAlertExists(_ context.Context, userID *int64, place, level string, since time.Time) (bool, error) {
	for _, a := range m.alerts {
		sameUser := (a.UserID == nil && userID == nil) || (a.UserID != nil && userID != nil && *a.UserID == *userID)
		if sameUser && a.Place == place && a.Level == level && !a.CreatedAt.Before(since) {
			return true, nil
		}
	}
	return false, nil
}

func (m *memStore) InsertAlert(_ context.Context, a model.Alert) (model.Alert, error) {
	a.ID = int64(len(m.alerts) + 1)
	a.CreatedAt = now
	a.Public = a.UserID == nil
	m.alerts = append(m.alerts, a)
	return a, nil
}

type fakeLooker struct {
	level string
	err   error
	calls int
}

func (f *fakeLooker) Look(_ context.Context, key string) (ai.CameraLook, error) {
	f.calls++
	if f.err != nil {
		return ai.CameraLook{}, f.err
	}
	return ai.CameraLook{
		Camera:     cctvai.Camera{Key: key, NameTH: "TF-RW-03 อโศก-เพชร"},
		CapturedAt: time.Date(2026, 11, 30, 6, 5, 0, 0, time.UTC),
		Assessment: &ai.Assessment{CongestionLevel: f.level, VehicleEstimate: 40, Summary: "รถติด"},
	}, nil
}

type fakeFlood struct{ stations []cctvai.FloodStation }

func (f fakeFlood) FloodWatch(context.Context) ([]cctvai.FloodStation, error) { return f.stations, nil }

var now = time.Date(2026, 11, 30, 13, 10, 0, 0, time.FixedZone("ICT", 7*3600))

func newService(store *memStore, looker Looker, flood FloodSource) *Service {
	s := New(store, looker, flood, slog.New(slog.NewTextHandler(io.Discard, nil)))
	s.Now = func() time.Time { return now }
	return s
}

func asokSubscriber(userID int64) model.AlertSubscription {
	return model.AlertSubscription{ID: userID, UserID: userID, Place: "อโศก", CameraKey: "bmatraffic:1787"}
}

func TestHighCongestionAlertsFollowersOnceWithinTheWindow(t *testing.T) {
	store := &memStore{subs: []model.AlertSubscription{asokSubscriber(1), asokSubscriber(2)}}
	looker := &fakeLooker{level: "high"}
	s := newService(store, looker, nil)

	res := s.RunOnce(context.Background())
	if len(res.Created) != 2 || looker.calls != 1 {
		t.Fatalf("created = %d camera looks = %d, want 2 alerts from 1 look", len(res.Created), looker.calls)
	}
	a := res.Created[0]
	if a.Message != "ตอนนี้อโศกรถติดนะ (กล้อง TF-RW-03 อโศก-เพชร 13:05)" || a.Kind != model.AlertTraffic || a.Public || a.FrameURL != "/api/v1/cctv/frames/bmatraffic:1787" {
		t.Errorf("alert = %+v", a)
	}
	if again := s.RunOnce(context.Background()); len(again.Created) != 0 {
		t.Errorf("repeat pass created %d alerts, want 0 within %s", len(again.Created), DedupeWindow)
	}
	looker.level = "severe"
	if worse := s.RunOnce(context.Background()); len(worse.Created) != 2 || !strings.Contains(worse.Created[0].Message, "หนักมาก") {
		t.Errorf("a new level is a new alert: %+v", worse.Created)
	}
}

func TestBelowHighCreatesNoAlert(t *testing.T) {
	for _, level := range []string{"low", "medium"} {
		store := &memStore{subs: []model.AlertSubscription{asokSubscriber(1)}}
		if res := newService(store, &fakeLooker{level: level}, nil).RunOnce(context.Background()); len(res.Created) != 0 {
			t.Errorf("%s created %d alerts", level, len(res.Created))
		}
	}
	store := &memStore{subs: []model.AlertSubscription{asokSubscriber(1)}}
	res := newService(store, &fakeLooker{err: errors.New("cctv-ai unavailable")}, nil).RunOnce(context.Background())
	if len(res.Created) != 0 || len(res.Errors) != 1 {
		t.Errorf("camera failure = %+v", res)
	}
}

func TestFloodWarningCreatesPublicAlert(t *testing.T) {
	level := 1.3
	flood := fakeFlood{stations: []cctvai.FloodStation{
		{Station: cctvai.Station{Code: "WL.PLK.01", ShortName: "ค.พิทยาฯ", LevelM: &level, MeasuredAt: "2026-11-30T06:10:00Z"}, FloodLevel: cctvai.FloodWarning},
		{Station: cctvai.Station{Code: "WL.X", ShortName: "ค.ปกติ"}, FloodLevel: cctvai.FloodNormal},
	}}
	store := &memStore{}
	res := newService(store, nil, flood).RunOnce(context.Background())
	if len(res.Created) != 1 {
		t.Fatalf("created = %+v", res.Created)
	}
	a := res.Created[0]
	if !a.Public || a.UserID != nil || a.Kind != model.AlertFlood || a.Level != "warning" || a.Message != "ระดับน้ำค.พิทยาฯถึงระดับเฝ้าระวัง (13:10 1.30 ม.)" {
		t.Errorf("flood alert = %+v", a)
	}
}

func TestIngestedHighObservationAlertsMatchingFollowers(t *testing.T) {
	store := &memStore{subs: []model.AlertSubscription{asokSubscriber(1), {ID: 9, UserID: 9, Place: "สีลม", CameraKey: "bmatraffic:1"}}}
	s := newService(store, nil, nil)
	obs := model.CCTVObservation{CameraID: "BKK-09", LocationName: "แยกอโศก", ObservedAt: now, CongestionLevel: "severe"}
	created := s.OnObservation(context.Background(), obs)
	if len(created) != 1 || *created[0].UserID != 1 || !strings.Contains(created[0].Message, "BKK-09 แยกอโศก") {
		t.Fatalf("created = %+v", created)
	}
	obs.CongestionLevel = "medium"
	if again := s.OnObservation(context.Background(), obs); len(again) != 0 {
		t.Errorf("medium created %d alerts", len(again))
	}
}
