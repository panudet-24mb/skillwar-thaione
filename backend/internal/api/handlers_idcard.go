package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"thaione/backend/internal/auth"
	"thaione/backend/internal/model"
)

const (
	maxCardImages     = 3
	maxCardImageBytes = 8 << 20
)

// CardResult is what the OCR service (ocr/app.py) returns for one image.
type CardResult struct {
	CardType   string   `json:"card_type"`
	CardNo     string   `json:"card_no"`
	CardNoSure bool     `json:"card_no_sure"`
	FullName   string   `json:"full_name"`
	FullNameEn string   `json:"full_name_en"`
	CardLike   bool     `json:"card_like"`
	Rejected   string   `json:"rejected"`
	Lines      []string `json:"lines"`
}

// CardReader reads one card image.
type CardReader interface {
	ReadCard(ctx context.Context, image []byte) (CardResult, error)
}

// HTTPCardReader calls the OCR service over HTTP.
type HTTPCardReader struct {
	URL    string
	Client *http.Client
}

// ReadCard posts the image to POST {URL}/read-card.
func (c HTTPCardReader) ReadCard(ctx context.Context, image []byte) (CardResult, error) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("file", "card.jpg")
	if err != nil {
		return CardResult{}, err
	}
	if _, err := part.Write(image); err != nil {
		return CardResult{}, err
	}
	if err := mw.Close(); err != nil {
		return CardResult{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.URL+"/read-card", &body)
	if err != nil {
		return CardResult{}, err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	client := c.Client
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	res, err := client.Do(req)
	if err != nil {
		return CardResult{}, fmt.Errorf("ocr service: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return CardResult{}, fmt.Errorf("ocr service: HTTP %d", res.StatusCode)
	}
	var out CardResult
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&out); err != nil {
		return CardResult{}, fmt.Errorf("ocr service: %w", err)
	}
	return out, nil
}

var rejectedNames = map[string]string{
	"DRIVING_LICENCE":         "ใบขับขี่",
	"STUDENT_CARD":            "บัตรนักเรียนหรือนักศึกษา",
	"GOVERNMENT_OFFICER_CARD": "บัตรข้าราชการ",
	"BANK_CARD":               "บัตรธนาคาร",
	"SOCIAL_SECURITY_CARD":    "บัตรประกันสังคม",
}

func cardError(code, message string) *apiError {
	return &apiError{Status: http.StatusUnprocessableEntity, Code: code, Message: message}
}

var errOCRUnavailable = &apiError{Status: http.StatusServiceUnavailable, Code: "ocr_unavailable", Message: "ระบบอ่านบัตรขัดข้อง กรุณาแจ้งเจ้าหน้าที่"}

// confirmedCard applies spec 4.2: a number counts when it is sure, or read the same from 2 images.
// The Thai name is voted from every image that gave the confirmed number.
func confirmedCard(results []CardResult) (CardResult, *apiError) {
	seen := map[string]int{}
	var chosen *CardResult
	for i := range results {
		r := results[i]
		if r.Rejected != "" {
			name := rejectedNames[r.Rejected]
			if name == "" {
				name = "บัตรนี้"
			}
			return CardResult{}, cardError("card_rejected", name+"ใช้ไม่ได้ กรุณาใช้บัตรประจำตัวประชาชน")
		}
		if r.CardType == "ALIEN" {
			return CardResult{}, cardError("card_rejected", "ตอนนี้รองรับเฉพาะบัตรประจำตัวประชาชนคนไทย")
		}
		if r.CardNo == "" || !auth.ValidThaiID(r.CardNo) {
			continue
		}
		seen[r.CardNo]++
		if r.CardNoSure || seen[r.CardNo] >= 2 {
			chosen = &results[i]
			break
		}
	}
	if chosen == nil {
		for _, r := range results {
			if r.CardLike || r.CardNo != "" {
				return CardResult{}, cardError("card_unclear", "อ่านเลขบัตรไม่ชัด ถือบัตรให้นิ่ง ไม่ให้แสงสะท้อนหรือนิ้วบังเลขบัตร")
			}
		}
		chars := 0
		for _, r := range results {
			chars += utf8.RuneCountInString(strings.Join(r.Lines, ""))
		}
		if chars >= 15 {
			return CardResult{}, cardError("not_a_card", "ภาพนี้ไม่ใช่บัตร หันด้านที่มีรูปถ่ายเข้ากล้อง")
		}
		return CardResult{}, cardError("no_text", "อ่านตัวหนังสือบนบัตรไม่ได้ หันด้านหน้าบัตรเข้ากล้อง")
	}
	out := *chosen
	out.FullName = voteName(results, out.CardNo, func(r CardResult) string { return r.FullName })
	out.FullNameEn = voteName(results, out.CardNo, func(r CardResult) string { return r.FullNameEn })
	return out, nil
}

// voteName keeps the readings with the most words, then picks the most common word at each position.
func voteName(results []CardResult, number string, get func(CardResult) string) string {
	var readings [][]string
	most := 0
	for _, r := range results {
		if r.CardNo != number {
			continue
		}
		words := strings.Fields(get(r))
		if len(words) > most {
			most = len(words)
		}
		readings = append(readings, words)
	}
	if most == 0 {
		return ""
	}
	var full [][]string
	for _, w := range readings {
		if len(w) == most {
			full = append(full, w)
		}
	}
	out := make([]string, most)
	for i := range out {
		counts := map[string]int{}
		best := full[0][i] // a tie keeps the first image's word
		for _, w := range full {
			counts[w[i]]++
			if counts[w[i]] > counts[best] {
				best = w[i]
			}
		}
		out[i] = best
	}
	return strings.Join(out, " ")
}

// handleIDCardScan reads the front of a Thai ID card and returns what was read for the person
// to check. It does not sign in; POST /auth/id-card/confirm does.
// multipart: file (1 to 3 images of the same card, sharpest first).
// The card is not proof of identity: anyone holding the card or a photo of it can sign in (demo only).
func (s *Server) handleIDCardScan(w http.ResponseWriter, r *http.Request) {
	if s.CardReader == nil || s.IDVault == nil {
		s.writeError(w, r, errOCRUnavailable)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxCardImages*maxCardImageBytes+(1<<20))
	if err := r.ParseMultipartForm(4 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			s.writeError(w, r, &apiError{Status: http.StatusRequestEntityTooLarge, Code: "body_too_large", Message: "ภาพใหญ่เกินไป"})
			return
		}
		s.writeError(w, r, badRequest("invalid_multipart", "ต้องส่งภาพบัตรในช่อง file", "file"))
		return
	}
	defer r.MultipartForm.RemoveAll()
	files := r.MultipartForm.File["file"]
	if len(files) == 0 || len(files) > maxCardImages {
		s.writeError(w, r, badRequest("validation_failed", fmt.Sprintf("ต้องส่งภาพบัตร 1 ถึง %d ภาพ", maxCardImages), "file"))
		return
	}
	var results []CardResult
	for _, fh := range files {
		if fh.Size > maxCardImageBytes {
			s.writeError(w, r, &apiError{Status: http.StatusRequestEntityTooLarge, Code: "body_too_large", Message: "ภาพแต่ละภาพต้องไม่เกิน 8 MB"})
			return
		}
		f, err := fh.Open()
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		img, err := io.ReadAll(f)
		f.Close()
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		res, err := s.CardReader.ReadCard(r.Context(), img)
		if err != nil {
			s.log.Warn("ocr", "err", err)
			s.writeError(w, r, errOCRUnavailable)
			return
		}
		results = append(results, res)
		// Stop early once the number is confirmed, as in spec 4.2.
		if c, _ := confirmedCard(results); c.CardNo != "" && len(results) >= 2 {
			break
		}
	}
	card, cerr := confirmedCard(results)
	if cerr != nil {
		s.writeError(w, r, cerr)
		return
	}
	pending := scanTicket{
		CardNo:  card.CardNo,
		Name:    truncate(card.FullName, maxNameLength),
		NameEn:  truncate(card.FullNameEn, maxNameLength),
		Expires: s.Now().Add(scanTicketTTL).Unix(),
	}
	raw, _ := json.Marshal(pending)
	ticket, err := s.IDVault.Seal(string(raw))
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	existing := true
	if _, err := s.Store.FindByNationalID(r.Context(), s.IDVault.Lookup(card.CardNo)); errors.Is(err, model.ErrNotFound) {
		existing = false
	} else if err != nil {
		s.writeError(w, r, err)
		return
	}
	// No session yet: the person checks what was read and confirms with POST /auth/id-card/confirm.
	writeJSON(w, http.StatusOK, map[string]any{
		"scan_token": ticket,
		"existing":   existing,
		"card": map[string]string{
			"card_no":      card.CardNo,
			"full_name":    pending.Name,
			"full_name_en": pending.NameEn,
		},
	})
}

