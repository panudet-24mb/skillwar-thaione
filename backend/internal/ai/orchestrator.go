package ai

import (
	"context"
	"fmt"
	"strings"
	"time"

	"thaione/backend/internal/model"
)

// Orchestration steps and statuses sent in `trace` events.
const (
	stepClassify = "classify"
	stepRetrieve = "retrieve"
	stepGenerate = "generate"

	statusStart = "start"
	statusDone  = "done"
	statusError = "error"

	classifyTimeout    = 20 * time.Second
	classifyNumPredict = 60
	cctvToolsTTL       = 10 * time.Minute
	cctvToolTimeout    = 4 * time.Second
	maxToolContent     = 3000
)

// TraceEvent is the data of one `trace` SSE event.
type TraceEvent struct {
	Step   string         `json:"step"`
	Status string         `json:"status"`
	Detail string         `json:"detail"`
	MS     *int64         `json:"ms,omitempty"`
	Data   map[string]any `json:"data,omitempty"`
}

// tracer emits trace events and keeps the first emit error (the client left).
type tracer struct {
	emit Emitter
	err  error
}

type span struct {
	t     *tracer
	step  string
	began time.Time
}

func (t *tracer) send(e TraceEvent) {
	if t.err == nil {
		t.err = t.emit("trace", e)
	}
}

func (t *tracer) start(step, detail string, data map[string]any) span {
	t.send(TraceEvent{Step: step, Status: statusStart, Detail: detail, Data: data})
	return span{t: t, step: step, began: time.Now()}
}

func (t *tracer) instant(step, status, detail string, data map[string]any) {
	ms := int64(0)
	t.send(TraceEvent{Step: step, Status: status, Detail: detail, MS: &ms, Data: data})
}

func (s span) end(status, detail string, data map[string]any) {
	ms := time.Since(s.began).Milliseconds()
	s.t.send(TraceEvent{Step: s.step, Status: status, Detail: detail, MS: &ms, Data: data})
}

func (s span) done(detail string, data map[string]any) { s.end(statusDone, detail, data) }
func (s span) fail(detail string, data map[string]any) { s.end(statusError, detail, data) }

// Run answers one turn in three visible steps (plan Step 16):
// classify, retrieve per intent, then generate with tools.
// Events: trace*, sources, cctv (traffic), flood (flood), token*, form_draft*.
// The caller sends done or error.
func (a *Assistant) Run(ctx context.Context, in Input, emit Emitter) (Output, error) {
	tr := &tracer{emit: emit}
	c := a.classify(ctx, in.Message, tr)
	r := a.retrieve(ctx, c, in.Message, tr)
	if tr.err != nil {
		return Output{}, tr.err
	}
	sources := r.Sources()
	if err := a.emitRetrieved(c, r, emit); err != nil {
		return Output{Sources: sources}, err
	}
	answer, err := a.generate(ctx, in, c, r, tr, emit)
	return Output{Answer: answer, Sources: sources}, err
}

func (a *Assistant) emitRetrieved(c Classification, r Retrieved, emit Emitter) error {
	if err := emit("sources", map[string]any{"sources": r.Sources()}); err != nil {
		return err
	}
	if c.Has(IntentTraffic) {
		if err := emit("cctv", map[string]any{"observations": r.Observations, "cameras": r.CameraViews()}); err != nil {
			return err
		}
	}
	if c.Has(IntentFlood) {
		if err := emit("flood", map[string]any{"stations": r.Flood}); err != nil {
			return err
		}
	}
	return nil
}

