// Package tts turns Thai text into speech with ElevenLabs and caches each clip on disk
// (FR7.4: the avatar and chat read answers aloud).
package tts

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	DefaultBaseURL = "https://api.elevenlabs.io"
	DefaultVoiceID = "cgSgspJ2msm6clMCkdW9"
	DefaultModel   = "eleven_v3"
	// MaxChars caps one request so a single call cannot spend many credits.
	MaxChars = 600
	// maxAudioBytes caps the upstream response (a 600-character clip is well under 1 MB).
	maxAudioBytes = 8 << 20
)

var (
	// ErrNoKey means ELEVENLABS_API_KEY is not set.
	ErrNoKey = errors.New("tts: ELEVENLABS_API_KEY not set")
	// ErrUpstream means ElevenLabs failed or timed out.
	ErrUpstream = errors.New("tts: elevenlabs failed")
)

// Client calls ElevenLabs text-to-speech. The zero value is not usable; use New.
type Client struct {
	apiKey  string
	voiceID string
	model   string
	baseURL string
	dir     string
	http    *http.Client
	mu      sync.Mutex // one upstream call per clip at a time
}

// Options configures the client. Empty fields take the defaults.
type Options struct {
	APIKey  string
	VoiceID string
	Model   string
	BaseURL string
	// Dir is the cache folder, e.g. data/tts.
	Dir     string
	Timeout time.Duration
}

// New builds a client. A missing key is allowed; Speak then returns ErrNoKey.
func New(o Options) *Client {
	if o.VoiceID == "" {
		o.VoiceID = DefaultVoiceID
	}
	if o.Model == "" {
		o.Model = DefaultModel
	}
	if o.BaseURL == "" {
		o.BaseURL = DefaultBaseURL
	}
	if o.Dir == "" {
		o.Dir = filepath.Join("data", "tts")
	}
	if o.Timeout <= 0 {
		o.Timeout = 20 * time.Second
	}
	return &Client{
		apiKey:  o.APIKey,
		voiceID: o.VoiceID,
		model:   o.Model,
		baseURL: strings.TrimRight(o.BaseURL, "/"),
		dir:     o.Dir,
		http:    &http.Client{Timeout: o.Timeout},
	}
}

// Enabled reports whether a key is configured.
func (c *Client) Enabled() bool { return c.apiKey != "" }

// CacheKey is the sha256 of voice, model and text, so a voice or model change makes new clips.
func (c *Client) CacheKey(text string) string {
	sum := sha256.Sum256([]byte(c.voiceID + "\n" + c.model + "\n" + text))
	return hex.EncodeToString(sum[:])
}

// Speak returns MP3 bytes for text and whether they came from the cache.
func (c *Client) Speak(ctx context.Context, text string) ([]byte, bool, error) {
	if !c.Enabled() {
		return nil, false, ErrNoKey
	}
	key := c.CacheKey(text)
	path := filepath.Join(c.dir, key+".mp3")
	if b, err := os.ReadFile(path); err == nil && len(b) > 0 {
		return b, true, nil
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	// another request may have filled the cache while this one waited
	if b, err := os.ReadFile(path); err == nil && len(b) > 0 {
		return b, true, nil
	}
	audio, err := c.fetch(ctx, text)
	if err != nil {
		return nil, false, err
	}
	if err := c.store(path, audio); err != nil {
		// still answer; the next call fetches again
		return audio, false, fmt.Errorf("tts cache write: %w", err)
	}
	return audio, false, nil
}

func (c *Client) fetch(ctx context.Context, text string) ([]byte, error) {
	// language_code th forces Thai pronunciation; eleven_v3 supports Thai (flash v2.5 rejects th).
	body, err := json.Marshal(map[string]string{"text": text, "model_id": c.model, "language_code": "th"})
	if err != nil {
		return nil, err
	}
	url := fmt.Sprintf("%s/v1/text-to-speech/%s/stream?output_format=mp3_44100_64", c.baseURL, c.voiceID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("xi-api-key", c.apiKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "audio/mpeg")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		// the body can echo request details; keep only the status
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
		return nil, fmt.Errorf("%w: status %d", ErrUpstream, resp.StatusCode)
	}
	audio, err := io.ReadAll(io.LimitReader(resp.Body, maxAudioBytes))
	if err != nil {
		return nil, fmt.Errorf("%w: read: %v", ErrUpstream, err)
	}
	if len(audio) == 0 {
		return nil, fmt.Errorf("%w: empty audio", ErrUpstream)
	}
	return audio, nil
}

// store writes atomically so a reader never sees half a file.
func (c *Client) store(path string, audio []byte) error {
	if err := os.MkdirAll(c.dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(c.dir, "tts-*.part")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(audio); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}
