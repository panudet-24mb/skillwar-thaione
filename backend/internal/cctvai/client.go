// Package cctvai is the client of the CCTV team's service (services/cctv-ai):
// camera search, live frames, canal water levels and its OpenAI-format tools.
package cctvai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Timeouts per call. cctv-ai may fetch a frame from a slow upstream camera.
const (
	searchTimeout  = 5 * time.Second
	contextTimeout = 25 * time.Second
	floodTimeout   = 25 * time.Second
	frameTimeout   = 15 * time.Second
	healthTimeout  = 2 * time.Second
	maxBodyBytes   = 16 << 20
)

// Errors callers can branch on.
var (
	ErrUnavailable = errors.New("cctv-ai unavailable")
	ErrNotFound    = errors.New("cctv-ai: not found")
)

// Flood levels as cctv-ai reports them.
const (
	FloodNormal   = "normal"
	FloodWarning  = "warning"
	FloodCritical = "critical"
	FloodUnknown  = "unknown"
)

// Client calls cctv-ai over HTTP.
type Client struct {
	baseURL string
	key     string
	http    *http.Client
}

// New builds a client. key is optional (sent as a Bearer token when set).
func New(baseURL, key string) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), key: key, http: &http.Client{}}
}

// Camera is one public camera.
type Camera struct {
	Key       string  `json:"key"`
	NameTH    string  `json:"name_th"`
	NameEN    string  `json:"name_en"`
	Location  string  `json:"location"`
	Direction string  `json:"direction"`
	Lat       float64 `json:"lat"`
	Lng       float64 `json:"lng"`
}

// DisplayName is the Thai name, else the English one, else the key.
func (c Camera) DisplayName() string {
	for _, s := range []string{c.NameTH, c.NameEN, c.Location} {
		if strings.TrimSpace(s) != "" {
			return s
		}
	}
	return c.Key
}

// Station is one canal water-level station.
type Station struct {
	Code       string   `json:"code"`
	NameTH     string   `json:"name_th"`
	ShortName  string   `json:"short_name"`
	DistrictTH string   `json:"district_th"`
	River      string   `json:"river"`
	Lat        float64  `json:"lat"`
	Lng        float64  `json:"lng"`
	LevelM     *float64 `json:"level_m"`
	WarningM   *float64 `json:"warning_m"`
	CriticalM  *float64 `json:"critical_m"`
	StatusEN   string   `json:"status_en"`
	MeasuredAt string   `json:"measured_at"`
}

// FloodLevel compares the level with the station's own thresholds, as cctv-ai does.
func (s Station) FloodLevel() string {
	if s.LevelM == nil || strings.EqualFold(s.StatusEN, "out of order") {
		return FloodUnknown
	}
	switch {
	case s.CriticalM != nil && *s.LevelM >= *s.CriticalM:
		return FloodCritical
	case s.WarningM != nil && *s.LevelM >= *s.WarningM:
		return FloodWarning
	case s.WarningM == nil && s.CriticalM == nil:
		return FloodUnknown
	}
	return FloodNormal
}

// FloodStation is a station with its flood level.
type FloodStation struct {
	Station    Station `json:"station"`
	FloodLevel string  `json:"flood_level"`
}

