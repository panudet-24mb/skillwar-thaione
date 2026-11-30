package store

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestSaveLatestPrune(t *testing.T) {
	s, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	base := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	old, _ := s.SaveFrame("bmatraffic", "603", base, []byte("old"))
	newer, _ := s.SaveFrame("bmatraffic", "603", base.Add(2*time.Hour), []byte("new"))
	latest, ok, err := s.LatestFrame("bmatraffic", "603")
	if err != nil || !ok || latest.Path != newer || !latest.CapturedAt.Equal(base.Add(2*time.Hour)) {
		t.Fatalf("latest = %+v ok=%v err=%v", latest, ok, err)
	}
	if err := s.Prune("bmatraffic", "603", time.Hour, 0, base.Add(2*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("old frame should be pruned")
	}
	// The newest frame is kept even when it is past retention.
	if err := s.Prune("bmatraffic", "603", time.Minute, 0, base.Add(48*time.Hour)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(newer); err != nil {
		t.Fatal("newest frame must be kept")
	}
}

func TestLatestFrameNone(t *testing.T) {
	s, _ := New(t.TempDir())
	if _, ok, err := s.LatestFrame("bmatraffic", "1"); ok || err != nil {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
}

func TestRejectsUnsafeKeys(t *testing.T) {
	s, _ := New(t.TempDir())
	for _, id := range []string{"../x", "a/b", "", ".."} {
		if _, err := s.SaveFrame("bmatraffic", id, time.Now(), []byte("x")); err == nil {
			t.Errorf("id %q accepted", id)
		}
	}
}

func TestSnapshotRoundTripAndAudit(t *testing.T) {
	s, _ := New(t.TempDir())
	now := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)
	if err := SaveSnapshot(s, "cameras", Snapshot[string]{FetchedAt: now, Items: []string{"a", "b"}}); err != nil {
		t.Fatal(err)
	}
	got, ok, err := LoadSnapshot[string](s, "cameras")
	if err != nil || !ok || len(got.Items) != 2 || !got.FetchedAt.Equal(now) {
		t.Fatalf("snapshot = %+v ok=%v err=%v", got, ok, err)
	}
	if _, ok, _ := LoadSnapshot[string](s, "missing"); ok {
		t.Fatal("missing snapshot reported as present")
	}
	if err := s.Audit(AuditEntry{At: now, Caller: "t", Camera: "bmatraffic:603", Action: "frame", Outcome: "fetched"}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(s.Root() + "/audit.jsonl")
	if !strings.Contains(string(data), `"outcome":"fetched"`) {
		t.Fatalf("audit line missing: %s", data)
	}
}
