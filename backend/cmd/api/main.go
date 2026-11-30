// Command api runs the ThaiOne core API: migrations and seed on start, then HTTP on :PORT.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"thaione/backend/internal/ai"
	"thaione/backend/internal/alerts"
	"thaione/backend/internal/api"
	"thaione/backend/internal/auth"
	"thaione/backend/internal/cctvai"
	"thaione/backend/internal/config"
	"thaione/backend/internal/sealbox"
	"thaione/backend/internal/seed"
	"thaione/backend/internal/store"
	"thaione/backend/internal/tts"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if err := run(log); err != nil {
		log.Error("api stopped", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	seedOnly := flag.Bool("seed-only", false, "run migrations and seed, then exit")
	flag.Parse()
	if err := config.LoadDotEnv(".env"); err != nil {
		return err
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	st, err := openStore(ctx, cfg.DatabaseURL, log)
	if err != nil {
		return err
	}
	defer st.Close()
	if err := st.Migrate(ctx); err != nil {
		return err
	}
	log.Info("migrations applied")
	if err := seed.Run(ctx, st, cfg.HandbookCSV, cfg.StaffPhones, log); err != nil {
		return err
	}
	if *seedOnly {
		return nil
	}
	return serve(ctx, cfg, st, log)
}

// openStore retries briefly so the API can start right after the database container.
func openStore(ctx context.Context, url string, log *slog.Logger) (*store.Store, error) {
	var lastErr error
	for attempt := 1; attempt <= 10; attempt++ {
		st, err := store.Open(ctx, url)
		if err == nil {
			return st, nil
		}
		lastErr = err
		log.Warn("database not ready, retrying", "attempt", attempt, "err", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	return nil, lastErr
}

func serve(ctx context.Context, cfg config.Config, st *store.Store, log *slog.Logger) error {
	llm := ai.NewOllama(cfg.OllamaURL, cfg.OllamaModel, cfg.OllamaThink)
	cctv := cctvai.New(cfg.CCTVAIURL, cfg.CCTVAIKey)
	vision := ai.NewVision(llm, cctv, st, log)
	watcher := alerts.New(st, vision, cctv, log)
	if cfg.AlertInterval > 0 {
		watcher.Start(ctx, cfg.AlertInterval)
	}
	vault, err := auth.NewIDVault(cfg.NationalIDSecret)
	if err != nil {
		return err
	}
	if os.Getenv("NATIONAL_ID_SECRET") == "" {
		log.Warn("NATIONAL_ID_SECRET not set; using JWT_SECRET for national ID keys")
	}
	box, err := kioskBox(cfg, log)
	if err != nil {
		return err
	}
	if cfg.ElevenLabsKey == "" {
		log.Warn("ELEVENLABS_API_KEY not set: POST /tts answers 503 and the web falls back to browser speech")
	}
	handler := api.New(api.Deps{
		Store:      st,
		Assistant:  ai.NewAssistant(llm, st, log).WithCCTV(cctv, vision),
		AIHealth:   llm,
		CCTV:       cctv,
		Alerts:     watcher,
		Tokens:     auth.NewIssuer(cfg.JWTSecret),
		CardReader: api.HTTPCardReader{URL: cfg.OCRURL},
		IDVault:    vault,
		CCTVAPIKey: cfg.CCTVAPIKey,
		Kiosk:      st,
		Seal:       box,
		TTS: tts.New(tts.Options{
			APIKey:  cfg.ElevenLabsKey,
			VoiceID: cfg.ElevenLabsVoice,
			Model:   cfg.ElevenLabsModel,
			Dir:     cfg.TTSCacheDir,
		}),
		WebOrigins: cfg.WebOrigins,
		Log:        log,
	})
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		IdleTimeout:       120 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Info("api listening", "addr", srv.Addr, "model", cfg.OllamaModel, "web_origins", cfg.WebOrigins, "cctv_ai", cfg.CCTVAIURL, "alert_interval", cfg.AlertInterval.String())
		errCh <- srv.ListenAndServe()
	}()
	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		log.Info("shutting down")
		return srv.Shutdown(shutdownCtx)
	}
}

// kioskBox builds the cipher for kiosk drafts (research/kiosk/kiosk-steps.md 2.4).
func kioskBox(cfg config.Config, log *slog.Logger) (*sealbox.Box, error) {
	if cfg.KioskDataKey != "" {
		return sealbox.New(cfg.KioskDataKey)
	}
	log.Warn("KIOSK_DATA_KEY not set: deriving the kiosk data key from JWT_SECRET (development only)")
	return sealbox.Derive(cfg.JWTSecret)
}
