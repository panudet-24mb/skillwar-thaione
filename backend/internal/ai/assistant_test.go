package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"thaione/backend/internal/forms"
	"thaione/backend/internal/model"
)

// fakeOllama replays scripted NDJSON replies and records each request.
type fakeOllama struct {
	mu       sync.Mutex
	replies  []string
	requests []chatRequest
	status   int
}

func (f *fakeOllama) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req chatRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	f.mu.Lock()
	f.requests = append(f.requests, req)
	n := len(f.requests)
	f.mu.Unlock()
	if f.status != 0 {
		http.Error(w, `{"error":"model not found"}`, f.status)
		return
	}
	reply := `{"message":{"role":"assistant","content":"ok"},"done":true}`
	if n <= len(f.replies) {
		reply = f.replies[n-1]
	}
	_, _ = io.WriteString(w, reply)
}

func textReply(parts ...string) string {
	var b strings.Builder
	for _, p := range parts {
		chunk, _ := json.Marshal(chatChunk{Message: Message{Role: "assistant", Content: p}})
		b.Write(chunk)
		b.WriteString("\n")
	}
	b.WriteString(`{"message":{"role":"assistant","content":""},"done":true}` + "\n")
	return b.String()
}

type fakeKnowledge struct {
	entries []model.HandbookEntry
	obs     []model.CCTVObservation
}

func (k fakeKnowledge) SearchHandbook(context.Context, string, int, float64) ([]model.HandbookEntry, error) {
	return k.entries, nil
}
func (k fakeKnowledge) LatestObservations(context.Context) ([]model.CCTVObservation, error) {
	return k.obs, nil
}
func (k fakeKnowledge) ListForms(context.Context) ([]model.FormTemplate, error) {
	return withIDs(forms.Templates()), nil
}
func (k fakeKnowledge) GetFormByCode(_ context.Context, code string) (model.FormTemplate, error) {
	for _, t := range withIDs(forms.Templates()) {
		if t.Code == code {
			return t, nil
		}
	}
	return model.FormTemplate{}, model.ErrNotFound
}

func withIDs(ts []model.FormTemplate) []model.FormTemplate {
	for i := range ts {
		ts[i].ID = int64(i + 1)
	}
	return ts
}

type recorded struct {
	event string
	data  string
}

func run(t *testing.T, fake *fakeOllama, kb Knowledge, in Input) ([]recorded, Output, error) {
	t.Helper()
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)
	assistant := NewAssistant(NewOllama(srv.URL, "qwen3.5:9b", ""), kb, slog.New(slog.NewTextHandler(io.Discard, nil)))
	var events []recorded
	out, err := assistant.Run(context.Background(), in, func(event string, data any) error {
		b, _ := json.Marshal(data)
		events = append(events, recorded{event, string(b)})
		return nil
	})
	return events, out, err
}

func systemText(req chatRequest) string {
	var b strings.Builder
	for _, m := range req.Messages {
		if m.Role == "system" {
			b.WriteString(m.Content + "\n")
		}
	}
	return b.String()
}

var idCardEntry = model.HandbookEntry{ID: "h1", ProcedureName: "การขอมีบัตรประจำตัวประชาชนใหม่กรณีบัตรเดิมหมดอายุ", Agency: "กรมการปกครอง", Ministry: "กระทรวงมหาดไทย", Days: 1, Fee: 100, DocCount: 2, Criteria: "ยื่นภายใน 60 วัน"}

func TestRunGroundsAnswerInHandbookAndStreamsTokens(t *testing.T) {
	fake := &fakeOllama{replies: []string{textReply("ต่ออายุบัตร", "ได้ที่สำนักงานเขต")}}
	events, out, err := run(t, fake, fakeKnowledge{entries: []model.HandbookEntry{idCardEntry}}, Input{Message: "ต่ออายุบัตรประชาชนต้องใช้อะไรบ้าง"})
	if err != nil {
		t.Fatal(err)
	}
	if events[0].event != "sources" || !strings.Contains(events[0].data, `"id":"h1"`) {
		t.Fatalf("first event = %+v, want sources with h1", events[0])
	}
	if out.Answer != "ต่ออายุบัตรได้ที่สำนักงานเขต" || len(out.Sources) != 1 {
		t.Errorf("output = %+v", out)
	}
	sys := systemText(fake.requests[0])
	for _, want := range []string{"[S1] กระบวนงาน: การขอมีบัตรประจำตัวประชาชนใหม่กรณีบัตรเดิมหมดอายุ", "ค่าธรรมเนียม: 100 บาท", "ที่มา:", "1111"} {
		if !strings.Contains(sys, want) {
			t.Errorf("system prompt missing %q", want)
		}
	}
	if fake.requests[0].Think == nil || *fake.requests[0].Think {
		t.Error("thinking should be off for qwen3 models")
	}
	if len(fake.requests[0].Tools) != 3 {
		t.Errorf("tools sent = %d, want 3", len(fake.requests[0].Tools))
	}
}

func TestRunWithoutHandbookMatchTellsModelToSayUnsure(t *testing.T) {
	fake := &fakeOllama{replies: []string{textReply("ไม่แน่ใจ โปรดโทร 1111")}}
	events, out, err := run(t, fake, fakeKnowledge{}, Input{Message: "สูตรต้มยำกุ้ง"})
	if err != nil {
		t.Fatal(err)
	}
	if events[0].data != `{"sources":[]}` || len(out.Sources) != 0 {
		t.Errorf("sources = %s", events[0].data)
	}
	if !strings.Contains(systemText(fake.requests[0]), "ไม่พบข้อมูลที่เกี่ยวข้อง") {
		t.Error("system prompt does not say no handbook data was found")
	}
}

