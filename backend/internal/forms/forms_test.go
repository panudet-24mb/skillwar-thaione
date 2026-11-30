package forms

import (
	"errors"
	"strings"
	"testing"
	"time"

	"thaione/backend/internal/model"
)

func petition() model.FormTemplate {
	for _, t := range Templates() {
		if t.Code == CodeGeneralPetition {
			return t
		}
	}
	panic("general petition template missing")
}

func validPetitionData() model.FormData {
	return model.FormData{
		"written_at": "สำนักงานเขตบางรัก", "date": "2026-11-30", "addressee": "ผู้อำนวยการเขตบางรัก",
		"applicant_name": "สมชาย ใจดี", "id_card": "1-1037-01234-56-7", "address": "1 ถนนสีลม กรุงเทพฯ",
		"phone": "081-234-5678", "subject": "ขอคัดสำเนาทะเบียนบ้าน", "details": "ขอคัดสำเนาทะเบียนบ้าน 1 ฉบับ",
	}
}

func TestTemplatesHaveTheFieldsOfThePaperForms(t *testing.T) {
	templates := Templates()
	if len(templates) != 2 {
		t.Fatalf("got %d templates, want 2", len(templates))
	}
	for _, tpl := range templates {
		if len(tpl.Fields) != 10 {
			t.Errorf("%s has %d fields, want 10", tpl.Code, len(tpl.Fields))
		}
	}
}

func TestValidateAcceptsCompleteDataAndNormalisesNumbers(t *testing.T) {
	tpl := petition()
	data := Clean(tpl, validPetitionData())
	if err := Validate(tpl, data); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if data["id_card"] != "1103701234567" || data["phone"] != "0812345678" {
		t.Errorf("numbers not normalised: %v", data)
	}
}

func TestValidateReportsMissingAndMalformedFields(t *testing.T) {
	tpl := petition()
	cases := map[string]func(model.FormData){
		"subject": func(d model.FormData) { delete(d, "subject") },
		"id_card": func(d model.FormData) { d["id_card"] = "12345" },
		"date":    func(d model.FormData) { d["date"] = "30/11/2569" },
		"phone":   func(d model.FormData) { d["phone"] = "021234567" },
	}
	for field, mutate := range cases {
		data := validPetitionData()
		mutate(data)
		err := Validate(tpl, Clean(tpl, data))
		var fe *FieldError
		if !errors.As(err, &fe) || fe.Field != field {
			t.Errorf("%s: err = %v, want FieldError for that field", field, err)
		}
	}
}

func TestCleanDropsUnknownKeysAndPrefillUsesProfile(t *testing.T) {
	tpl := petition()
	data := Clean(tpl, model.FormData{"unknown": "x", "subject": " เรื่อง "})
	if _, ok := data["unknown"]; ok || data["subject"] != "เรื่อง" {
		t.Errorf("Clean = %v", data)
	}
	user := &model.User{Name: "สมหญิง", Phone: "0898765432"}
	data = Prefill(tpl, data, user)
	if data["applicant_name"] != "สมหญิง" || data["phone"] != "0898765432" {
		t.Errorf("Prefill = %v", data)
	}
	// A user who signed in with their ID card: name and number always come from the card.
	scanned := &model.User{Name: "นาย สมชาย ใจดี", NationalID: "1103701234563"}
	fromCard := Prefill(tpl, model.FormData{"applicant_name": "ชื่ออื่น", "id_card": "1234567890123"}, scanned)
	if fromCard["applicant_name"] != "นาย สมชาย ใจดี" || fromCard["id_card"] != "1103701234563" {
		t.Errorf("Prefill from card = %v", fromCard)
	}
	kept := Prefill(tpl, model.FormData{"applicant_name": "ชื่อที่กรอกเอง"}, user)
	if kept["applicant_name"] != "ชื่อที่กรอกเอง" {
		t.Errorf("Prefill overwrote a typed value: %v", kept)
	}
	missing := MissingFields(tpl, data)
	if len(missing) == 0 || missing[0] != "written_at" {
		t.Errorf("MissingFields = %v", missing)
	}
}

func TestRenderDocumentEscapesValuesAndUsesThaiDate(t *testing.T) {
	tpl := petition()
	data := Clean(tpl, validPetitionData())
	data["details"] = `<script>alert(1)</script>`
	page, err := RenderDocument(tpl, model.Submission{ID: 7, Data: data, CreatedAt: time.Now()})
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	if strings.Contains(html, "<script>alert(1)</script>") {
		t.Error("user value was not escaped")
	}
	for _, want := range []string{"คำร้องทั่วไป", "30 พฤศจิกายน พ.ศ. 2569", "สมชาย ใจดี", "จึงเรียนมาเพื่อโปรดพิจารณา"} {
		if !strings.Contains(html, want) {
			t.Errorf("document missing %q", want)
		}
	}
}
