package tts

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

const fakeKey = "test-key-not-real"

// fakeElevenLabs answers like the real stream endpoint and counts calls.
func fakeElevenLabs(t *testing.T, status int, calls *atomic.Int32) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodPost || r.URL.Path != "/v1/text-to-speech/voice-1/stream" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		if r.URL.Query().Get("output_format") != "mp3_44100_64" {
			t.Errorf("output_format = %q", r.URL.Query().Get("output_format"))
		}
		if r.Header.Get("xi-api-key") != fakeKey {
			t.Errorf("missing xi-api-key header")
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode body: %v", err)
		}
		if body["model_id"] != "model-1" || body["text"] == "" {
			t.Errorf("body = %v", body)
		}
		if status != http.StatusOK {
			http.Error(w, `{"detail":"quota"}`, status)
			return
		}
		w.Header().Set("Content-Type", "audio/mpeg")
		_, _ = w.Write([]byte("ID3fake-mp3-" + body["text"]))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func newClient(t *testing.T, base string) (*Client, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "tts")
	return New(Options{APIKey: fakeKey, VoiceID: "voice-1", Model: "model-1", BaseURL: base, Dir: dir, Timeout: 2 * time.Second}), dir
}

func TestSpeakFetchesThenCaches(t *testing.T) {
	var calls atomic.Int32
	srv := fakeElevenLabs(t, http.StatusOK, &calls)
	c, dir := newClient(t, srv.URL)

	audio, cached, err := c.Speak(context.Background(), "สวัสดีค่ะ")
	if err != nil || cached || string(audio) != "ID3fake-mp3-สวัสดีค่ะ" {
		t.Fatalf("first call: audio=%q cached=%v err=%v", audio, cached, err)
	}
	if _, err := os.Stat(filepath.Join(dir, c.CacheKey("สวัสดีค่ะ")+".mp3")); err != nil {
		t.Fatalf("cache file missing: %v", err)
	}
	audio, cached, err = c.Speak(context.Background(), "สวัสดีค่ะ")
	if err != nil || !cached || string(audio) != "ID3fake-mp3-สวัสดีค่ะ" {
		t.Fatalf("second call: audio=%q cached=%v err=%v", audio, cached, err)
	}
	if n := calls.Load(); n != 1 {
		t.Fatalf("upstream calls = %d, want 1", n)
	}
}

func TestCacheKeyDependsOnVoiceAndModel(t *testing.T) {
	a := New(Options{APIKey: fakeKey, VoiceID: "v1", Model: "m1"})
	b := New(Options{APIKey: fakeKey, VoiceID: "v2", Model: "m1"})
	c := New(Options{APIKey: fakeKey, VoiceID: "v1", Model: "m2"})
	if a.CacheKey("x") == b.CacheKey("x") || a.CacheKey("x") == c.CacheKey("x") || a.CacheKey("x") == a.CacheKey("y") {
		t.Fatal("cache key must change with voice, model and text")
	}
	if len(a.CacheKey("x")) != 64 {
		t.Fatalf("cache key %q is not sha256 hex", a.CacheKey("x"))
	}
}

func TestSpeakWithoutKey(t *testing.T) {
	c := New(Options{Dir: t.TempDir()})
	if _, _, err := c.Speak(context.Background(), "hi"); !errors.Is(err, ErrNoKey) {
		t.Fatalf("err = %v, want ErrNoKey", err)
	}
}

func TestSpeakUpstreamErrorIsNotCached(t *testing.T) {
	var calls atomic.Int32
	srv := fakeElevenLabs(t, http.StatusUnauthorized, &calls)
	c, dir := newClient(t, srv.URL)
	if _, _, err := c.Speak(context.Background(), "ทดสอบ"); !errors.Is(err, ErrUpstream) {
		t.Fatalf("err = %v, want ErrUpstream", err)
	}
	if _, err := os.Stat(filepath.Join(dir, c.CacheKey("ทดสอบ")+".mp3")); !os.IsNotExist(err) {
		t.Fatalf("failed audio must not be cached (stat err %v)", err)
	}
}

func TestSpeakTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(500 * time.Millisecond):
		}
	}))
	defer srv.Close()
	c := New(Options{APIKey: fakeKey, BaseURL: srv.URL, Dir: t.TempDir(), Timeout: 50 * time.Millisecond})
	if _, _, err := c.Speak(context.Background(), "ช้า"); !errors.Is(err, ErrUpstream) {
		t.Fatalf("err = %v, want ErrUpstream", err)
	}
}