func TestRunAttachesCCTVOnlyForTrafficQuestions(t *testing.T) {
	obs := []model.CCTVObservation{{CameraID: "BKK-01", LocationName: "แยกศาลาแดง", ObservedAt: time.Date(2026, 11, 30, 3, 15, 0, 0, time.UTC), VehicleCount: 42, CongestionLevel: "high"}}
	fake := &fakeOllama{replies: []string{textReply("รถติดมาก"), textReply("สวัสดี")}}
	events, _, err := run(t, fake, fakeKnowledge{obs: obs}, Input{Message: "แยกศาลาแดงรถติดไหม"})
	if err != nil {
		t.Fatal(err)
	}
	if events[1].event != "cctv" || !strings.Contains(events[1].data, "BKK-01") {
		t.Fatalf("second event = %+v, want cctv", events[1])
	}
	if sys := systemText(fake.requests[0]); !strings.Contains(sys, "กล้อง BKK-01 จุด แยกศาลาแดง เวลา 2026-11-30 10:15") {
		t.Errorf("CCTV context missing camera and Bangkok time:\n%s", sys)
	}
	events, _, _ = run(t, fake, fakeKnowledge{obs: obs}, Input{Message: "สวัสดีครับ"})
	for _, e := range events {
		if e.event == "cctv" {
			t.Error("cctv attached to a non-traffic question")
		}
	}
}

func TestRunCreatesFormDraftThroughToolCall(t *testing.T) {
	call := `{"message":{"role":"assistant","content":"","tool_calls":[{"function":{"name":"create_form_draft","arguments":{"code":"general_petition","data":{"subject":"ขอคัดสำเนา","id_card":1103701234567,"bogus":"x"}}}}]},"done":true}` + "\n"
	fake := &fakeOllama{replies: []string{call, textReply("สร้างร่างแล้ว กรุณาตรวจและกดยืนยัน")}}
	user := &model.User{ID: 9, Name: "สมชาย", Phone: "0812345678"}
	events, out, err := run(t, fake, fakeKnowledge{}, Input{Message: "อยากยื่นคำร้องทั่วไป", User: user})
	if err != nil {
		t.Fatal(err)
	}
	var draft model.FormDraft
	for _, e := range events {
		if e.event == "form_draft" {
			_ = json.Unmarshal([]byte(e.data), &draft)
		}
	}
	if draft.TemplateID != 2 || draft.Data["applicant_name"] != "สมชาย" || draft.Data["phone"] != "0812345678" || draft.Data["id_card"] != "1103701234567" {
		t.Fatalf("draft = %+v", draft)
	}
	if _, ok := draft.Data["bogus"]; ok || len(draft.MissingFields) == 0 {
		t.Errorf("draft kept unknown key or has no missing fields: %+v", draft)
	}
	if len(fake.requests) != 2 {
		t.Fatalf("model calls = %d, want 2", len(fake.requests))
	}
	last := fake.requests[1].Messages[len(fake.requests[1].Messages)-1]
	if last.Role != "tool" || !strings.Contains(last.Content, "ยังขาดช่อง") {
		t.Errorf("tool result message = %+v", last)
	}
	if out.Answer != "สร้างร่างแล้ว กรุณาตรวจและกดยืนยัน" {
		t.Errorf("answer = %q", out.Answer)
	}
}

func TestRunReturnsModelErrors(t *testing.T) {
	_, _, err := run(t, &fakeOllama{status: http.StatusNotFound}, fakeKnowledge{}, Input{Message: "สวัสดี"})
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("err = %v, want the Ollama 404", err)
	}
}

func TestOllamaCheckReportsMissingModel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"models":[{"name":"qwen2.5:7b"}]}`)
	}))
	defer srv.Close()
	if err := NewOllama(srv.URL, "qwen2.5:7b", "").Check(context.Background()); err != nil {
		t.Errorf("installed model: %v", err)
	}
	if err := NewOllama(srv.URL, "qwen3.5:9b", "").Check(context.Background()); err == nil || !strings.Contains(err.Error(), "not installed") {
		t.Errorf("missing model err = %v", err)
	}
}

func TestSearchQueryMapsEverydayTerms(t *testing.T) {
	if got := SearchQuery("ต่ออายุบัตรประชาชนต้องใช้อะไรบ้างครับ"); got != "บัตรประจำตัวประชาชน หมดอายุ" {
		t.Errorf("SearchQuery = %q", got)
	}
	if got := SearchQuery("ทำใบขับขี่ยังไง"); !strings.Contains(got, "ใบอนุญาตขับรถ") {
		t.Errorf("SearchQuery = %q", got)
	}
}

func TestTidyDraftStripsCopiedLabels(t *testing.T) {
	tpl, _ := fakeKnowledge{}.GetFormByCode(context.Background(), forms.CodeGeneralPetition)
	got := tidyDraft(tpl, model.FormData{
		"id_card": "เลขบัตร: 1-1037-01234-56-7", "date": "วันที่: 2026-11-30", "addressee": "เรียน ผู้อำนวยการเขตบางรัก",
		"subject": "เรื่อง: ขอคัดสำเนาทะเบียนบ้าน", "address": "1 ถนนสีลม",
	})
	want := model.FormData{"id_card": "1103701234567", "date": "2026-11-30", "addressee": "ผู้อำนวยการเขตบางรัก", "subject": "ขอคัดสำเนาทะเบียนบ้าน", "address": "1 ถนนสีลม"}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
}