// classify skips the model when keywords already give a confident answer.
func (a *Assistant) classify(ctx context.Context, msg string, tr *tracer) Classification {
	sp := tr.start(stepClassify, "จำแนกเจตนาของคำถาม", nil)
	kw, confident := KeywordClassify(msg)
	if confident {
		sp.done(classifyDetail(kw), classifyData(kw, nil))
		return kw
	}
	cctx, cancel := context.WithTimeout(ctx, classifyTimeout)
	defer cancel()
	began := time.Now()
	raw, err := a.llm.ChatJSON(cctx, classifyMessages(msg), classifyNumPredict)
	modelMS := time.Since(began).Milliseconds()
	if err == nil {
		var c Classification
		if c, err = ParseClassification(raw); err == nil {
			if c.Place == "" {
				c.Place = kw.Place
			}
			a.log.Info("classify", "method", c.Method, "intents", c.Intents, "place", c.Place, "model_ms", modelMS)
			sp.done(classifyDetail(c), classifyData(c, map[string]any{"model_ms": modelMS}))
			return c
		}
	}
	a.log.Warn("classify fell back to keywords", "err", err, "model_ms", modelMS)
	fb := fallbackClassification(kw)
	sp.done(classifyDetail(fb), classifyData(fb, map[string]any{"model_ms": modelMS, "error": err.Error()}))
	return fb
}

func classifyDetail(c Classification) string {
	place := c.Place
	if place == "" {
		place = "-"
	}
	return fmt.Sprintf("intents=%s place=%s (%s)", strings.Join(c.Intents, ","), place, c.Method)
}

func classifyData(c Classification, extra map[string]any) map[string]any {
	data := map[string]any{"intents": c.Intents, "place": c.Place, "method": c.Method}
	for k, v := range extra {
		data[k] = v
	}
	return data
}

// generate runs step 3: the grounded prompt plus form tools, and the cctv-ai
// tools unless the turn is only about a government service (fewer tools, faster answer).
func (a *Assistant) generate(ctx context.Context, in Input, c Classification, r Retrieved, tr *tracer, emit Emitter) (string, error) {
	tools := Tools()
	if c.Has(IntentTraffic) || c.Has(IntentFlood) || c.Has(IntentGeneral) {
		tools = append(tools, a.loadCCTVTools(ctx)...)
	}
	sp := tr.start(stepGenerate, fmt.Sprintf("สร้างคำตอบ พร้อม %d tools", len(tools)), map[string]any{"tools": len(tools)})
	if tr.err != nil {
		return "", tr.err
	}
	stats := &generateStats{began: time.Now()}
	answer, err := a.converse(ctx, a.buildMessages(in, r), tools, in.User, emit, stats)
	data := map[string]any{"first_token_ms": stats.firstTokenMS, "tool_calls": stats.toolCalls, "chars": len([]rune(answer))}
	if err != nil {
		sp.fail("โมเดลตอบไม่สำเร็จ", data)
		return answer, err
	}
	sp.done(fmt.Sprintf("ตอบแล้ว %d ตัวอักษร, tool calls %d %s", len([]rune(answer)), len(stats.toolCalls), strings.Join(stats.toolCalls, ",")), data)
	return answer, tr.err
}

type generateStats struct {
	began        time.Time
	firstTokenMS int64
	toolCalls    []string
}

func (a *Assistant) buildMessages(in Input, r Retrieved) []Message {
	messages := []Message{
		{Role: "system", Content: SystemPrompt},
		{Role: "system", Content: ProfileContext(in.User)},
	}
	if r.HandbookUsed {
		messages = append(messages, Message{Role: "system", Content: HandbookContext(r.Handbook)})
	}
	if r.TrafficAsked {
		messages = append(messages, Message{Role: "system", Content: TrafficContext(r, a.loc)})
	}
	if r.FloodRequested {
		messages = append(messages, Message{Role: "system", Content: FloodContext(r, a.loc)})
	}
	if len(r.Forms) > 0 {
		messages = append(messages, Message{Role: "system", Content: FormsContext(r.Forms)})
	}
	for _, h := range in.History {
		messages = append(messages, Message{Role: h.Role, Content: h.Content})
	}
	return append(messages, Message{Role: "user", Content: in.Message})
}

