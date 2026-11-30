package tools

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"strings"
	"testing"
	"time"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/apperr"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/model"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/service"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/store"
)

func frame(w, h int) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 80, 255})
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, nil)
	return buf.Bytes()
}

type cams struct{ jpg []byte }

func (c cams) FetchCameras(context.Context) ([]model.Camera, error) {
	return []model.Camera{
		{Key: "bmatraffic:603", ID: "603", Source: "bmatraffic", Kind: "traffic", NameTH: "แยกสีลม-นราธิวาส", Lat: 13.7262, Lng: 100.52797},
		{Key: "bmatraffic:604", ID: "604", Source: "bmatraffic", Kind: "traffic", NameTH: "แยกสีลม-นราธิวาส 2", Lat: 13.7263, Lng: 100.5278},
	}, nil
}
func (c cams) FetchFrame(context.Context, string) ([]byte, error) { return c.jpg, nil }

type stations struct{}

func (stations) FetchStations(context.Context) ([]model.WaterStation, error) {
	l, w, c := 1.5, 1.2, 1.4
	return []model.WaterStation{{Code: "WL.CRIT", Lat: 13.7264, Lng: 100.528, LevelM: &l, WarningM: &w, CriticalM: &c}}, nil
}

func newSvc(t *testing.T, jpg []byte) *service.Service {
	t.Helper()
	st, err := store.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	svc, err := service.New(map[string]service.CameraSource{"bmatraffic": cams{jpg}}, stations{}, st, service.Options{
		FrameCache: time.Minute, CatalogCache: time.Hour, StationCache: time.Minute, FrameRetention: time.Hour, FrameURLPrefix: "/v1/frames",
	})
	if err != nil {
		t.Fatal(err)
	}
	return svc
}

func TestOpenAIFormat(t *testing.T) {
	defs := OpenAI()
	if len(defs) != 5 {
		t.Fatalf("%d tools, want 5", len(defs))
	}
	data, _ := json.Marshal(defs)
	var parsed []struct {
		Type     string `json:"type"`
		Function struct {
			Name       string         `json:"name"`
			Parameters map[string]any `json:"parameters"`
		} `json:"function"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	for _, p := range parsed {
		if p.Type != "function" || p.Function.Name == "" || p.Function.Parameters["type"] != "object" {
			t.Errorf("bad tool definition: %+v", p)
		}
	}
}

func TestParseArguments(t *testing.T) {
	for in, want := range map[string]string{
		`{"q":"สีลม"}`:       `{"q":"สีลม"}`,
		`"{\"q\":\"สีลม\"}"`: `{"q":"สีลม"}`, // OpenAI sends arguments as a string
		``:                   `{}`,
		`null`:               `{}`,
		`""`:                 `{}`,
	} {
		got, err := ParseArguments(json.RawMessage(in))
		if err != nil || string(got) != want {
			t.Errorf("%q: got %q err=%v, want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{`[1]`, `"[1]"`, `"not json`} {
		if _, err := ParseArguments(json.RawMessage(bad)); !errors.Is(err, apperr.ErrBadRequest) {
			t.Errorf("%q: err = %v, want ErrBadRequest", bad, err)
		}
	}
}

func TestSearchAndContextAttachShrunkImage(t *testing.T) {
	svc := newSvc(t, frame(1280, 720))
	ctx := context.Background()
	res, err := Call(ctx, svc, "search_cameras", json.RawMessage(`"{\"q\":\"สีลม\"}"`), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Content, "bmatraffic:603") || len(res.Images) != 0 {
		t.Fatalf("search result = %+v", res)
	}
	res, err = Call(ctx, svc, "get_camera_context", json.RawMessage(`{"key":"bmatraffic:603"}`), Options{Caller: "test", ImageMaxSide: 640})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Images) != 1 || res.Images[0].Width != 640 || res.Images[0].Height != 360 {
		t.Fatalf("images = %+v", res.Images)
	}
	if !strings.HasPrefix(res.Images[0].DataURL, "data:image/jpeg;base64,") {
		t.Fatal("image must be a JPEG data URL")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(res.Images[0].DataURL, "data:image/jpeg;base64,"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(raw)); err != nil {
		t.Fatalf("attached image does not decode: %v", err)
	}
	if strings.Contains(res.Content, `"path"`) {
		t.Fatal("host file paths must not reach the model")
	}
}

func TestWaterToolsAndLimits(t *testing.T) {
	svc := newSvc(t, frame(100, 80))
	ctx := context.Background()
	res, err := Call(ctx, svc, "flood_watch", nil, Options{MaxImages: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(res.Content, "WL.CRIT") || len(res.Images) != 1 {
		t.Fatalf("flood_watch = %s, %d images", res.Content, len(res.Images))
	}
	res, err = Call(ctx, svc, "get_water_station_context", json.RawMessage(`{"code":"WL.CRIT","cameras":2}`), Options{})
	if err != nil || len(res.Images) != 2 || !strings.Contains(res.Content, `"flood_level":"critical"`) {
		t.Fatalf("station context = %+v err=%v", res, err)
	}
	if _, err := Call(ctx, svc, "get_water_levels", json.RawMessage(`{"lat":13.72}`), Options{}); !errors.Is(err, apperr.ErrBadRequest) {
		t.Fatalf("missing lng: err = %v", err)
	}
}

func TestCallErrors(t *testing.T) {
	svc := newSvc(t, frame(10, 10))
	ctx := context.Background()
	cases := map[string]struct {
		name, args string
		want       error
	}{
		"unknown tool":     {"delete_everything", `{}`, apperr.ErrNotFound},
		"missing key":      {"get_camera_context", `{}`, apperr.ErrBadRequest},
		"unknown camera":   {"get_camera_context", `{"key":"nope"}`, apperr.ErrNotFound},
		"radius too large": {"flood_watch", `{"radius_km":500}`, apperr.ErrBadRequest},
		"wrong type":       {"search_cameras", `{"q":5}`, apperr.ErrBadRequest},
	}
	for name, c := range cases {
		if _, err := Call(ctx, svc, c.name, json.RawMessage(c.args), Options{}); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", name, err, c.want)
		}
	}
}