// scanTicketTTL is how long the person has to confirm a scan.
const scanTicketTTL = 5 * time.Minute

// scanTicket is what was read from the card, sealed with AES-GCM so the browser can neither
// read nor change it between the scan and the confirmation.
type scanTicket struct {
	CardNo  string `json:"n"`
	Name    string `json:"th"`
	NameEn  string `json:"en"`
	Expires int64  `json:"exp"`
}

var errScanExpired = &apiError{Status: http.StatusUnauthorized, Code: "scan_expired", Message: "ผลการสแกนหมดอายุ กรุณาสแกนบัตรใหม่"}

type confirmRequest struct {
	ScanToken string `json:"scan_token"`
}

// handleIDCardConfirm registers or signs in after the person confirms the scanned card is theirs.
func (s *Server) handleIDCardConfirm(w http.ResponseWriter, r *http.Request) {
	if s.IDVault == nil {
		s.writeError(w, r, errOCRUnavailable)
		return
	}
	var req confirmRequest
	if err := decodeJSON(w, r, &req, true); err != nil {
		s.writeError(w, r, err)
		return
	}
	raw, err := s.IDVault.Open(strings.TrimSpace(req.ScanToken))
	var ticket scanTicket
	if err != nil || raw == "" || json.Unmarshal([]byte(raw), &ticket) != nil || !auth.ValidThaiID(ticket.CardNo) {
		s.writeError(w, r, errScanExpired)
		return
	}
	if s.Now().Unix() > ticket.Expires {
		s.writeError(w, r, errScanExpired)
		return
	}
	sealed, err := s.IDVault.Seal(ticket.CardNo)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	user, created, err := s.Store.LoginByNationalID(r.Context(), s.IDVault.Lookup(ticket.CardNo), sealed, ticket.Name, ticket.NameEn)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.revealNationalID(&user)
	token, err := s.Tokens.Issue(user.ID, user.Role)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	s.log.Info("id card login", "user_id", user.ID, "created", created)
	writeJSON(w, http.StatusOK, map[string]any{"token": token, "user": user, "created": created})
}

// revealNationalID decrypts the stored national ID for form filling and sets the masked copy.
func (s *Server) revealNationalID(u *model.User) {
	if s.IDVault == nil || u.NationalIDSealed == "" {
		return
	}
	id, err := s.IDVault.Open(u.NationalIDSealed)
	if err != nil {
		s.log.Warn("open national id", "user_id", u.ID, "err", err)
		return
	}
	u.NationalID = id
	u.NationalIDMasked = auth.MaskThaiID(id)
}

func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	return string([]rune(s)[:max])
}
