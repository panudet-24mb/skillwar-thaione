package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"thaione/backend/internal/auth"
	"thaione/backend/internal/forms"
	"thaione/backend/internal/model"
)

// Tools returns the form tools offered to the model (FR3.5).
func Tools() []Tool {
	codeParam := map[string]any{"type": "string", "description": "รหัสแบบฟอร์ม เช่น power_of_attorney หรือ general_petition"}
	dataHelp := "ค่าของแต่ละช่อง โดยใช้ key ของช่องจาก get_form " + formKeyHelp()
	return []Tool{
		{Type: "function", Function: ToolFunction{
			Name: "list_forms", Description: "ดูรายการแบบฟอร์มราชการที่ ThaiOne กรอกให้ได้",
			Parameters: map[string]any{"type": "object", "properties": map[string]any{}},
		}},
		{Type: "function", Function: ToolFunction{
			Name: "get_form", Description: "ดูช่องที่ต้องกรอกของแบบฟอร์ม เพื่อถามผู้ใช้ทีละช่อง",
			Parameters: map[string]any{"type": "object", "required": []string{"code"}, "properties": map[string]any{"code": codeParam}},
		}},
		{Type: "function", Function: ToolFunction{
			Name: "create_form_draft", Description: "สร้างร่างแบบฟอร์มจากข้อมูลที่ผู้ใช้ให้มา ระบบจะแสดงให้ผู้ใช้ตรวจและกดยืนยันเอง",
			Parameters: map[string]any{"type": "object", "required": []string{"code", "data"}, "properties": map[string]any{
				"code": codeParam,
				"data": map[string]any{"type": "object", "description": dataHelp, "additionalProperties": map[string]any{"type": "string"}},
			}},
		}},
	}
}

// formKeyHelp lists each template's keys with labels so the model maps answers correctly.
func formKeyHelp() string {
	var b strings.Builder
	for _, t := range forms.Templates() {
		fmt.Fprintf(&b, "| %s:", t.Code)
		for _, f := range t.Fields {
			fmt.Fprintf(&b, " %s=%s", f.Key, f.Label)
		}
		b.WriteString(" ")
	}
	return b.String()
}

func (a *Assistant) runTool(ctx context.Context, call ToolCall, user *model.User, emit Emitter) string {
	args := call.Function.Arguments
	switch call.Function.Name {
	case "list_forms":
		return a.toolListForms(ctx)
	case "get_form":
		return a.toolGetForm(ctx, stringArg(args, "code"))
	case "create_form_draft":
		return a.toolCreateDraft(ctx, stringArg(args, "code"), mapArg(args, "data"), user, emit)
	}
	if a.cctv != nil && a.isCCTVTool(call.Function.Name) {
		return a.toolCCTV(ctx, call)
	}
	return fmt.Sprintf("ไม่รู้จัก tool %q", call.Function.Name)
}

func (a *Assistant) toolListForms(ctx context.Context) string {
	templates, err := a.kb.ListForms(ctx)
	if err != nil {
		a.log.Error("tool list_forms failed", "err", err)
		return "เรียกรายการแบบฟอร์มไม่สำเร็จ"
	}
	var b strings.Builder
	for _, t := range templates {
		fmt.Fprintf(&b, "- code=%s ชื่อ=%s\n", t.Code, t.Title)
	}
	return b.String()
}

func (a *Assistant) toolGetForm(ctx context.Context, code string) string {
	t, err := a.kb.GetFormByCode(ctx, code)
	if err != nil {
		return fmt.Sprintf("ไม่พบแบบฟอร์ม code=%s ให้เรียก list_forms ก่อน", code)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "แบบฟอร์ม %s (code=%s) ช่องที่ต้องกรอกตามลำดับ:\n", t.Title, t.Code)
	for _, f := range t.Fields {
		req := "ไม่บังคับ"
		if f.Required {
			req = "บังคับ"
		}
		fmt.Fprintf(&b, "- key=%s ชื่อช่อง=%s ชนิด=%s (%s)\n", f.Key, f.Label, f.Type, req)
	}
	// The model does not know today's date; without this it fills in a date from its training data.
	fmt.Fprintf(&b, "วันนี้คือ %s ใช้วันนี้เมื่อผู้ใช้ไม่ได้บอกวันที่ ", time.Now().In(bangkok).Format("2006-01-02"))
	b.WriteString("วันที่ใช้รูปแบบ YYYY-MM-DD เลขบัตรประชาชน 13 หลัก ห้ามเดาหรือสร้างเลขบัตรเอง ถ้าผู้ใช้ไม่ได้บอกให้เว้นว่าง")
	return b.String()
}

