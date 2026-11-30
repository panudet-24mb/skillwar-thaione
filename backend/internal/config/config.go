// Package config reads settings from environment variables (NFR4).
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

// Config holds every runtime setting.
type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
	CCTVAPIKey  string
	StaffPhones []string
	OllamaURL   string
	OllamaModel string
	OllamaThink string
	HandbookCSV string
	WebOrigins  []string
	CCTVAIURL   string
	CCTVAIKey   string
	// AlertInterval is how often the alert watcher runs; 0 turns it off.
	AlertInterval time.Duration
	// OCRURL is the card OCR service (ocr/, OpenThai2.2) used for ID card sign-in.
	OCRURL string
	// NationalIDSecret keys the HMAC lookup and AES-GCM copy of national IDs.
	// Falls back to JWT_SECRET when unset; set it so rotating JWT_SECRET does not lock users out.
	NationalIDSecret string
	// KioskDataKey is the 64-hex AES key for kiosk drafts; empty derives one from JWT_SECRET (development only).
	KioskDataKey string
	// ElevenLabs text-to-speech for POST /tts; an empty key turns it off (503).
	ElevenLabsKey   string
	ElevenLabsVoice string
	ElevenLabsModel string
	// TTSCacheDir holds generated clips as <sha256>.mp3.
	TTSCacheDir string
}

const defaultAlertInterval = 3 * time.Minute

// Load reads the environment. Secrets have no defaults.
func Load() (Config, error) {
	c := Config{
		Port:            getenv("PORT", "8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		CCTVAPIKey:      os.Getenv("CCTV_API_KEY"),
		StaffPhones:     splitList(os.Getenv("STAFF_PHONES")),
		OllamaURL:       strings.TrimRight(getenv("OLLAMA_URL", "http://localhost:11434"), "/"),
		OllamaModel:     getenv("OLLAMA_MODEL", "qwen3.5:9b"),
		OllamaThink:     os.Getenv("OLLAMA_THINK"),
		HandbookCSV:     getenv("HANDBOOK_CSV", "../research/onegov/data/service-handbook-opdc.csv"),
		WebOrigins:      splitList(getenv("WEB_ORIGIN", "http://localhost:3000")),
		CCTVAIURL:       strings.TrimRight(getenv("CCTV_AI_URL", "http://127.0.0.1:8090"), "/"),
		CCTVAIKey:       os.Getenv("CCTV_AI_KEY"),
		OCRURL:          strings.TrimRight(getenv("OCR_URL", "http://127.0.0.1:8091"), "/"),
		KioskDataKey:    os.Getenv("KIOSK_DATA_KEY"),
		ElevenLabsKey:   os.Getenv("ELEVENLABS_API_KEY"),
		ElevenLabsVoice: getenv("ELEVENLABS_VOICE_ID", "cgSgspJ2msm6clMCkdW9"),
		ElevenLabsModel: getenv("ELEVENLABS_MODEL", "eleven_flash_v2_5"),
		TTSCacheDir:     getenv("TTS_CACHE_DIR", "data/tts"),
	}
	c.NationalIDSecret = getenv("NATIONAL_ID_SECRET", c.JWTSecret)
	interval, err := parseInterval(os.Getenv("ALERT_INTERVAL"))
	if err != nil {
		return c, err
	}
	c.AlertInterval = interval
	var missing []string
	for name, v := range map[string]string{"DATABASE_URL": c.DatabaseURL, "JWT_SECRET": c.JWTSecret, "CCTV_API_KEY": c.CCTVAPIKey} {
		if v == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		return c, fmt.Errorf("missing required environment variables: %s (see backend/.env.example)", strings.Join(missing, ", "))
	}
	if len(c.JWTSecret) < 16 {
		return c, errors.New("JWT_SECRET must be at least 16 characters")
	}
	return c, nil
}

// LoadDotEnv sets variables from a KEY=VALUE file without overriding the environment.
// A missing file is not an error.
func LoadDotEnv(path string) error {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, strings.Trim(strings.TrimSpace(value), `"'`))
		}
	}
	return scanner.Err()
}

// parseInterval reads ALERT_INTERVAL such as "3m" or "90s"; empty means 3 minutes, "0" turns the watcher off.
func parseInterval(raw string) (time.Duration, error) {
	raw = strings.TrimSpace(raw)
	switch raw {
	case "":
		return defaultAlertInterval, nil
	case "0":
		return 0, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d < 10*time.Second {
		return 0, fmt.Errorf("ALERT_INTERVAL must be a duration of at least 10s such as 3m, or 0 to turn alerts off (got %q)", raw)
	}
	return d, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}
