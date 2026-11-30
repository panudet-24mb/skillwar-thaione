// Package tools describes the service to an LLM and runs the tool calls it makes.
//
// The definitions follow the OpenAI "tools" format, which Ollama, LM Studio,
// vLLM and llama.cpp server all accept for local models such as Qwen.
// A call returns the JSON result for the model plus the camera frames as
// base64 data URLs, ready to be attached as image_url parts.
package tools

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/apperr"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/model"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/privacy"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/service"
)

// SystemPrompt tells the model when and how to use the tools. The core may
// append it to its own system prompt.
const SystemPrompt = `You can look at live public cameras and canal water levels in Bangkok.
- To find a place, call search_cameras with a short place name only (for example "สีลม", "พระราม 9", "Asok"), not the whole question. If you know coordinates, pass lat and lng instead.
- For "is it jammed / flooded / smoky at <place>", find a camera, then call get_camera_context with its key and look at the attached image.
- For "is <canal> flooding" or a water level question, call get_water_levels near the place, then get_water_station_context for the station.
- For "where is it flooding now", call flood_watch.
- Images are attached after the tool result, one per camera, labelled with the camera key.
- Describe only aggregate scene facts: traffic density, standing water, smoke or fire. Never identify, describe or track a person, and never read a licence plate.
- Say when the frame was captured, and say so if a frame is stale or missing.`

func obj(required []string, props map[string]any) map[string]any {
	o := map[string]any{"type": "object", "properties": props}
	if len(required) > 0 {
		o["required"] = required
	}
	return o
}

var definitions = []struct {
	Name, Description string
	Parameters        map[string]any
}{
	{
		"search_cameras",
		"Find public Bangkok cameras by a short place name (Thai or English) or near coordinates. Returns camera keys to use with get_camera_context. Pass only the place name, e.g. สีลม, not a full question.",
		obj(nil, map[string]any{
			"q":         map[string]any{"type": "string", "description": "short place name, e.g. สีลม, พระราม 9, Asok"},
			"lat":       map[string]any{"type": "number", "description": "latitude; give together with lng"},
			"lng":       map[string]any{"type": "number", "description": "longitude; give together with lat"},
			"radius_km": map[string]any{"type": "number", "description": "only cameras within this distance of lat/lng"},
			"limit":     map[string]any{"type": "integer", "minimum": 1, "maximum": 20, "default": 5},
		}),
	},
	{
		"get_camera_context",
		"Latest frame of one camera (attached as an image) plus the water-level stations around it. Use for traffic, flooding or smoke at a place.",
		obj([]string{"key"}, map[string]any{
			"key":       map[string]any{"type": "string", "description": "camera key from search_cameras, e.g. bmatraffic:603 or itic:ITICM_BMAMI0102"},
			"radius_km": map[string]any{"type": "number", "default": 3, "description": "radius for water-level stations"},
		}),
	},
	{
		"get_water_levels",
		"Canal water-level stations near coordinates, with level, warning and critical thresholds in metres. No images.",
		obj([]string{"lat", "lng"}, map[string]any{
			"lat":       map[string]any{"type": "number"},
			"lng":       map[string]any{"type": "number"},
			"radius_km": map[string]any{"type": "number", "default": 3},
			"limit":     map[string]any{"type": "integer", "minimum": 1, "maximum": 20, "default": 5},
		}),
	},
	{
		"get_water_station_context",
		"One water-level station with its flood level (normal, warning, critical, unknown) and the latest frames of the street cameras around it (attached as images).",
		obj([]string{"code"}, map[string]any{
			"code":      map[string]any{"type": "string", "description": "station code from get_water_levels, e.g. WL.SSB.03"},
			"radius_km": map[string]any{"type": "number", "default": 1},
			"cameras":   map[string]any{"type": "integer", "minimum": 1, "maximum": 4, "default": 2},
		}),
	},
	{
		"flood_watch",
		"Every water-level station now at warning or critical level, worst first, with frames of nearby street cameras (attached as images).",
		obj(nil, map[string]any{
			"radius_km": map[string]any{"type": "number", "default": 1},
			"cameras":   map[string]any{"type": "integer", "minimum": 1, "maximum": 2, "default": 1},
		}),
	},
}

