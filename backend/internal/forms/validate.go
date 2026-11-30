package forms

import (
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"thaione/backend/internal/model"
)

const maxValueLength = 2000

var (
	idCardPattern = regexp.MustCompile(`^\d{13}$`)
	phonePattern  = regexp.MustCompile(`^0[689]\d{8}$`)
)

// FieldError names the field that failed validation.
type FieldError struct {
	Field   string
	Message string
}

func (e *FieldError) Error() string { return fmt.Sprintf("ช่อง %s: %s", e.Field, e.Message) }

// Clean keeps only the template's keys, trims values and normalises id/phone digits.
func Clean(t model.FormTemplate, data model.FormData) model.FormData {
	out := make(model.FormData, len(t.Fields))
	for _, f := range t.Fields {
		v := strings.TrimSpace(data[f.Key])
		if f.Type == model.FieldIDCard || f.Type == model.FieldPhone {
			v = stripSeparators(v)
		}
		if v != "" {
			out[f.Key] = v
		}
	}
	return out
}

// Prefill fills empty name, phone and national ID fields from the user's profile (FR5.3).
func Prefill(t model.FormTemplate, data model.FormData, user *model.User) model.FormData {
	if user == nil {
		return data
	}
	for _, f := range t.Fields {
		// The user's own ID card number comes from the scanned card and always wins over a
		// typed or model-written value, so a wrong or made-up number cannot replace it.
		if profileKeys[f.Key] == "national_id" && user.NationalID != "" {
			data[f.Key] = user.NationalID
			continue
		}
		// Same for the name of a user who signed in with their ID card: it comes from the card.
		if profileKeys[f.Key] == "name" && user.NationalID != "" && user.Name != "" {
			data[f.Key] = user.Name
			continue
		}
		if data[f.Key] != "" {
			continue
		}
		switch profileKeys[f.Key] {
		case "name":
			if user.Name != "" {
				data[f.Key] = user.Name
			}
		case "phone":
			if user.Phone != "" {
				data[f.Key] = user.Phone
			}
		case "national_id":
			// Decrypted from the ID card sign-in (internal/auth/nationalid.go).
			if user.NationalID != "" {
				data[f.Key] = user.NationalID
			}
		}
	}
	return data
}

// MissingFields lists required keys that are still empty, in template order.
func MissingFields(t model.FormTemplate, data model.FormData) []string {
	missing := []string{}
	for _, f := range t.Fields {
		if f.Required && data[f.Key] == "" {
			missing = append(missing, f.Key)
		}
	}
	return missing
}

// Validate checks required fields and value formats of cleaned data.
func Validate(t model.FormTemplate, data model.FormData) error {
	for _, f := range t.Fields {
		v := data[f.Key]
		if v == "" {
			if f.Required {
				return &FieldError{Field: f.Key, Message: "ต้องกรอก " + f.Label}
			}
			continue
		}
		if err := validateValue(f, v); err != nil {
			return err
		}
	}
	return nil
}

// ValidateField checks the format of one non-empty value (used when a kiosk saves a field).
func ValidateField(f model.FormField, v string) error {
	if v == "" {
		return nil
	}
	return validateValue(f, v)
}

func validateValue(f model.FormField, v string) error {
	if utf8.RuneCountInString(v) > maxValueLength {
		return &FieldError{Field: f.Key, Message: fmt.Sprintf("ยาวเกิน %d ตัวอักษร", maxValueLength)}
	}
	switch f.Type {
	case model.FieldIDCard:
		if !idCardPattern.MatchString(v) {
			return &FieldError{Field: f.Key, Message: "เลขประจำตัวประชาชนต้องเป็นตัวเลข 13 หลัก"}
		}
	case model.FieldPhone:
		if !phonePattern.MatchString(v) {
			return &FieldError{Field: f.Key, Message: "เบอร์โทรต้องเป็นเบอร์มือถือ 10 หลัก ขึ้นต้นด้วย 06 08 หรือ 09"}
		}
	case model.FieldDate:
		if _, err := time.Parse("2006-01-02", v); err != nil {
			return &FieldError{Field: f.Key, Message: "วันที่ต้องอยู่ในรูปแบบ YYYY-MM-DD"}
		}
	case model.FieldText:
		if strings.ContainsAny(v, "\r\n") {
			return &FieldError{Field: f.Key, Message: "ช่องนี้กรอกได้บรรทัดเดียว"}
		}
	}
	return nil
}

func stripSeparators(s string) string {
	return strings.NewReplacer("-", "", " ", "").Replace(s)
}
