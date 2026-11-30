package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"thaione/backend/internal/cctvai"
	"thaione/backend/internal/model"
)

// CCTV is what the assistant and the alert watcher read from cctv-ai.
type CCTV interface {
	SearchCameras(ctx context.Context, q string, limit int) ([]cctvai.Camera, error)
	CameraContext(ctx context.Context, key string) (cctvai.CameraContext, error)
	NearbyStations(ctx context.Context, lat, lng, radiusKM float64, limit int) ([]cctvai.Station, error)
	FloodWatch(ctx context.Context) ([]cctvai.FloodStation, error)
	Tools(ctx context.Context) ([]cctvai.ToolDef, error)
	CallTool(ctx context.Context, name string, args map[string]any, maxImages, imageMaxSide int) (cctvai.ToolResult, error)
}

// ObservationSaver stores vision results as cctv_observations rows.
type ObservationSaver interface {
	InsertObservation(ctx context.Context, o model.CCTVObservation) (model.CCTVObservation, error)
}

// Assessment is the model's reading of one camera frame.
type Assessment struct {
	CongestionLevel string `json:"congestion_level"`
	VehicleEstimate int    `json:"vehicle_estimate"`
	StandingWater   bool   `json:"standing_water"`
	Summary         string `json:"summary"`
}

// CameraLook is a camera with its latest frame time and assessment (nil when the frame could not be read).
type CameraLook struct {
	Camera      cctvai.Camera
	CapturedAt  time.Time
	Stale       bool
	Assessment  *Assessment
	AssessError string
	Stations    []cctvai.Station
}

const (
	visionTimeout     = 60 * time.Second
	visionNumPredict  = 160
	visionCacheTTL    = 2 * time.Minute
	visionCacheMax    = 200
	maxSummaryRunes   = 200
	maxLocationRunes  = 200
	visionEventType   = "vision"
	standingWaterType = "standing_water"
)

const visionPrompt = `คุณวิเคราะห์ภาพจากกล้องจราจรสาธารณะ ตอบ JSON เท่านั้น:
{"congestion_level":"low|medium|high|severe","vehicle_estimate":<จำนวนรถที่เห็นโดยประมาณ>,"standing_water":true|false,"summary":"<สรุปสภาพจราจรภาษาไทย 1 บรรทัด>"}
low=โล่ง medium=หนาแน่นปานกลาง high=ติดขัด severe=ติดหนักแทบไม่ขยับ standing_water=มีน้ำท่วมขังบนถนน
ห้ามระบุตัวบุคคลหรืออ่านทะเบียนรถ`

// Vision fetches a camera's latest frame from cctv-ai, has the model assess it,
// caches the result per frame and saves it as a vision observation.
type Vision struct {
	llm   LLM
	cctv  CCTV
	saver ObservationSaver
	log   *slog.Logger

	mu    sync.Mutex
	cache map[string]cachedLook
}

type cachedLook struct {
	look CameraLook
	at   time.Time
}

// NewVision wires the frame assessor.
func NewVision(llm LLM, cctv CCTV, saver ObservationSaver, log *slog.Logger) *Vision {
	return &Vision{llm: llm, cctv: cctv, saver: saver, log: log, cache: map[string]cachedLook{}}
}

// Look returns the camera's latest frame assessment. A look younger than
// visionCacheTTL is reused without calling cctv-ai or the model, so a chat
// follow-up and the alert watcher share one assessment. A cctv-ai failure is
// an error; a model failure leaves Assessment nil and sets AssessError.
func (v *Vision) Look(ctx context.Context, key string) (CameraLook, error) {
	if cached, ok := v.cached(key); ok {
		return cached, nil
	}
	cc, err := v.cctv.CameraContext(ctx, key)
	if err != nil {
		return CameraLook{}, err
	}
	look := CameraLook{Camera: cc.Camera, CapturedAt: cc.CapturedAt, Stale: cc.Stale, Stations: cc.Stations}
	if look.Camera.Key == "" {
		look.Camera.Key = key
	}
	if cc.Image == nil {
		look.AssessError = "ไม่มีภาพล่าสุดจากกล้อง"
		return look, nil
	}
	assessment, err := v.Assess(ctx, cc.Image.Base64(), look.Camera.DisplayName())
	if err != nil {
		v.log.Warn("assess frame", "camera", key, "err", err)
		look.AssessError = err.Error()
		return look, nil
	}
	look.Assessment = &assessment
	v.store(key, look)
	v.save(ctx, look)
	return look, nil
}

