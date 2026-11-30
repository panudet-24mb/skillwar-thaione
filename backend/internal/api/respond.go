package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// maxBodyBytes caps every request body at 1 MB.
const maxBodyBytes = 1 << 20

// apiError is a client-facing error rendered as {code, message[, field]} (NFR3).
type apiError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

func (e *apiError) Error() string { return e.Code + ": " + e.Message }

func badRequest(code, message, field string) *apiError {
	return &apiError{Status: http.StatusBadRequest, Code: code, Message: message, Field: field}
}

var (
	errUnauthorized = &apiError{Status: http.StatusUnauthorized, Code: "unauthorized", Message: "ต้องเข้าสู่ระบบก่อน หรือ token หมดอายุ"}
	errForbidden    = &apiError{Status: http.StatusForbidden, Code: "forbidden", Message: "เฉพาะเจ้าหน้าที่ (staff) เท่านั้น"}
	errNotFound     = &apiError{Status: http.StatusNotFound, Code: "not_found", Message: "ไม่พบข้อมูล"}
	errBadAPIKey    = &apiError{Status: http.StatusUnauthorized, Code: "unauthorized", Message: "X-API-Key ไม่ถูกต้อง"}
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError renders known errors and hides everything else behind internal_error.
func (s *Server) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var apiErr *apiError
	if errors.As(err, &apiErr) {
		writeJSON(w, apiErr.Status, apiErr)
		return
	}
	s.log.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
	writeJSON(w, http.StatusInternalServerError, &apiError{Code: "internal_error", Message: "ระบบขัดข้อง กรุณาลองใหม่"})
}

// decodeJSON reads a JSON body. strict rejects fields outside the schema.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, strict bool) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	if strict {
		dec.DisallowUnknownFields()
	}
	if err := dec.Decode(dst); err != nil {
		return decodeError(err)
	}
	if dec.More() {
		return badRequest("invalid_json", "body ต้องเป็น JSON object เดียว", "")
	}
	return nil
}

func decodeError(err error) *apiError {
	var maxErr *http.MaxBytesError
	var typeErr *json.UnmarshalTypeError
	switch {
	case errors.As(err, &maxErr):
		return &apiError{Status: http.StatusRequestEntityTooLarge, Code: "body_too_large", Message: "body ต้องไม่เกิน 1 MB"}
	case strings.HasPrefix(err.Error(), "json: unknown field "):
		field := strings.Trim(strings.TrimPrefix(err.Error(), "json: unknown field "), `"`)
		return badRequest("unknown_field", fmt.Sprintf("ไม่รู้จักฟิลด์ %q (ไม่อยู่ใน schema)", field), field)
	case errors.As(err, &typeErr):
		return badRequest("validation_failed", fmt.Sprintf("ช่อง %s ชนิดข้อมูลไม่ถูกต้อง", typeErr.Field), typeErr.Field)
	case errors.Is(err, io.EOF):
		return badRequest("invalid_json", "ต้องส่ง JSON body", "")
	}
	return badRequest("invalid_json", "JSON ไม่ถูกต้อง", "")
}