var bangkok = time.FixedZone("Asia/Bangkok", 7*60*60)

// dropInvalidIDCards empties ID card fields that fail the 13-digit checksum, so a number the
// model made up never reaches the draft; the field then shows as missing.
func dropInvalidIDCards(t model.FormTemplate, data model.FormData) model.FormData {
	for _, f := range t.Fields {
		if f.Type != model.FieldIDCard || data[f.Key] == "" {
			continue
		}
		digits := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, data[f.Key])
		if !auth.ValidThaiID(digits) {
			data[f.Key] = ""
		}
	}
	return data
}

func (a *Assistant) toolCreateDraft(ctx context.Context, code string, data model.FormData, user *model.User, emit Emitter) string {
	t, err := a.kb.GetFormByCode(ctx, code)
	if err != nil {
		return fmt.Sprintf("ไม่พบแบบฟอร์ม code=%s", code)
	}
	cleaned := forms.Prefill(t, dropInvalidIDCards(t, forms.Clean(t, tidyDraft(t, data))), user)
	// The writing date of a form is today unless a valid YYYY-MM-DD was given; the model
	// otherwise writes dates from its training data (seen: "10 มิถุนายน 2565").
	for _, f := range t.Fields {
		if f.Type != model.FieldDate {
			continue
		}
		if _, err := time.Parse("2006-01-02", cleaned[f.Key]); err != nil {
			cleaned[f.Key] = time.Now().In(bangkok).Format("2006-01-02")
		}
	}
	draft := model.FormDraft{TemplateID: t.ID, TemplateTitle: t.Title, Data: cleaned, MissingFields: forms.MissingFields(t, cleaned)}
	if err := emit("form_draft", draft); err != nil {
		return "ส่งร่างฟอร์มไม่สำเร็จ"
	}
	if len(draft.MissingFields) > 0 {
		return "สร้างร่างแล้ว แต่ยังขาดช่อง: " + strings.Join(draft.MissingFields, ", ") + " ให้ถามผู้ใช้ต่อทีละช่อง หรือบอกให้ผู้ใช้กรอกในการ์ดร่างฟอร์ม"
	}
	return "สร้างร่างครบทุกช่องแล้ว บอกผู้ใช้ให้ตรวจข้อมูลในการ์ดร่างฟอร์มและกดยืนยันเองเพื่อยื่น"
}

func stringArg(args map[string]any, key string) string {
	if v, ok := args[key].(string); ok {
		return strings.TrimSpace(v)
	}
	return ""
}

// mapArg accepts an object or a JSON-encoded object string; non-string values are stringified.
func mapArg(args map[string]any, key string) model.FormData {
	raw := args[key]
	if s, ok := raw.(string); ok {
		var decoded map[string]any
		if json.Unmarshal([]byte(s), &decoded) == nil {
			raw = decoded
		}
	}
	out := model.FormData{}
	if m, ok := raw.(map[string]any); ok {
		for k, v := range m {
			switch val := v.(type) {
			case string:
				out[k] = val
			case nil:
			case float64:
				out[k] = strconv.FormatFloat(val, 'f', -1, 64)
			default:
				out[k] = fmt.Sprint(val)
			}
		}
	}
	return out
}

var (
	labelPrefix = regexp.MustCompile(`^[^\d:：]{1,25}[:：]\s*`)
	isoDate     = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
	nonDigit    = regexp.MustCompile(`\D`)
)

// tidyDraft removes label prefixes the model sometimes copies into values
// ("เลขบัตร: 110...", "เรียน ผอ.") and extracts digits or ISO dates for typed fields.
func tidyDraft(t model.FormTemplate, data model.FormData) model.FormData {
	out := model.FormData{}
	for _, f := range t.Fields {
		v, ok := data[f.Key]
		if !ok {
			continue
		}
		v = strings.TrimSpace(labelPrefix.ReplaceAllString(strings.TrimSpace(v), ""))
		v = strings.TrimSpace(strings.TrimPrefix(v, f.Label))
		switch f.Type {
		case model.FieldIDCard, model.FieldPhone:
			if digits := nonDigit.ReplaceAllString(v, ""); digits != "" {
				v = digits
			}
		case model.FieldDate:
			if d := isoDate.FindString(v); d != "" {
				v = d
			}
		}
		out[f.Key] = v
	}
	return out
}