// Assess asks the vision model about one frame.
func (v *Vision) Assess(ctx context.Context, imageBase64, cameraName string) (Assessment, error) {
	ctx, cancel := context.WithTimeout(ctx, visionTimeout)
	defer cancel()
	raw, err := v.llm.ChatJSON(ctx, []Message{
		{Role: "system", Content: visionPrompt},
		{Role: "user", Content: "ภาพล่าสุดจากกล้อง " + cameraName, Images: []string{imageBase64}},
	}, visionNumPredict)
	if err != nil {
		return Assessment{}, fmt.Errorf("vision model: %w", err)
	}
	return ParseAssessment(raw)
}

var levelAliases = map[string]string{
	"low": "low", "light": "low", "free": "low", "โล่ง": "low", "น้อย": "low",
	"medium": "medium", "moderate": "medium", "ปานกลาง": "medium",
	"high": "high", "heavy": "high", "congested": "high", "ติดขัด": "high", "สูง": "high",
	"severe": "severe", "very high": "severe", "jammed": "severe", "หนาแน่นมาก": "severe",
}

// ParseAssessment validates the model's JSON and normalises the level.
func ParseAssessment(raw string) (Assessment, error) {
	var out struct {
		CongestionLevel string  `json:"congestion_level"`
		VehicleEstimate float64 `json:"vehicle_estimate"`
		StandingWater   bool    `json:"standing_water"`
		Summary         string  `json:"summary"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &out); err != nil {
		return Assessment{}, errors.New("vision model did not return JSON")
	}
	level, ok := levelAliases[strings.ToLower(strings.TrimSpace(out.CongestionLevel))]
	if !ok {
		return Assessment{}, fmt.Errorf("vision model returned unknown congestion_level %q", out.CongestionLevel)
	}
	a := Assessment{CongestionLevel: level, VehicleEstimate: max(int(out.VehicleEstimate), 0), StandingWater: out.StandingWater}
	a.Summary = truncateRunes(strings.Join(strings.Fields(out.Summary), " "), maxSummaryRunes)
	if a.Summary == "" {
		a.Summary = "ความหนาแน่น" + congestionThai(level)
	}
	return a, nil
}

func (v *Vision) cached(key string) (CameraLook, bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	c, ok := v.cache[key]
	if !ok || time.Since(c.at) > visionCacheTTL {
		return CameraLook{}, false
	}
	look := c.look
	assessment := *c.look.Assessment
	look.Assessment = &assessment
	return look, true
}

func (v *Vision) store(key string, look CameraLook) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if len(v.cache) >= visionCacheMax {
		clear(v.cache)
	}
	v.cache[key] = cachedLook{look: look, at: time.Now()}
}

// save records the assessment with source = 'vision'; a failure is logged, not fatal.
func (v *Vision) save(ctx context.Context, look CameraLook) {
	if v.saver == nil || look.Assessment == nil {
		return
	}
	observedAt := look.CapturedAt
	if observedAt.IsZero() {
		observedAt = time.Now()
	}
	events := []model.CCTVEvent{{Type: visionEventType, Description: look.Assessment.Summary}}
	if look.Assessment.StandingWater {
		events = append(events, model.CCTVEvent{Type: standingWaterType, Description: "พบน้ำขังบนถนน"})
	}
	_, err := v.saver.InsertObservation(ctx, model.CCTVObservation{
		CameraID: look.Camera.Key, LocationName: truncateRunes(look.Camera.DisplayName(), maxLocationRunes),
		Lat: look.Camera.Lat, Lng: look.Camera.Lng, ObservedAt: observedAt,
		VehicleCount: look.Assessment.VehicleEstimate, CongestionLevel: look.Assessment.CongestionLevel,
		Events: events, Source: model.SourceVision,
	})
	if err != nil {
		v.log.Error("save vision observation", "camera", look.Camera.Key, "err", err)
	}
}

func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n])
}