// OpenAI returns the definitions in the OpenAI "tools" request format.
func OpenAI() []map[string]any {
	out := make([]map[string]any, len(definitions))
	for i, d := range definitions {
		out[i] = map[string]any{"type": "function", "function": map[string]any{
			"name": d.Name, "description": d.Description, "parameters": d.Parameters,
		}}
	}
	return out
}

// Names lists the tool names.
func Names() []string {
	out := make([]string, len(definitions))
	for i, d := range definitions {
		out[i] = d.Name
	}
	return out
}

// Image is one frame ready to attach to the model's next message.
type Image struct {
	CameraKey  string `json:"camera_key"`
	CapturedAt string `json:"captured_at"`
	Stale      bool   `json:"stale"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	DataURL    string `json:"data_url"` // data:image/jpeg;base64,...
}

// Result is what a tool call returns. Content is the JSON text to put in the
// "tool" message; Images go in a following user message as image_url parts.
type Result struct {
	Name    string  `json:"name"`
	Content string  `json:"content"`
	Images  []Image `json:"images"`
}

// Options limit what a call sends back to a local model.
type Options struct {
	Caller       string
	MaxImages    int // frames attached per call
	ImageMaxSide int // longer side of each attached frame, in pixels
}

type args struct {
	Q        string   `json:"q"`
	Key      string   `json:"key"`
	Code     string   `json:"code"`
	Lat      *float64 `json:"lat"`
	Lng      *float64 `json:"lng"`
	RadiusKM float64  `json:"radius_km"`
	Limit    int      `json:"limit"`
	Cameras  int      `json:"cameras"`
}

// ParseArguments accepts the arguments as a JSON object or as a JSON string
// holding an object (OpenAI-style models send the latter).
func ParseArguments(raw json.RawMessage) (json.RawMessage, error) {
	raw = json.RawMessage(strings.TrimSpace(string(raw)))
	if len(raw) == 0 || string(raw) == "null" {
		return json.RawMessage("{}"), nil
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return nil, fmt.Errorf("%w: arguments: %v", apperr.ErrBadRequest, err)
		}
		if strings.TrimSpace(s) == "" {
			return json.RawMessage("{}"), nil
		}
		raw = json.RawMessage(s)
	}
	if raw[0] != '{' {
		return nil, fmt.Errorf("%w: arguments must be a JSON object", apperr.ErrBadRequest)
	}
	return raw, nil
}

func clamp(v, lo, hi, def int) int {
	if v == 0 {
		return def
	}
	return min(max(v, lo), hi)
}

// Call runs one tool call.
func Call(ctx context.Context, svc *service.Service, name string, rawArgs json.RawMessage, opt Options) (Result, error) {
	raw, err := ParseArguments(rawArgs)
	if err != nil {
		return Result{}, err
	}
	var a args
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	if err := dec.Decode(&a); err != nil {
		return Result{}, fmt.Errorf("%w: arguments: %v", apperr.ErrBadRequest, err)
	}
	if a.RadiusKM < 0 || a.RadiusKM > 20 {
		return Result{}, fmt.Errorf("%w: radius_km must be between 0 and 20", apperr.ErrBadRequest)
	}
	opt.MaxImages = clamp(opt.MaxImages, 0, 8, 4)
	opt.ImageMaxSide = clamp(opt.ImageMaxSide, 64, 2048, 768)

	var out any
	var frames []*model.Frame
	switch name {
	case "search_cameras":
		res, err := svc.Search(ctx, service.SearchQuery{Text: a.Q, Lat: a.Lat, Lng: a.Lng, RadiusKM: a.RadiusKM, Limit: clamp(a.Limit, 1, 20, 5)})
		if err != nil {
			return Result{}, err
		}
		type row struct {
			Key        string   `json:"key"`
			Name       string   `json:"name"`
			Direction  string   `json:"direction,omitempty"`
			Lat        float64  `json:"lat"`
			Lng        float64  `json:"lng"`
			DistanceKM *float64 `json:"distance_km,omitempty"`
		}
		rows := make([]row, len(res))
		for i, r := range res {
			rows[i] = row{Key: r.Camera.Key, Name: r.Camera.NameTH, Direction: r.Camera.Direction, Lat: r.Camera.Lat, Lng: r.Camera.Lng}
			if r.DistanceKM >= 0 {
				d := r.DistanceKM
				rows[i].DistanceKM = &d
			}
		}
		hint := ""
		if len(rows) == 0 {
			hint = "No camera matched. Try a shorter or different place name, or pass lat and lng."
		}
		out = map[string]any{"count": len(rows), "cameras": rows, "hint": hint}
	case "get_camera_context":
		if strings.TrimSpace(a.Key) == "" {
			return Result{}, fmt.Errorf("%w: key is required", apperr.ErrBadRequest)
		}
		c, err := svc.Context(ctx, a.Key, opt.Caller, a.RadiusKM)
		if err != nil {
			return Result{}, err
		}
		frames = append(frames, c.Frame)
		out = c
	case "get_water_levels":
		if a.Lat == nil || a.Lng == nil {
			return Result{}, fmt.Errorf("%w: lat and lng are required", apperr.ErrBadRequest)
		}
		radius := a.RadiusKM
		if radius == 0 {
			radius = 3
		}
		sts, err := svc.NearbyStations(ctx, *a.Lat, *a.Lng, radius, clamp(a.Limit, 1, 20, 5))
		if err != nil {
			return Result{}, err
		}
		out = map[string]any{"count": len(sts), "stations": sts}
	case "get_water_station_context":
		if strings.TrimSpace(a.Code) == "" {
			return Result{}, fmt.Errorf("%w: code is required", apperr.ErrBadRequest)
		}
		wc, err := svc.WaterContext(ctx, a.Code, opt.Caller, a.RadiusKM, clamp(a.Cameras, 1, 4, 2))
		if err != nil {
			return Result{}, err
		}
		for _, c := range wc.Cameras {
			frames = append(frames, c.Frame)
		}
		out = wc
	case "flood_watch":
		list, err := svc.FloodWatch(ctx, opt.Caller, a.RadiusKM, clamp(a.Cameras, 1, 2, 1))
		if err != nil {
			return Result{}, err
		}
		for _, wc := range list {
			for _, c := range wc.Cameras {
				frames = append(frames, c.Frame)
			}
		}
		out = map[string]any{"count": len(list), "stations": list, "notice": service.Notice}
	default:
		return Result{}, fmt.Errorf("%w: unknown tool %q (known: %s)", apperr.ErrNotFound, name, strings.Join(Names(), ", "))
	}

	res := Result{Name: name, Images: []Image{}}
	for _, f := range frames {
		if f == nil || len(res.Images) >= opt.MaxImages {
			continue
		}
		img, err := attach(f, opt.ImageMaxSide)
		if err != nil {
			continue // the frame is still listed in the JSON result
		}
		res.Images = append(res.Images, img)
	}
	content, err := json.Marshal(trimPaths(out))
	if err != nil {
		return Result{}, err
	}
	res.Content = string(content)
	return res, nil
}

func attach(f *model.Frame, maxSide int) (Image, error) {
	data, err := os.ReadFile(f.Path)
	if err != nil {
		return Image{}, err
	}
	small, w, h, err := privacy.Shrink(data, maxSide)
	if err != nil {
		return Image{}, err
	}
	return Image{
		CameraKey: f.CameraKey, CapturedAt: f.CapturedAt.Format("2006-01-02T15:04:05Z07:00"), Stale: f.Stale,
		Width: w, Height: h, DataURL: "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(small),
	}, nil
}

// trimPaths drops host file paths from the JSON the model reads; the model
// gets the image itself and does not need to know where it is stored.
func trimPaths(v any) any {
	data, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var generic any
	if err := json.Unmarshal(data, &generic); err != nil {
		return v
	}
	var walk func(any)
	walk = func(n any) {
		switch t := n.(type) {
		case map[string]any:
			delete(t, "path")
			for _, c := range t {
				walk(c)
			}
		case []any:
			for _, c := range t {
				walk(c)
			}
		}
	}
	walk(generic)
	return generic
}
