package cctvai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Bodies copied from the running service (services/cctv-ai) on 2026-11-30, trimmed.
const camerasBody = `{"cameras":[{"camera":{"key":"bmatraffic:1787","id":"1787","source":"bmatraffic","kind":"traffic","name_th":"TF-RW-03 อโศก-เพชร","name_en":"","location":"อโศก-เพชร","direction":"","lat":13.74904,"lng":100.56352},"distance_km":-1}],"count":1}`

const contextContent = `{"camera":{"key":"bmatraffic:1787","name_th":"TF-RW-03 อโศก-เพชร","location":"อโศก-เพชร","lat":13.74904,"lng":100.56352},"frame":{"camera_key":"bmatraffic:1787","captured_at":"2026-11-30T06:18:46.647757Z","stale":false,"url":"/v1/frames/bmatraffic/1787/x.jpg"},"water_stations":[{"distance_km":0.144,"station":{"code":"WL.SSB.03","name_th":"จุดวัดคลองแสนแสบ ช่วงอโศก","level_m":-0.21,"warning_m":0,"critical_m":0.15,"status_en":"Normal","measured_at":"2026-11-30T06:10:00Z"}}]}`

const floodBody = `{"count":1,"stations":[{"station":{"code":"WL.PLK.01","name_th":"จุดวัดคลองพิทยาลงกรณ์","short_name":"ค.พิทยาฯ","level_m":1.49,"warning_m":1.2,"critical_m":1.4,"measured_at":"2026-11-30T06:10:00Z"},"flood_level":"critical","cameras":[]}]}`

type recordedCall struct {
	path, auth, body string
}

func newService(t *testing.T, calls *[]recordedCall) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		*calls = append(*calls, recordedCall{r.URL.RequestURI(), r.Header.Get("Authorization"), string(body)})
		switch {
		case r.URL.Path == "/v1/cameras":
			_, _ = io.WriteString(w, camerasBody)
		case r.URL.Path == "/v1/tools/call":
			res, _ := json.Marshal(ToolResult{Name: "get_camera_context", Content: contextContent,
				Images: []Image{{CameraKey: "bmatraffic:1787", CapturedAt: "2026-11-30T06:18:46Z", Width: 352, Height: 288, DataURL: "data:image/jpeg;base64,/9j/AA=="}}})
			_, _ = w.Write(res)
		case r.URL.Path == "/v1/flood-watch":
			_, _ = io.WriteString(w, floodBody)
		case r.URL.Path == "/v1/cameras/bmatraffic:1787/frame":
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write([]byte{0xff, 0xd8, 0xff})
		case r.URL.Path == "/healthz":
			_, _ = io.WriteString(w, `{"status":"ok"}`)
		default:
			http.Error(w, `{"error":"camera not found"}`, http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestSearchCamerasAndFloodWatchDecodeTheServiceShapes(t *testing.T) {
	var calls []recordedCall
	c := New(newService(t, &calls).URL, "secret")
	cams, err := c.SearchCameras(context.Background(), "อโศก", 2)
	if err != nil || len(cams) != 1 || cams[0].Key != "bmatraffic:1787" || cams[0].DisplayName() != "TF-RW-03 อโศก-เพชร" || cams[0].Lat != 13.74904 {
		t.Fatalf("cameras = %+v err=%v", cams, err)
	}
	if !strings.Contains(calls[0].path, "limit=2") || calls[0].auth != "Bearer secret" {
		t.Errorf("request = %+v", calls[0])
	}
	flood, err := c.FloodWatch(context.Background())
	if err != nil || len(flood) != 1 || flood[0].FloodLevel != FloodCritical || *flood[0].Station.LevelM != 1.49 {
		t.Errorf("flood = %+v err=%v", flood, err)
	}
	if err := c.Check(context.Background()); err != nil {
		t.Errorf("check: %v", err)
	}
}

func TestCameraContextReturnsFrameImageAndStations(t *testing.T) {
	var calls []recordedCall
	c := New(newService(t, &calls).URL, "")
	cc, err := c.CameraContext(context.Background(), "bmatraffic:1787")
	if err != nil {
		t.Fatal(err)
	}
	if cc.Camera.NameTH != "TF-RW-03 อโศก-เพชร" || cc.CapturedAt.IsZero() || cc.Image == nil || cc.Image.Base64() != "/9j/AA==" {
		t.Errorf("context = %+v", cc)
	}
	if len(cc.Stations) != 1 || cc.Stations[0].FloodLevel() != FloodNormal {
		t.Errorf("stations = %+v", cc.Stations)
	}
	if !strings.Contains(calls[0].body, `"max_images":1`) || !strings.Contains(calls[0].body, `"key":"bmatraffic:1787"`) || calls[0].auth != "" {
		t.Errorf("tool call = %+v", calls[0])
	}
	jpeg, err := c.Frame(context.Background(), "bmatraffic:1787")
	if err != nil || len(jpeg) != 3 {
		t.Errorf("frame = %v err=%v", jpeg, err)
	}
}

func TestErrorsSayNotFoundOrUnavailable(t *testing.T) {
	var calls []recordedCall
	srv := newService(t, &calls)
	if _, err := New(srv.URL, "").Frame(context.Background(), "nope:1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing camera err = %v", err)
	}
	down := New("http://127.0.0.1:1", "")
	if _, err := down.SearchCameras(context.Background(), "อโศก", 1); !errors.Is(err, ErrUnavailable) {
		t.Errorf("down err = %v", err)
	}
}

func TestStationFloodLevelUsesItsThresholds(t *testing.T) {
	f := func(v float64) *float64 { return &v }
	cases := map[string]Station{
		FloodCritical: {LevelM: f(1.5), WarningM: f(1.2), CriticalM: f(1.4)},
		FloodWarning:  {LevelM: f(1.3), WarningM: f(1.2), CriticalM: f(1.4)},
		FloodNormal:   {LevelM: f(0.2), WarningM: f(1.2), CriticalM: f(1.4)},
		FloodUnknown:  {LevelM: f(0.2), StatusEN: "Out of order", WarningM: f(1)},
	}
	for want, st := range cases {
		if got := st.FloodLevel(); got != want {
			t.Errorf("%+v = %s, want %s", st, got, want)
		}
	}
}
