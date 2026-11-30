package api

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"thaione/backend/internal/tts"
)

// Speaker turns text into MP3 audio (ElevenLabs behind a disk cache).
type Speaker interface {
	Speak(ctx context.Context, text string) (audio []byte, cached bool, err error)
}

// TTS limits: each IP gets ttsPerMinute calls so the ElevenLabs key cannot be drained.
const ttsPerMinute = 30

type ttsBody struct {
	Text string `json:"text"`
}

func (s *Server) handleTTS(w http.ResponseWriter, r *http.Request) {
	if s.TTS == nil {
		s.writeError(w, r, errTTSOff)
		return
	}
	if !s.ttsLimit.allow(clientIP(r), s.Now()) {
		w.Header().Set("Retry-After", "60")
		s.writeError(w, r, &apiError{Status: http.StatusTooManyRequests, Code: "rate_limited", Message: "ขอเสียงถี่เกินไป รอสักครู่แล้วลองใหม่"})
		return
	}
	var body ttsBody
	if err := decodeJSON(w, r, &body, true); err != nil {
		s.writeError(w, r, err)
		return
	}
	text := strings.TrimSpace(body.Text)
	if text == "" {
		s.writeError(w, r, badRequest("validation_failed", "ต้องส่งข้อความที่จะอ่าน", "text"))
		return
	}
	if utf8.RuneCountInString(text) > tts.MaxChars {
		s.writeError(w, r, badRequest("validation_failed", "ข้อความยาวเกิน 600 ตัวอักษร", "text"))
		return
	}
	start := time.Now()
	audio, cached, err := s.TTS.Speak(r.Context(), text)
	if audio == nil {
		switch {
		case errors.Is(err, tts.ErrNoKey):
			s.writeError(w, r, errTTSOff)
		case errors.Is(err, tts.ErrUpstream), errors.Is(err, context.DeadlineExceeded):
			s.log.Warn("tts failed", "err", err)
			s.writeError(w, r, &apiError{Status: http.StatusBadGateway, Code: "tts_failed", Message: "สร้างเสียงไม่สำเร็จ ลองใหม่อีกครั้ง"})
		default:
			s.writeError(w, r, err)
		}
		return
	}
	if err != nil {
		s.log.Warn("tts cache", "err", err)
	}
	s.log.Info("tts", "chars", utf8.RuneCountInString(text), "bytes", len(audio), "cached", cached, "ms", time.Since(start).Milliseconds())
	h := w.Header()
	h.Set("Content-Type", "audio/mpeg")
	h.Set("Content-Length", strconv.Itoa(len(audio)))
	h.Set("Cache-Control", "private, max-age=86400")
	if cached {
		h.Set("X-TTS-Cache", "hit")
	} else {
		h.Set("X-TTS-Cache", "miss")
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(audio)
}

var errTTSOff = &apiError{Status: http.StatusServiceUnavailable, Code: "tts_unavailable", Message: "ระบบเสียงพูดยังไม่ได้ตั้งค่า (ELEVENLABS_API_KEY)"}

// clientIP is the TCP peer; X-Forwarded-For is not trusted because browsers call the API directly.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// rateLimiter is a fixed one-minute window per key.
type rateLimiter struct {
	mu     sync.Mutex
	limit  int
	window time.Duration
	hits   map[string]*rateWindow
}

type rateWindow struct {
	start time.Time
	n     int
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{limit: limit, window: window, hits: map[string]*rateWindow{}}
}

func (l *rateLimiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.hits) > 10000 {
		for k, v := range l.hits {
			if now.Sub(v.start) >= l.window {
				delete(l.hits, k)
			}
		}
	}
	w := l.hits[key]
	if w == nil || now.Sub(w.start) >= l.window {
		l.hits[key] = &rateWindow{start: now, n: 1}
		return true
	}
	if w.n >= l.limit {
		return false
	}
	w.n++
	return true
}