// converse runs the model, executing tool calls until it answers in text.
func (a *Assistant) converse(ctx context.Context, messages []Message, tools []Tool, user *model.User, emit Emitter, stats *generateStats) (string, error) {
	var answer string
	onToken := func(text string) error {
		if answer == "" {
			stats.firstTokenMS = time.Since(stats.began).Milliseconds()
		}
		answer += text
		return emit("token", map[string]string{"text": text})
	}
	for round := 0; round < maxToolRounds; round++ {
		reply, err := a.llm.Chat(ctx, messages, tools, onToken)
		if err != nil {
			return answer, fmt.Errorf("assistant model call: %w", err)
		}
		if len(reply.ToolCalls) == 0 {
			return answer, nil
		}
		messages = append(messages, Message{Role: "assistant", Content: reply.Content, ToolCalls: reply.ToolCalls})
		for _, call := range reply.ToolCalls {
			stats.toolCalls = append(stats.toolCalls, call.Function.Name)
			result := a.runTool(ctx, call, user, emit)
			messages = append(messages, Message{Role: "tool", ToolName: call.Function.Name, Content: result})
		}
	}
	return answer, nil
}

// loadCCTVTools fetches cctv-ai's tool definitions, cached; none when it is down.
func (a *Assistant) loadCCTVTools(ctx context.Context) []Tool {
	if a.cctv == nil {
		return nil
	}
	a.toolsMu.Lock()
	defer a.toolsMu.Unlock()
	if a.cctvTools != nil && time.Since(a.toolsAt) < cctvToolsTTL {
		return a.cctvTools
	}
	tctx, cancel := context.WithTimeout(ctx, cctvToolTimeout)
	defer cancel()
	defs, err := a.cctv.Tools(tctx)
	if err != nil {
		a.log.Warn("cctv-ai tools unavailable", "err", err)
		return nil
	}
	tools := make([]Tool, 0, len(defs))
	for _, d := range defs {
		tools = append(tools, Tool{Type: "function", Function: ToolFunction{Name: d.Name, Description: d.Description, Parameters: d.Parameters}})
	}
	a.cctvTools, a.toolsAt = tools, time.Now()
	return tools
}

func (a *Assistant) isCCTVTool(name string) bool {
	a.toolsMu.Lock()
	defer a.toolsMu.Unlock()
	for _, t := range a.cctvTools {
		if t.Function.Name == name {
			return true
		}
	}
	return false
}

// toolCCTV proxies a follow-up tool call to cctv-ai; a returned frame is assessed
// by the vision model so the answer model reads the result as text.
func (a *Assistant) toolCCTV(ctx context.Context, call ToolCall) string {
	// A camera already assessed in the last minutes is answered from the vision cache.
	if key := stringArg(call.Function.Arguments, "key"); call.Function.Name == "get_camera_context" && key != "" && a.vision != nil {
		if look, err := a.vision.Look(ctx, key); err == nil && look.Assessment != nil {
			return "ผลวิเคราะห์ภาพกล้องสด:\n" + cameraLine(look, a.loc)
		}
	}
	res, err := a.cctv.CallTool(ctx, call.Function.Name, call.Function.Arguments, 1, 512)
	if err != nil {
		a.log.Warn("cctv-ai tool call", "tool", call.Function.Name, "err", err)
		return "เรียก " + call.Function.Name + " ไม่สำเร็จ: กล้องสดหรือข้อมูลระดับน้ำใช้งานไม่ได้ตอนนี้"
	}
	content := truncateRunes(res.Content, maxToolContent)
	if len(res.Images) > 0 && a.vision != nil {
		img := res.Images[0]
		if as, err := a.vision.Assess(ctx, img.Base64(), img.CameraKey); err == nil {
			content += fmt.Sprintf("\nผลวิเคราะห์ภาพกล้อง %s (ถ่ายเมื่อ %s): ความหนาแน่น %s รถประมาณ %d คัน น้ำขัง %s สรุป: %s",
				img.CameraKey, img.CapturedAt, congestionThai(as.CongestionLevel), as.VehicleEstimate, yesNo(as.StandingWater), as.Summary)
		}
	}
	return content
}

func yesNo(b bool) string {
	if b {
		return "มี"
	}
	return "ไม่มี"
}
