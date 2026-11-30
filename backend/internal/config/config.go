// Package config reads settings from environment variables (NFR4).
package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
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
	// KioskDataKey is the 64-hex AES key for kiosk drafts; empty derives one from JWT_SECRET (development only).
	KioskDataKey string
}

// Load reads the environment. Secrets have no defaults.
func Load() (Config, error) {
	c := Config{
		Port:         getenv("PORT", "8080"),
		DatabaseURL:  os.Getenv("DATABASE_URL"),
		JWTSecret:    os.Getenv("JWT_SECRET"),
		CCTVAPIKey:   os.Getenv("CCTV_API_KEY"),
		StaffPhones:  splitList(os.Getenv("STAFF_PHONES")),
		OllamaURL:    strings.TrimRight(getenv("OLLAMA_URL", "http://localhost:11434"), "/"),
		OllamaModel:  getenv("OLLAMA_MODEL", "qwen3.5:9b"),
		OllamaThink:  os.Getenv("OLLAMA_THINK"),
		HandbookCSV:  getenv("HANDBOOK_CSV", "../research/onegov/data/service-handbook-opdc.csv"),
		WebOrigins:   splitList(getenv("WEB_ORIGIN", "http://localhost:3000")),
		KioskDataKey: os.Getenv("KIOSK_DATA_KEY"),
	}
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