// Image is a frame attached to a tool result.
type Image struct {
	CameraKey  string `json:"camera_key"`
	CapturedAt string `json:"captured_at"`
	Stale      bool   `json:"stale"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	DataURL    string `json:"data_url"`
}

// Base64 returns the JPEG as base64 without the data: prefix (the form Ollama takes).
func (i Image) Base64() string {
	if _, after, ok := strings.Cut(i.DataURL, ";base64,"); ok {
		return after
	}
	return i.DataURL
}

// ToolResult is what POST /v1/tools/call returns.
type ToolResult struct {
	Name    string  `json:"name"`
	Content string  `json:"content"`
	Images  []Image `json:"images"`
}

// ToolDef is one OpenAI-format tool definition.
type ToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// CameraContext is the latest frame of a camera and the water stations around it.
type CameraContext struct {
	Camera     Camera
	CapturedAt time.Time
	Stale      bool
	Image      *Image
	Stations   []Station
}

// SearchCameras finds cameras by a short place name.
func (c *Client) SearchCameras(ctx context.Context, q string, limit int) ([]Camera, error) {
	v := url.Values{"q": {q}, "limit": {strconv.Itoa(limit)}}
	var out struct {
		Cameras []struct {
			Camera Camera `json:"camera"`
		} `json:"cameras"`
	}
	if err := c.getJSON(ctx, searchTimeout, "/v1/cameras?"+v.Encode(), &out); err != nil {
		return nil, err
	}
	cams := make([]Camera, 0, len(out.Cameras))
	for _, r := range out.Cameras {
		cams = append(cams, r.Camera)
	}
	return cams, nil
}

// NearbyStations lists water stations within radiusKM of a point.
func (c *Client) NearbyStations(ctx context.Context, lat, lng, radiusKM float64, limit int) ([]Station, error) {
	v := url.Values{"lat": {ftoa(lat)}, "lng": {ftoa(lng)}, "radius_km": {ftoa(radiusKM)}, "limit": {strconv.Itoa(limit)}}
	var out struct {
		Stations []struct {
			Station Station `json:"station"`
		} `json:"stations"`
	}
	if err := c.getJSON(ctx, searchTimeout, "/v1/water-stations?"+v.Encode(), &out); err != nil {
		return nil, err
	}
	sts := make([]Station, 0, len(out.Stations))
	for _, r := range out.Stations {
		sts = append(sts, r.Station)
	}
	return sts, nil
}

// FloodWatch lists stations at warning or critical level, worst first.
func (c *Client) FloodWatch(ctx context.Context) ([]FloodStation, error) {
	var out struct {
		Stations []FloodStation `json:"stations"`
	}
	if err := c.getJSON(ctx, floodTimeout, "/v1/flood-watch?radius_km=1&cameras=1", &out); err != nil {
		return nil, err
	}
	return out.Stations, nil
}

// Tools returns cctv-ai's tool definitions.
func (c *Client) Tools(ctx context.Context) ([]ToolDef, error) {
	var out struct {
		Tools []struct {
			Function ToolDef `json:"function"`
		} `json:"tools"`
	}
	if err := c.getJSON(ctx, searchTimeout, "/v1/tools", &out); err != nil {
		return nil, err
	}
	defs := make([]ToolDef, 0, len(out.Tools))
	for _, t := range out.Tools {
		defs = append(defs, t.Function)
	}
	return defs, nil
}

// CallTool runs one cctv-ai tool with at most maxImages frames of imageMaxSide pixels.
func (c *Client) CallTool(ctx context.Context, name string, args map[string]any, maxImages, imageMaxSide int) (ToolResult, error) {
	if args == nil {
		args = map[string]any{}
	}
	body, err := json.Marshal(map[string]any{"name": name, "arguments": args, "max_images": maxImages, "image_max_side": imageMaxSide})
	if err != nil {
		return ToolResult{}, fmt.Errorf("encode tool call: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, contextTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/v1/tools/call", bytes.NewReader(body))
	if err != nil {
		return ToolResult{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	var out ToolResult
	if err := c.doJSON(req, &out); err != nil {
		return ToolResult{}, err
	}
	return out, nil
}

// CameraContext fetches the latest frame of one camera (one image, 512 px) and nearby stations.
func (c *Client) CameraContext(ctx context.Context, key string) (CameraContext, error) {
	res, err := c.CallTool(ctx, "get_camera_context", map[string]any{"key": key}, 1, 512)
	if err != nil {
		return CameraContext{}, err
	}
	var content struct {
		Camera Camera `json:"camera"`
		Frame  *struct {
			CapturedAt time.Time `json:"captured_at"`
			Stale      bool      `json:"stale"`
		} `json:"frame"`
		WaterStations []struct {
			Station Station `json:"station"`
		} `json:"water_stations"`
	}
	if err := json.Unmarshal([]byte(res.Content), &content); err != nil {
		return CameraContext{}, fmt.Errorf("decode camera context: %w", err)
	}
	out := CameraContext{Camera: content.Camera}
	if content.Frame != nil {
		out.CapturedAt, out.Stale = content.Frame.CapturedAt, content.Frame.Stale
	}
	if len(res.Images) > 0 {
		img := res.Images[0]
		out.Image = &img
	}
	for _, w := range content.WaterStations {
		out.Stations = append(out.Stations, w.Station)
	}
	return out, nil
}

// Frame returns the latest JPEG of a camera.
func (c *Client) Frame(ctx context.Context, key string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, frameTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/v1/cameras/"+url.PathEscape(key)+"/frame?format=jpeg", nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
}

// Check confirms cctv-ai answers /healthz.
func (c *Client) Check(ctx context.Context) error {
	return c.getJSON(ctx, healthTimeout, "/healthz", &struct{}{})
}

func (c *Client) getJSON(ctx context.Context, timeout time.Duration, path string, dst any) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	return c.doJSON(req, dst)
}

func (c *Client) doJSON(req *http.Request, dst any) error {
	resp, err := c.do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxBodyBytes)).Decode(dst); err != nil {
		return fmt.Errorf("decode cctv-ai %s: %w", req.URL.Path, err)
	}
	return nil
}

// do sends the request and turns transport failures and non-2xx answers into errors.
func (c *Client) do(req *http.Request) (*http.Response, error) {
	req.Header.Set("X-Caller", "thaione-core")
	if c.key != "" {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w at %s: %v", ErrUnavailable, c.baseURL, err)
	}
	if resp.StatusCode/100 == 2 {
		return resp, nil
	}
	defer resp.Body.Close()
	msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	text := strings.TrimSpace(string(msg))
	switch {
	case resp.StatusCode == http.StatusNotFound:
		return nil, fmt.Errorf("%w: %s", ErrNotFound, text)
	case resp.StatusCode >= 500 || resp.StatusCode == http.StatusUnauthorized:
		return nil, fmt.Errorf("%w: %s returned %d: %s", ErrUnavailable, req.URL.Path, resp.StatusCode, text)
	}
	return nil, fmt.Errorf("cctv-ai %s returned %d: %s", req.URL.Path, resp.StatusCode, text)
}

func ftoa(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }
