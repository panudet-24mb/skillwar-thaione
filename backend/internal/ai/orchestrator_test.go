package ai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"thaione/backend/internal/cctvai"
	"thaione/backend/internal/model"
)

// scriptedLLM answers ChatJSON from classify and vision scripts and Chat with fixed text.
type scriptedLLM struct {
	mu          sync.Mutex
	classify    string
	classifyErr error
	vision      string
	answer      string
	jsonCalls   []([]Message)
	chatCalls   [][]Message
	chatTools   [][]Tool
}

func (s *scriptedLLM) ChatJSON(_ context.Context, msgs []Message, _ int) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jsonCalls = append(s.jsonCalls, msgs)
	if len(msgs[len(msgs)-1].Images) > 0 {
		return s.vision, nil
	}
	return s.classify, s.classifyErr
}

func (s *scriptedLLM) Chat(_ context.Context, msgs []Message, tools []Tool, onToken func(string) error) (Message, error) {
	s.mu.Lock()
	s.chatCalls = append(s.chatCalls, msgs)
	s.chatTools = append(s.chatTools, tools)
	s.mu.Unlock()
	if err := onToken(s.answer); err != nil {
		return Message{}, err
	}
	return Message{Role: "assistant", Content: s.answer}, nil
}

// fakeCCTV stands in for cctv-ai with the shapes the real client returns.
type fakeCCTV struct {
	down     bool
	cameras  []cctvai.Camera
	flood    []cctvai.FloodStation
	searches []string
	contexts []string
}

var errDown = errors.New("cctv-ai unavailable: connection refused")

var asokCamera = cctvai.Camera{Key: "bmatraffic:1787", NameTH: "TF-RW-03 อโศก-เพชร", Location: "อโศก-เพชร", Lat: 13.74904, Lng: 100.56352}

func ptr(f float64) *float64 { return &f }

func (f *fakeCCTV) SearchCameras(_ context.Context, q string, limit int) ([]cctvai.Camera, error) {
	f.searches = append(f.searches, q)
	if f.down {
		return nil, errDown
	}
	if len(f.cameras) > limit {
		return f.cameras[:limit], nil
	}
	return f.cameras, nil
}

func (f *fakeCCTV) CameraContext(_ context.Context, key string) (cctvai.CameraContext, error) {
	f.contexts = append(f.contexts, key)
	if f.down {
		return cctvai.CameraContext{}, errDown
	}
	cam := asokCamera
	for _, c := range f.cameras {
		if c.Key == key {
			cam = c
		}
	}
	return cctvai.CameraContext{
		Camera: cam, CapturedAt: time.Date(2026, 11, 30, 6, 5, 0, 0, time.UTC),
		Image:    &cctvai.Image{CameraKey: key, CapturedAt: "2026-11-30T06:05:00Z", DataURL: "data:image/jpeg;base64,QUJD"},
		Stations: []cctvai.Station{{Code: "WL.SSB.03", NameTH: "จุดวัดคลองแสนแสบ ช่วงอโศก", LevelM: ptr(-0.21), WarningM: ptr(0), CriticalM: ptr(0.15)}},
	}, nil
}

func (f *fakeCCTV) NearbyStations(context.Context, float64, float64, float64, int) ([]cctvai.Station, error) {
	if f.down {
		return nil, errDown
	}
	return []cctvai.Station{{Code: "WL.SSB.03", NameTH: "จุดวัดคลองแสนแสบ ช่วงอโศก", LevelM: ptr(-0.21), WarningM: ptr(0), CriticalM: ptr(0.15)}}, nil
}

func (f *fakeCCTV) FloodWatch(context.Context) ([]cctvai.FloodStation, error) {
	if f.down {
		return nil, errDown
	}
	return f.flood, nil
}

func (f *fakeCCTV) Tools(context.Context) ([]cctvai.ToolDef, error) {
	if f.down {
		return nil, errDown
	}
	return []cctvai.ToolDef{{Name: "search_cameras", Description: "find cameras", Parameters: map[string]any{"type": "object"}}}, nil
}

func (f *fakeCCTV) CallTool(context.Context, string, map[string]any, int, int) (cctvai.ToolResult, error) {
	return cctvai.ToolResult{Content: `{"count":0}`}, nil
}

type savedObs struct {
	mu   sync.Mutex
	rows []model.CCTVObservation
}

func (s *savedObs) InsertObservation(_ context.Context, o model.CCTVObservation) (model.CCTVObservation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rows = append(s.rows, o)
	return o, nil
}

// countingKnowledge records which sources were read.
type countingKnowledge struct {
	fakeKnowledge
	handbook, observations, forms int
}

func (k *countingKnowledge) SearchHandbook(ctx context.Context, q string, l int, m float64) ([]model.HandbookEntry, error) {
	k.handbook++
	return k.fakeKnowledge.SearchHandbook(ctx, q, l, m)
}
func (k *countingKnowledge) LatestObservations(ctx context.Context) ([]model.CCTVObservation, error) {
	k.observations++
	return k.fakeKnowledge.LatestObservations(ctx)
}
func (k *countingKnowledge) ListForms(ctx context.Context) ([]model.FormTemplate, error) {
	k.forms++
	return k.fakeKnowledge.ListForms(ctx)
}

const visionJSON = `{"congestion_level":"high","vehicle_estimate":34,"standing_water":false,"summary":"รถหนาแน่น เคลื่อนตัวช้า"}`

func quietLog() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func newOrchestrator(llm *scriptedLLM, kb Knowledge, cctv *fakeCCTV, saver *savedObs) *Assistant {
	a := NewAssistant(llm, kb, quietLog())
	if cctv != nil {
		a.WithCCTV(cctv, NewVision(llm, cctv, saver, quietLog()))
	}
	return a
}

func collect(t *testing.T, a *Assistant, msg string) ([]recorded, Output) {
	t.Helper()
	var events []recorded
	out, err := a.Run(context.Background(), Input{Message: msg}, func(event string, data any) error {
		b, _ := json.Marshal(data)
		events = append(events, recorded{event, string(b)})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return events, out
}

func traces(t *testing.T, events []recorded) []TraceEvent {
	t.Helper()
	var out []TraceEvent
	for _, e := range events {
		if e.event == "trace" {
			var tr TraceEvent
			if err := json.Unmarshal([]byte(e.data), &tr); err != nil {
				t.Fatal(err)
			}
			out = append(out, tr)
		}
	}
	return out
}

func TestParseClassificationAcceptsValidJSON(t *testing.T) {
	c, err := ParseClassification(`{"intents":["traffic","bogus","flood","traffic"],"place":"อโศก"}`)
	if err != nil || strings.Join(c.Intents, ",") != "traffic,flood" || c.Place != "อโศก" || c.Method != MethodModel {
		t.Fatalf("classification = %+v err=%v", c, err)
	}
	for _, bad := range []string{`not json`, `{"intents":["weather"]}`, `{"intents":[]}`} {
		if _, err := ParseClassification(bad); err == nil {
			t.Errorf("ParseClassification(%q) accepted", bad)
		}
	}
}

func TestKeywordClassifyExtractsPlace(t *testing.T) {
	c, confident := KeywordClassify("ตอนนี้อโศกรถติดไหม")
	if !confident || !c.Has(IntentTraffic) || c.Place != "อโศก" {
		t.Errorf("traffic = %+v confident=%v", c, confident)
	}
	c, confident = KeywordClassify("บัตรประชาชนหมดอายุ ต้องทำยังไง")
	if !confident || !c.Has(IntentGov) || c.Has(IntentTraffic) {
		t.Errorf("gov = %+v confident=%v", c, confident)
	}
	if _, confident = KeywordClassify("รถติดไหม"); confident {
		t.Error("traffic question without a place must ask the model")
	}
}

func TestClassifyUsesModelJSONWhenKeywordsAreNotConfident(t *testing.T) {
	llm := &scriptedLLM{classify: `{"intents":["flood"],"place":"สีลม"}`, answer: "ok"}
	events, _ := collect(t, newOrchestrator(llm, &countingKnowledge{}, &fakeCCTV{}, &savedObs{}), "สีลมเป็นไงบ้าง")
	first := traces(t, events)[1]
	if first.Step != stepClassify || first.Status != statusDone || first.Detail != "intents=flood place=สีลม (model)" {
		t.Errorf("classify trace = %+v", first)
	}
	if len(llm.jsonCalls) != 1 {
		t.Errorf("classify model calls = %d, want 1", len(llm.jsonCalls))
	}
}

func TestClassifyFallsBackToKeywordsOnMalformedJSON(t *testing.T) {
	llm := &scriptedLLM{classify: `traffic at asok`, answer: "ok"}
	kb := &countingKnowledge{}
	events, _ := collect(t, newOrchestrator(llm, kb, &fakeCCTV{}, &savedObs{}), "รถติดไหม")
	done := traces(t, events)[1]
	if done.Detail != "intents=traffic place=- (fallback)" || done.Data["error"] == nil {
		t.Errorf("fallback trace = %+v", done)
	}
	llm = &scriptedLLM{classifyErr: errors.New("ollama down"), answer: "ok"}
	kb = &countingKnowledge{}
	events, _ = collect(t, newOrchestrator(llm, kb, nil, nil), "สวัสดี")
	if done = traces(t, events)[1]; done.Detail != "intents=gov_service place=- (fallback)" || kb.handbook != 1 {
		t.Errorf("no-keyword fallback = %+v handbook=%d", done, kb.handbook)
	}
}

func TestRetrievePicksSourcesByIntent(t *testing.T) {
	cases := []struct {
		msg                          string
		handbook, obs, forms, floods int
	}{
		{"บัตรประชาชนหมดอายุ ต้องทำยังไง", 1, 0, 0, 0},
		{"ตอนนี้อโศกรถติดไหม", 0, 1, 0, 0},
		{"คลองแสนแสบน้ำท่วมไหม", 0, 0, 0, 1},
		{"อยากกรอกแบบฟอร์มมอบอำนาจ", 0, 0, 1, 0},
	}
	for _, tc := range cases {
		kb := &countingKnowledge{}
		cctv := &fakeCCTV{cameras: []cctvai.Camera{asokCamera}}
		events, _ := collect(t, newOrchestrator(&scriptedLLM{vision: visionJSON, answer: "ok"}, kb, cctv, &savedObs{}), tc.msg)
		_, hasFlood := findEvent(events, "flood")
		if kb.handbook != tc.handbook || kb.observations != tc.obs || kb.forms != tc.forms || boolInt(hasFlood) != tc.floods {
			t.Errorf("%s: handbook=%d obs=%d forms=%d flood=%v", tc.msg, kb.handbook, kb.observations, kb.forms, hasFlood)
		}
	}
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func TestRunTracesAllThreeStepsAndAssessesLiveCameras(t *testing.T) {
	llm := &scriptedLLM{vision: visionJSON, answer: "ตอนนี้อโศกรถติดครับ"}
	cctv := &fakeCCTV{cameras: []cctvai.Camera{asokCamera, {Key: "bmatraffic:1817", NameTH: "ท่าเรืออโศก"}, {Key: "x:3"}}}
	saver := &savedObs{}
	events, out := collect(t, newOrchestrator(llm, &countingKnowledge{}, cctv, saver), "ตอนนี้อโศกรถติดไหม")

	steps := map[string]bool{}
	for _, tr := range traces(t, events) {
		if tr.Status == statusDone {
			steps[tr.Step] = true
			if tr.MS == nil {
				t.Errorf("done trace without ms: %+v", tr)
			}
		}
	}
	if !steps[stepClassify] || !steps[stepRetrieve] || !steps[stepGenerate] {
		t.Fatalf("done steps = %v, want classify, retrieve, generate", steps)
	}
	var order []string
	for _, e := range events {
		if e.event != "trace" && (len(order) == 0 || order[len(order)-1] != e.event) {
			order = append(order, e.event)
		}
	}
	if strings.Join(order, ",") != "sources,cctv,token" {
		t.Errorf("event order = %v", order)
	}
	cctvEvent, _ := findEvent(events, "cctv")
	var payload struct {
		Cameras []CameraView `json:"cameras"`
	}
	_ = json.Unmarshal([]byte(cctvEvent.data), &payload)
	if len(payload.Cameras) != 2 || payload.Cameras[0].Assessment == nil || payload.Cameras[0].Assessment.CongestionLevel != "high" ||
		payload.Cameras[0].FrameURL != "/api/v1/cctv/frames/bmatraffic:1787" {
		t.Fatalf("cameras = %+v", payload.Cameras)
	}
	if len(saver.rows) != 2 || saver.rows[0].Source != model.SourceVision || saver.rows[0].VehicleCount != 34 || saver.rows[0].CameraID != "bmatraffic:1787" {
		t.Errorf("vision observations saved = %+v", saver.rows)
	}
	sys := systemText(chatRequest{Messages: llm.chatCalls[0]})
	if !strings.Contains(sys, "ผลวิเคราะห์ภาพกล้องสด") || !strings.Contains(sys, "รถหนาแน่น เคลื่อนตัวช้า") || strings.Contains(sys, "ไม่พบข้อมูลที่เกี่ยวข้องกับคำถามนี้ในคู่มือ") {
		t.Errorf("generate prompt:\n%s", sys)
	}
	if len(llm.chatTools[0]) != 4 {
		t.Errorf("tools = %d, want 3 form tools and 1 cctv-ai tool", len(llm.chatTools[0]))
	}
	if out.Answer != "ตอนนี้อโศกรถติดครับ" {
		t.Errorf("answer = %q", out.Answer)
	}
}

func TestRunDegradesToDBObservationsWhenCCTVIsDown(t *testing.T) {
	obs := []model.CCTVObservation{{CameraID: "BKK-09", LocationName: "แยกอโศก", ObservedAt: time.Now(), VehicleCount: 50, CongestionLevel: "severe", Source: model.SourceIngest}}
	llm := &scriptedLLM{answer: "กล้องสดใช้ไม่ได้"}
	events, _ := collect(t, newOrchestrator(llm, &countingKnowledge{fakeKnowledge: fakeKnowledge{obs: obs}}, &fakeCCTV{down: true}, &savedObs{}), "ตอนนี้อโศกรถติดไหม")
	var failed bool
	for _, tr := range traces(t, events) {
		failed = failed || (tr.Step == stepRetrieve && tr.Status == statusError)
	}
	cctvEvent, _ := findEvent(events, "cctv")
	if !failed || !strings.Contains(cctvEvent.data, "BKK-09") {
		t.Errorf("degraded run: retrieve error trace=%v cctv=%s", failed, cctvEvent.data)
	}
	if sys := systemText(chatRequest{Messages: llm.chatCalls[0]}); !strings.Contains(sys, "กล้องสด (cctv-ai) ใช้งานไม่ได้") {
		t.Errorf("prompt does not tell the model live cameras are down:\n%s", sys)
	}
}

func TestRunEmitsFloodStations(t *testing.T) {
	flood := []cctvai.FloodStation{{Station: cctvai.Station{Code: "WL.PLK.01", NameTH: "คลองพิทยาลงกรณ์", LevelM: ptr(1.49), WarningM: ptr(1.2), CriticalM: ptr(1.4), MeasuredAt: "2026-11-30T06:10:00Z"}, FloodLevel: "critical"}}
	events, _ := collect(t, newOrchestrator(&scriptedLLM{answer: "ok"}, &countingKnowledge{}, &fakeCCTV{cameras: []cctvai.Camera{asokCamera}, flood: flood}, &savedObs{}), "คลองแสนแสบน้ำท่วมไหม")
	floodEvent, ok := findEvent(events, "flood")
	var payload struct {
		Stations []FloodView `json:"stations"`
	}
	_ = json.Unmarshal([]byte(floodEvent.data), &payload)
	if !ok || len(payload.Stations) != 2 || payload.Stations[0].FloodLevel != "normal" || payload.Stations[1].FloodLevel != "critical" {
		t.Errorf("flood event = %s", floodEvent.data)
	}
}

func TestParseAssessmentNormalisesLevels(t *testing.T) {
	a, err := ParseAssessment(`{"congestion_level":"Heavy","vehicle_estimate":-3,"standing_water":true,"summary":""}`)
	if err != nil || a.CongestionLevel != "high" || a.VehicleEstimate != 0 || !a.StandingWater || a.Summary == "" {
		t.Errorf("assessment = %+v err=%v", a, err)
	}
	if _, err := ParseAssessment(`{"congestion_level":"purple"}`); err == nil {
		t.Error("unknown level accepted")
	}
}

func TestVisionReusesTheAssessmentOfTheSameFrame(t *testing.T) {
	llm := &scriptedLLM{vision: visionJSON}
	saver := &savedObs{}
	v := NewVision(llm, &fakeCCTV{cameras: []cctvai.Camera{asokCamera}}, saver, quietLog())
	for range 2 {
		look, err := v.Look(context.Background(), asokCamera.Key)
		if err != nil || look.Assessment == nil || look.Assessment.VehicleEstimate != 34 {
			t.Fatalf("look = %+v err=%v", look, err)
		}
	}
	if len(llm.jsonCalls) != 1 || len(saver.rows) != 1 {
		t.Errorf("vision calls = %d saved = %d, want 1 and 1", len(llm.jsonCalls), len(saver.rows))
	}
	if img := llm.jsonCalls[0][1].Images; len(img) != 1 || img[0] != "QUJD" {
		t.Errorf("image sent to the model = %v, want base64 without the data: prefix", img)
	}
}

func TestGovOnlyTurnsOfferOnlyFormTools(t *testing.T) {
	llm := &scriptedLLM{answer: "ok"}
	collect(t, newOrchestrator(llm, &countingKnowledge{}, &fakeCCTV{}, &savedObs{}), "บัตรประชาชนหมดอายุ ต้องทำยังไง")
	if len(llm.chatTools[0]) != 3 {
		t.Errorf("gov turn tools = %d, want the 3 form tools", len(llm.chatTools[0]))
	}
}
