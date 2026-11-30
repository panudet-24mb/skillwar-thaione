package ai

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
)

// Intents the classifier may return (plan Step 16).
const (
	IntentGov     = "gov_service"
	IntentTraffic = "traffic"
	IntentFlood   = "flood"
	IntentForm    = "form"
	IntentGeneral = "general"
)

// Classification methods shown in the trace.
const (
	MethodKeyword  = "keyword"
	MethodModel    = "model"
	MethodFallback = "fallback"
)

var allIntents = []string{IntentGov, IntentTraffic, IntentFlood, IntentForm, IntentGeneral}

// Classification is step 1 of the orchestration.
type Classification struct {
	Intents []string `json:"intents"`
	Place   string   `json:"place"`
	Method  string   `json:"method"`
}

// Has reports whether the intent was found.
func (c Classification) Has(intent string) bool { return slices.Contains(c.Intents, intent) }

var intentKeywords = map[string][]string{
	IntentTraffic: trafficKeywords,
	IntentFlood:   {"น้ำท่วม", "ท่วม", "ระดับน้ำ", "น้ำขัง", "คลอง", "ฝนตก", "flood", "water level"},
	IntentForm:    {"แบบฟอร์ม", "ฟอร์ม", "คำร้อง", "มอบอำนาจ", "ยื่นเรื่อง", "กรอกเอกสาร", "ร่างเอกสาร", "form"},
	IntentGov: {"บัตรประชาชน", "บัตรประจำตัว", "ทะเบียน", "ใบขับขี่", "ใบอนุญาต", "หนังสือเดินทาง", "พาสปอร์ต", "passport",
		"ภาษี", "แจ้งเกิด", "แจ้งตาย", "ย้ายบ้าน", "สมรส", "หย่า", "ประกันสังคม", "สวัสดิการ", "เบี้ย", "ขออนุญาต",
		"ใบรับรอง", "ต่ออายุ", "หมดอายุ", "สำนักงานเขต", "อำเภอ", "ราชการ", "id card", "license"},
}

// placeFillers are removed from a traffic or flood question to leave the place name.
var placeFillers = strings.NewReplacer(
	"ตอนนี้", " ", "ขณะนี้", " ", "วันนี้", " ", "เมื่อกี้", " ", "รถติดมาก", " ", "รถติด", " ", "การจราจร", " ", "จราจร", " ",
	"ติดไหม", " ", "ติดมั้ย", " ", "ติดมั๊ย", " ", "หรือเปล่า", " ", "หรือยัง", " ", "เป็นยังไง", " ", "เป็นอย่างไร", " ",
	"ยังไง", " ", "อย่างไร", " ", "ไหม", " ", "มั้ย", " ", "มั๊ย", " ", "บ้าง", " ", "ครับ", " ", "ค่ะ", " ", "คะ", " ", "นะ", " ",
	"แถว", " ", "ย่าน", " ", "บริเวณ", " ", "น้ำท่วม", " ", "ท่วม", " ", "ระดับน้ำ", " ", "น้ำขัง", " ", "ฝนตก", " ",
	"คนเยอะ", " ", "แออัด", " ", "หนาแน่น", " ", "อุบัติเหตุ", " ", "กล้อง", " ", "cctv", " ", "traffic", " ", "flood", " ",
	"หนักมาก", " ", "มาก", " ", "อยู่", " ", "?", " ", "？", " ",
)

const maxPlaceRunes = 40

// KeywordClassify finds intents and a place by keyword. confident means the
// model call can be skipped: an intent was found, and a traffic or flood
// question also named a place.
func KeywordClassify(message string) (Classification, bool) {
	lower := strings.ToLower(message)
	c := Classification{Intents: []string{}, Method: MethodKeyword}
	for _, intent := range allIntents {
		for _, k := range intentKeywords[intent] {
			if strings.Contains(lower, k) {
				c.Intents = append(c.Intents, intent)
				break
			}
		}
	}
	if c.Has(IntentTraffic) || c.Has(IntentFlood) {
		c.Place = ExtractPlace(message)
	}
	needsPlace := c.Has(IntentTraffic) || c.Has(IntentFlood)
	return c, len(c.Intents) > 0 && (!needsPlace || c.Place != "")
}

// ExtractPlace strips question words from a traffic or flood question.
func ExtractPlace(message string) string {
	place := strings.Join(strings.Fields(placeFillers.Replace(strings.ToLower(message))), " ")
	return cleanPlace(place)
}

func cleanPlace(place string) string {
	place = strings.Trim(strings.TrimSpace(place), `"'.,`)
	if n := utf8.RuneCountInString(place); n < 2 || n > maxPlaceRunes {
		return ""
	}
	return place
}

// classifyPrompt is short on purpose: Ollama runs one request at a time.
const classifyPrompt = `จำแนกคำถาม ตอบ JSON เท่านั้น: {"intents":[...],"place":"..."}
intents เลือกได้หลายค่าจาก gov_service (บริการหรือเอกสารราชการ), traffic (การจราจร สภาพถนน), flood (น้ำท่วม ระดับน้ำ คลอง), form (กรอกแบบฟอร์ม ยื่นคำร้อง), general (อื่น ๆ)
place คือชื่อสถานที่สั้น ๆ ที่ถามถึง เช่น "อโศก" ถ้าไม่มีให้ตอบ ""`

func classifyMessages(message string) []Message {
	return []Message{{Role: "system", Content: classifyPrompt}, {Role: "user", Content: message}}
}

// ParseClassification reads the model's JSON. Unknown intents are dropped;
// no valid intent is an error so the caller falls back to keywords.
func ParseClassification(raw string) (Classification, error) {
	var out struct {
		Intents []string `json:"intents"`
		Place   string   `json:"place"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &out); err != nil {
		return Classification{}, errors.New("classifier did not return JSON")
	}
	c := Classification{Intents: []string{}, Method: MethodModel, Place: cleanPlace(out.Place)}
	for _, i := range out.Intents {
		i = strings.ToLower(strings.TrimSpace(i))
		if slices.Contains(allIntents, i) && !c.Has(i) {
			c.Intents = append(c.Intents, i)
		}
	}
	if len(c.Intents) == 0 {
		return Classification{}, errors.New("classifier returned no known intent")
	}
	return c, nil
}

// fallbackClassification keeps keyword intents, or searches the handbook as before.
func fallbackClassification(kw Classification) Classification {
	if len(kw.Intents) > 0 {
		kw.Method = MethodFallback
		return kw
	}
	return Classification{Intents: []string{IntentGov}, Method: MethodFallback}
}
