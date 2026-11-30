package bmawater

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/apperr"
)

const sample = `[
 {"water_code":"WL.PLK.01","water_name":"จุดวัดคลองพิทยาลงกรณ์*","water_name_en":"Phitthayalongkorn*","water_shortname":"ค.พิทยาฯ",
  "district_name":"บางขุนเทียน","district_name_en":"Bang Khun Thian","river_name":"คลองพิทยาลงกรณ์","latitude":13.6,"longitude":100.4,
  "wl_in":1.5,"warning":1.2,"critical":1.4,"left_bank":1.9,"right_bank":2.0,"txtStatus":"วิกฤต","txtStatus_en":"Critical",
  "site_timestamp":"/Date(1796010000000)/","datediffnow":1},
 {"water_code":"WL.NOPOS","latitude":null,"longitude":100.4},
 {"water_code":"WL.PLK.01","latitude":1,"longitude":1},
 {"water_code":"WL.OUT","latitude":13.7,"longitude":100.5,"wl_in":null,"site_timestamp":"bad","txtStatus_en":"out of order"}
]`

func TestParseStations(t *testing.T) {
	sts, err := ParseStations([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	if len(sts) != 2 {
		t.Fatalf("got %d stations, want 2", len(sts))
	}
	s := sts[0]
	if s.Code != "WL.PLK.01" || s.NameTH != "จุดวัดคลองพิทยาลงกรณ์" || s.NameEN != "Phitthayalongkorn" {
		t.Fatalf("names not cleaned: %+v", s)
	}
	if s.LevelM == nil || *s.LevelM != 1.5 || *s.CriticalM != 1.4 || s.StatusEN != "Critical" {
		t.Fatalf("levels wrong: %+v", s)
	}
	if s.MeasuredAt == nil || s.MeasuredAt.Year() != 2026 {
		t.Fatalf("timestamp not parsed: %v", s.MeasuredAt)
	}
	if out := sts[1]; out.LevelM != nil || out.MeasuredAt != nil {
		t.Fatalf("missing values must stay nil: %+v", out)
	}
}

func TestParseStationsBadPayload(t *testing.T) {
	for name, raw := range map[string]string{"not json": "<html>", "object": `{"a":1}`, "no usable rows": `[{"water_code":""}]`} {
		if _, err := ParseStations([]byte(raw)); !errors.Is(err, apperr.ErrUpstream) {
			t.Errorf("%s: err = %v, want ErrUpstream", name, err)
		}
	}
}

func TestFetchStationsSendsPagePayload(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != Endpoint || r.FormValue("payload") != "TEST_DATA_GOES_HERE" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		w.Write([]byte(sample))
	}))
	defer srv.Close()
	sts, err := New(srv.URL, 5*time.Second).FetchStations(context.Background())
	if err != nil || len(sts) != 2 {
		t.Fatalf("stations=%d err=%v", len(sts), err)
	}
}

func TestFetchStationsHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "down", http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	if _, err := New(srv.URL, 5*time.Second).FetchStations(context.Background()); !errors.Is(err, apperr.ErrUpstream) {
		t.Fatalf("err = %v, want ErrUpstream", err)
	}
}
