package api

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"thaione/backend/internal/auth"
	"thaione/backend/internal/tts"
)

type fakeSpeaker struct {
	calls int
	err   error
}

func (f *fakeSpeaker) Speak(_ context.Context, text string) ([]byte, bool, error) {
	f.calls++
	if f.err != nil {
		return nil, false, f.err
	}
	return []byte("ID3" + text), f.calls > 1, nil
}

func ttsFixture(t *testing.T, sp Speaker) *fixture {
	t.Helper()
	st := newMemStore()
	tokens := auth.NewIssuer("handler-test-secret-123")
	h := New(Deps{
		Store: st, Assistant: fakeAssistant{}, AIHealth: fakeHealth{}, Tokens: tokens, CCTVAPIKey: testKey, TTS: sp,
		WebOrigins: []string{"http://localhost:3000"}, Log: slog.New(slog.NewTextHandler(io.Discard, nil)),
	})
	return &fixture{store: st, handler: h, tokens: tokens}
}

func TestTTSReturnsMP3AndCacheHeader(t *testing.T) {
	f := ttsFixture(t, &fakeSpeaker{})
	rec := f.do(http.MethodPost, "/api/v1/tts", `{"text":"  สวัสดีค่ะ "}`, "")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "audio/mpeg" {
		t.Fatalf("status %d type %q body %q", rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
	}
	if rec.Body.String() != "ID3สวัสดีค่ะ" || rec.Header().Get("X-TTS-Cache") != "miss" {
		t.Fatalf("body %q cache %q", rec.Body.String(), rec.Header().Get("X-TTS-Cache"))
	}
	rec = f.do(http.MethodPost, "/api/v1/tts", `{"text":"สวัสดีค่ะ"}`, "")
	if rec.Header().Get("X-TTS-Cache") != "hit" {
		t.Fatalf("second call cache = %q", rec.Header().Get("X-TTS-Cache"))
	}
}

func TestTTSValidation(t *testing.T) {
	f := ttsFixture(t, &fakeSpeaker{})
	expectError(t, f.do(http.MethodPost, "/api/v1/tts", `{"text":"   "}`, ""), http.StatusBadRequest, "validation_failed")
	long := fmt.Sprintf(`{"text":%q}`, strings.Repeat("ก", tts.MaxChars+1))
	expectError(t, f.do(http.MethodPost, "/api/v1/tts", long, ""), http.StatusBadRequest, "validation_failed")
	expectError(t, f.do(http.MethodPost, "/api/v1/tts", `{"text":"hi","voice":"x"}`, ""), http.StatusBadRequest, "unknown_field")
}

func TestTTSWithoutKeyOrUpstream(t *testing.T) {
	expectError(t, ttsFixture(t, &fakeSpeaker{err: tts.ErrNoKey}).do(http.MethodPost, "/api/v1/tts", `{"text":"hi"}`, ""),
		http.StatusServiceUnavailable, "tts_unavailable")
	expectError(t, ttsFixture(t, nil).do(http.MethodPost, "/api/v1/tts", `{"text":"hi"}`, ""),
		http.StatusServiceUnavailable, "tts_unavailable")
	expectError(t, ttsFixture(t, &fakeSpeaker{err: fmt.Errorf("%w: status 401", tts.ErrUpstream)}).do(http.MethodPost, "/api/v1/tts", `{"text":"hi"}`, ""),
		http.StatusBadGateway, "tts_failed")
}

func TestTTSRateLimitPerIP(t *testing.T) {
	sp := &fakeSpeaker{}
	f := ttsFixture(t, sp)
	for i := 0; i < ttsPerMinute; i++ {
		if rec := f.do(http.MethodPost, "/api/v1/tts", `{"text":"hi"}`, ""); rec.Code != http.StatusOK {
			t.Fatalf("call %d status %d", i, rec.Code)
		}
	}
	rec := f.do(http.MethodPost, "/api/v1/tts", `{"text":"hi"}`, "")
	expectError(t, rec, http.StatusTooManyRequests, "rate_limited")
	if sp.calls != ttsPerMinute {
		t.Fatalf("speaker calls = %d, want %d", sp.calls, ttsPerMinute)
	}
}

func TestRateLimiterWindowResets(t *testing.T) {
	l := newRateLimiter(2, time.Minute)
	now := time.Now()
	if !l.allow("a", now) || !l.allow("a", now) || l.allow("a", now) {
		t.Fatal("third call in the window must be refused")
	}
	if !l.allow("b", now) {
		t.Fatal("another IP has its own window")
	}
	if !l.allow("a", now.Add(time.Minute)) {
		t.Fatal("a new window must allow again")
	}
}
