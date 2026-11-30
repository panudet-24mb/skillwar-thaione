package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"thaione/backend/internal/auth"
	"thaione/backend/internal/model"
)

// 1103701234563 is a made-up number with a valid checksum.
const cardNo = "1103701234563"

// fakeReader returns one result per call, in order (the image bytes are ignored).
type fakeReader struct {
	results []CardResult
	err     error
	calls   int
}

func (f *fakeReader) ReadCard(context.Context, []byte) (CardResult, error) {
	if f.err != nil {
		return CardResult{}, f.err
	}
	r := f.results[f.calls%len(f.results)]
	f.calls++
	return r, nil
}

type idFixture struct {
	*fixture
	now time.Time
}

func idCardFixture(t *testing.T, reader CardReader) *idFixture {
	t.Helper()
	st := newMemStore()
	tokens := auth.NewIssuer("handler-test-secret-123")
	vault, err := auth.NewIDVault("id-vault-test-secret")
	if err != nil {
		t.Fatal(err)
	}
	f := &idFixture{now: time.Date(2026, 11, 30, 13, 0, 0, 0, time.UTC)}
	h := New(Deps{
		Store: st, Assistant: fakeAssistant{}, AIHealth: fakeHealth{}, Tokens: tokens, CCTVAPIKey: testKey,
		CardReader: reader, IDVault: vault, Now: func() time.Time { return f.now },
		WebOrigins: []string{"http://localhost:3000"}, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	f.fixture = &fixture{store: st, handler: h, tokens: tokens}
	return f
}

func postCards(f *idFixture, n int) *httptest.ResponseRecorder {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	for i := 0; i < n; i++ {
		part, _ := mw.CreateFormFile("file", "card.jpg")
		part.Write([]byte("fake-jpeg"))
	}
	mw.Close()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/id-card", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}

type scanBody struct {
	ScanToken string            `json:"scan_token"`
	Existing  bool              `json:"existing"`
	Card      map[string]string `json:"card"`
}

type loginBody struct {
	Token   string     `json:"token"`
	User    model.User `json:"user"`
	Created bool       `json:"created"`
}

func scan(t *testing.T, f *idFixture) scanBody {
	t.Helper()
	rec := postCards(f, 1)
	if rec.Code != http.StatusOK {
		t.Fatalf("scan = %d %s", rec.Code, rec.Body)
	}
	var s scanBody
	json.Unmarshal(rec.Body.Bytes(), &s)
	return s
}

func confirm(f *idFixture, ticket string) *httptest.ResponseRecorder {
	b, _ := json.Marshal(map[string]string{"scan_token": ticket})
	return f.do("POST", "/api/v1/auth/id-card/confirm", string(b), "")
}

var goodCard = CardResult{CardType: "THAI_ID", CardNo: cardNo, CardNoSure: true, FullName: "นาย สมชาย ใจดี", FullNameEn: "Mr. Somchai Jaidee", CardLike: true}

func TestIDCardScanShowsCardThenConfirmRegisters(t *testing.T) {
	f := idCardFixture(t, &fakeReader{results: []CardResult{goodCard}})

	s := scan(t, f)
	if s.ScanToken == "" || s.Existing || s.Card["card_no"] != cardNo || s.Card["full_name"] != "นาย สมชาย ใจดี" || s.Card["full_name_en"] != "Mr. Somchai Jaidee" {
		t.Fatalf("scan = %+v", s)
	}
	if strings.Contains(s.ScanToken, cardNo) {
		t.Error("scan token must not carry the number in clear")
	}
	if len(f.store.users) != 0 {
		t.Fatal("scanning alone must not create an account")
	}

	rec := confirm(f, s.ScanToken)
	var first loginBody
	json.Unmarshal(rec.Body.Bytes(), &first)
	if rec.Code != http.StatusOK || !first.Created || first.Token == "" || first.User.NationalIDMasked != "x-xxxx-xxxxx-56-3" {
		t.Fatalf("confirm = %d %s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), cardNo) {
		t.Error("session response must not contain the full national ID")
	}
	stored := f.store.users[first.User.ID]
	if stored.NationalIDSealed == "" || strings.Contains(stored.NationalIDSealed, cardNo) {
		t.Errorf("stored copy must be encrypted: %q", stored.NationalIDSealed)
	}

	// Second time: the scan says the account exists and confirm signs in to the same user.
	s2 := scan(t, f)
	if !s2.Existing {
		t.Error("second scan should find the account")
	}
	var second loginBody
	rec = confirm(f, s2.ScanToken)
	json.Unmarshal(rec.Body.Bytes(), &second)
	if rec.Code != http.StatusOK || second.Created || second.User.ID != first.User.ID {
		t.Fatalf("second confirm = %d %+v", rec.Code, second)
	}

	// A later scan that reads the name correctly replaces a misread name from the first scan.
	f.store.users[first.User.ID] = func(u model.User) model.User { u.Name = "รอแ ะร"; return u }(f.store.users[first.User.ID])
	s3 := scan(t, f)
	var third loginBody
	json.Unmarshal(confirm(f, s3.ScanToken).Body.Bytes(), &third)
	if third.User.Name != "นาย สมชาย ใจดี" {
		t.Errorf("confirmed name not saved: %q", third.User.Name)
	}

	me := f.do("GET", "/api/v1/me", "", second.Token)
	if me.Code != http.StatusOK || !strings.Contains(me.Body.String(), "x-xxxx-xxxxx-56-3") || strings.Contains(me.Body.String(), cardNo) {
		t.Errorf("/me = %d %s", me.Code, me.Body)
	}
}

func TestIDCardConfirmRejectsExpiredOrForgedTicket(t *testing.T) {
	f := idCardFixture(t, &fakeReader{results: []CardResult{goodCard}})
	s := scan(t, f)
	f.now = f.now.Add(scanTicketTTL + time.Second)
	if rec := confirm(f, s.ScanToken); rec.Code != http.StatusUnauthorized || !strings.Contains(rec.Body.String(), "scan_expired") {
		t.Errorf("expired = %d %s", rec.Code, rec.Body)
	}
	for _, forged := range []string{"", "not-a-ticket", s.ScanToken[:len(s.ScanToken)-4] + "AAAA"} {
		if rec := confirm(f, forged); rec.Code != http.StatusUnauthorized {
			t.Errorf("forged %q = %d", forged, rec.Code)
		}
	}
	if len(f.store.users) != 0 {
		t.Error("a rejected confirm must not create an account")
	}
}

func TestIDCardUnsureNumberNeedsTwoMatchingImages(t *testing.T) {
	unsure := CardResult{CardNo: cardNo, CardNoSure: false, FullName: "นาย สมชาย ใจดี", CardLike: true}
	if rec := postCards(idCardFixture(t, &fakeReader{results: []CardResult{unsure}}), 1); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("one unsure image = %d", rec.Code)
	}
	if rec := postCards(idCardFixture(t, &fakeReader{results: []CardResult{unsure}}), 2); rec.Code != http.StatusOK {
		t.Fatalf("two matching unsure images = %d %s", rec.Code, rec.Body)
	}
}

func TestIDCardRejectsBadInput(t *testing.T) {
	cases := map[string]struct {
		result CardResult
		code   string
	}{
		"driving licence": {CardResult{Rejected: "DRIVING_LICENCE", CardNo: cardNo, CardNoSure: true}, "card_rejected"},
		"alien card":      {CardResult{CardType: "ALIEN"}, "card_rejected"},
		"bad checksum":    {CardResult{CardNo: "1103701234564", CardNoSure: true, CardLike: true}, "card_unclear"},
		"not a card":      {CardResult{Lines: []string{"เมนูอาหารวันนี้ ข้าวผัด 50 บาท"}}, "not_a_card"},
		"no text":         {CardResult{}, "no_text"},
	}
	for name, tc := range cases {
		rec := postCards(idCardFixture(t, &fakeReader{results: []CardResult{tc.result}}), 1)
		if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), tc.code) {
			t.Errorf("%s = %d %s", name, rec.Code, rec.Body)
		}
	}
	f := idCardFixture(t, &fakeReader{err: errors.New("down")})
	if rec := postCards(f, 1); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("ocr down = %d", rec.Code)
	}
	if rec := postCards(f, 0); rec.Code != http.StatusBadRequest {
		t.Errorf("no file = %d", rec.Code)
	}
	if rec := postCards(f, 4); rec.Code != http.StatusBadRequest {
		t.Errorf("4 files = %d", rec.Code)
	}
}

func TestVoteNamePicksMostCommonWordPerPosition(t *testing.T) {
	results := []CardResult{
		{CardNo: cardNo, FullName: "นาย สมชาย ขันดี"},
		{CardNo: cardNo, FullName: "นาย สมชาย ขันตี"},
		{CardNo: cardNo, FullName: "นาย สมชาย ขันตี"},
		{CardNo: cardNo, FullName: "นาย สมชาย"}, // fewer words: ignored
	}
	if got := voteName(results, cardNo, func(r CardResult) string { return r.FullName }); got != "นาย สมชาย ขันตี" {
		t.Errorf("vote = %q", got)
	}
}
