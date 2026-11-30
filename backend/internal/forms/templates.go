// Package forms holds the government form templates, validation, profile
// prefill and the printable document renderer (FR5).
package forms

import "thaione/backend/internal/model"

// Template codes.
const (
	CodePowerOfAttorney = "power_of_attorney"
	CodeGeneralPetition = "general_petition"
)

// Templates returns the seeded form layouts (FR5.1). Fields follow the order of
// the published paper forms. SourceURL is empty until a published template page
// is verified; see RUNNING.md.
// Document categories (หมวดหมู่ประเภทเอกสาร). Add a category here when a new form type is added.
const (
	CategoryPowerOfAttorney = "มอบอำนาจ"
	CategoryPetition        = "คำร้อง"
)

func Templates() []model.FormTemplate {
	return []model.FormTemplate{powerOfAttorney(), generalPetition()}
}

func powerOfAttorney() model.FormTemplate {
	return model.FormTemplate{
		Code:     CodePowerOfAttorney,
		Title:    "หนังสือมอบอำนาจ",
		Category: CategoryPowerOfAttorney,
		Agency:   "ใช้ได้กับหน่วยงานราชการทั่วไป",
		Fields: []model.FormField{
			{Key: "written_at", Label: "เขียนที่", Type: model.FieldText, Required: true},
			{Key: "date", Label: "วันที่", Type: model.FieldDate, Required: true},
			{Key: "grantor_name", Label: "ชื่อผู้มอบอำนาจ", Type: model.FieldText, Required: true},
			{Key: "grantor_id_card", Label: "เลขประจำตัวประชาชนผู้มอบอำนาจ", Type: model.FieldIDCard, Required: true},
			{Key: "grantor_address", Label: "ที่อยู่ผู้มอบอำนาจ", Type: model.FieldTextarea, Required: true},
			{Key: "grantee_name", Label: "ชื่อผู้รับมอบอำนาจ", Type: model.FieldText, Required: true},
			{Key: "grantee_id_card", Label: "เลขประจำตัวประชาชนผู้รับมอบอำนาจ", Type: model.FieldIDCard, Required: true},
			{Key: "grantee_address", Label: "ที่อยู่ผู้รับมอบอำนาจ", Type: model.FieldTextarea, Required: true},
			{Key: "matter", Label: "เรื่องที่มอบอำนาจ", Type: model.FieldTextarea, Required: true},
			{Key: "agency", Label: "หน่วยงานที่ยื่น", Type: model.FieldText, Required: true},
		},
	}
}

func generalPetition() model.FormTemplate {
	return model.FormTemplate{
		Code:     CodeGeneralPetition,
		Title:    "คำร้องทั่วไป",
		Category: CategoryPetition,
		Agency:   "ใช้ได้กับหน่วยงานราชการทั่วไป",
		Fields: []model.FormField{
			{Key: "written_at", Label: "เขียนที่", Type: model.FieldText, Required: true},
			{Key: "date", Label: "วันที่", Type: model.FieldDate, Required: true},
			{Key: "addressee", Label: "เรียน", Type: model.FieldText, Required: true},
			{Key: "applicant_name", Label: "ชื่อผู้ยื่นคำร้อง", Type: model.FieldText, Required: true},
			{Key: "id_card", Label: "เลขประจำตัวประชาชน", Type: model.FieldIDCard, Required: true},
			{Key: "address", Label: "ที่อยู่", Type: model.FieldTextarea, Required: true},
			{Key: "phone", Label: "โทรศัพท์", Type: model.FieldPhone, Required: true},
			{Key: "subject", Label: "เรื่อง", Type: model.FieldText, Required: true},
			{Key: "details", Label: "รายละเอียดคำร้อง", Type: model.FieldTextarea, Required: true},
			{Key: "attachments", Label: "เอกสารแนบ", Type: model.FieldTextarea, Required: false},
		},
	}
}

// profileKeys maps form keys to the user profile attribute that fills them (FR5.3).
var profileKeys = map[string]string{
	"grantor_name":    "name",
	"applicant_name":  "name",
	"phone":           "phone",
	"grantor_id_card": "national_id",
	"id_card":         "national_id",
}
