package store

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"thaione/backend/internal/model"
)

func TestStoreVisionObservationKeepsItsSource(t *testing.T) {
	st, ctx := testStore(t), context.Background()
	saved, err := st.InsertObservation(ctx, model.CCTVObservation{CameraID: fmt.Sprintf("TEST-V-%d", time.Now().UnixNano()), LocationName: "จุดทดสอบ",
		Lat: 13.7, Lng: 100.5, ObservedAt: time.Now(), VehicleCount: 20, CongestionLevel: "high", Source: model.SourceVision})
	if err != nil || saved.Source != model.SourceVision {
		t.Fatalf("vision row = %+v, %v", saved, err)
	}
	ingest, err := st.InsertObservation(ctx, model.CCTVObservation{CameraID: saved.CameraID + "-I", LocationName: "จุดทดสอบ",
		Lat: 13.7, Lng: 100.5, ObservedAt: time.Now(), CongestionLevel: "low"})
	if err != nil || ingest.Source != model.SourceIngest {
		t.Errorf("default source = %+v, %v", ingest, err)
	}
}

func TestStoreSubscriptionsAndAlerts(t *testing.T) {
	st, ctx := testStore(t), context.Background()
	u, _ := st.LoginUser(ctx, uniquePhone(), "")
	other, _ := st.LoginUser(ctx, uniquePhone(), "")
	place := fmt.Sprintf("ทดสอบ-%d", time.Now().UnixNano())
	// Public alerts show to every user, so the test removes what it adds.
	t.Cleanup(func() { _, _ = st.pool.Exec(context.Background(), `DELETE FROM alerts WHERE place = $1`, place) })

	sub, err := st.CreateSubscription(ctx, u.ID, place, "cam:1")
	if err != nil || sub.CameraKey != "cam:1" {
		t.Fatalf("subscribe = %+v, %v", sub, err)
	}
	again, _ := st.CreateSubscription(ctx, u.ID, place, "cam:2")
	if again.ID != sub.ID || again.CameraKey != "cam:2" {
		t.Errorf("re-subscribe = %+v, want the same row with the new camera", again)
	}
	if err := st.DeleteSubscription(ctx, other.ID, sub.ID); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("delete by another user err = %v", err)
	}

	since := time.Now().Add(-time.Minute)
	mine, err := st.InsertAlert(ctx, model.Alert{UserID: &u.ID, Kind: model.AlertTraffic, Place: place, Level: "high", Message: "ตอนนี้" + place + "รถติดนะ", CameraKey: "cam:2", ObservedAt: time.Now()})
	if err != nil || mine.Public {
		t.Fatalf("insert = %+v, %v", mine, err)
	}
	public, _ := st.InsertAlert(ctx, model.Alert{Kind: model.AlertFlood, Place: place, Level: "warning", Message: "ระดับน้ำ", ObservedAt: time.Now()})
	if dup, _ := st.RecentAlertExists(ctx, &u.ID, place, "high", since); !dup {
		t.Error("recent alert not found")
	}
	if dup, _ := st.RecentAlertExists(ctx, &other.ID, place, "high", since); dup {
		t.Error("dedupe crosses users")
	}
	if dup, _ := st.RecentAlertExists(ctx, nil, place, "warning", since); !dup {
		t.Error("public alert not found by dedupe")
	}

	if err := st.MarkAlertRead(ctx, other.ID, mine.ID); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("another user marked my alert: %v", err)
	}
	if err := st.MarkAlertRead(ctx, u.ID, mine.ID); err != nil {
		t.Fatal(err)
	}
	if err := st.MarkAlertRead(ctx, other.ID, public.ID); err != nil {
		t.Errorf("marking a public alert = %v, want accepted", err)
	}
	items, _ := st.ListAlerts(ctx, &u.ID, 50)
	var sawMine, sawPublic bool
	for _, a := range items {
		sawMine = sawMine || (a.ID == mine.ID && a.Read)
		sawPublic = sawPublic || (a.ID == public.ID && a.Public && !a.Read)
	}
	if !sawMine || !sawPublic {
		t.Errorf("my list mine=%v public=%v", sawMine, sawPublic)
	}
	anon, _ := st.ListAlerts(ctx, nil, 50)
	for _, a := range anon {
		if !a.Public {
			t.Errorf("anonymous list has a private alert: %+v", a)
		}
	}
	if err := st.DeleteSubscription(ctx, u.ID, sub.ID); err != nil {
		t.Errorf("delete = %v", err)
	}
}
