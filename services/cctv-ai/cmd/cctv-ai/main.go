// Command cctv-ai runs the ThaiOne CCTV-AI service or one of its tasks.
//
//	cctv-ai serve                    start the HTTP API
//	cctv-ai refresh                  refresh the camera and water-station catalogs
//	cctv-ai search [words...]        search cameras, e.g. cctv-ai search สีลม
//	cctv-ai fetch <key|id>...        fetch privacy-filtered frames and print their paths
//	cctv-ai context <key|id>         print the context the AI core would get
//	cctv-ai water <station code>     water level plus frames of the cameras around the station
//	cctv-ai flood                    every station at warning or critical level, with nearby frames
//	cctv-ai tools                    print the tool definitions (OpenAI format) for the AI core
//	cctv-ai call <tool> [json]       run one tool call the way the AI core would
//
// Settings come from environment variables (see README.md).
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/api"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/model"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/service"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/source/bmatraffic"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/source/bmawater"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/source/itic"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/store"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/tools"
)

func env(name, def string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return def
}

func envDuration(name string, def time.Duration) (time.Duration, error) {
	raw := os.Getenv(name)
	if raw == "" {
		return def, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("%s must be a duration like 60s or 6h, got %q", name, raw)
	}
	return d, nil
}

func envInt(name string, def int) (int, error) {
	raw := os.Getenv(name)
	if raw == "" {
		return def, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer, got %q", name, raw)
	}
	return v, nil
}

func build(log *slog.Logger) (*service.Service, *store.Store, error) {
	var errs []error
	get := func(name string, def time.Duration) time.Duration {
		d, err := envDuration(name, def)
		errs = append(errs, err)
		return d
	}
	opt := service.Options{
		// Longer than the warm interval, so a warmed frame is still fresh when the AI asks.
		FrameCache:   get("CCTV_FRAME_CACHE", 90*time.Second),
		CatalogCache: get("CCTV_CATALOG_CACHE", 6*time.Hour),
		StationCache: get("CCTV_STATION_CACHE", 5*time.Minute),
		// Frames are temporary: a few per camera, and none older than this.
		FrameRetention: get("CCTV_FRAME_RETENTION", 30*time.Minute),
		FrameURLPrefix: api.FramesPrefix,
		Logger:         log,
	}
	timeout := get("CCTV_HTTP_TIMEOUT", 15*time.Second)
	// iTIC streams take 10 to 30 seconds to give one frame.
	iticTimeout := get("CCTV_ITIC_TIMEOUT", 45*time.Second)
	var err error
	opt.FrameKeep, err = envInt("CCTV_FRAME_KEEP", 3)
	errs = append(errs, err)
	if opt.FrameKeep < 1 {
		errs = append(errs, fmt.Errorf("CCTV_FRAME_KEEP must be at least 1, got %d", opt.FrameKeep))
	}
	opt.PrivacyBlock, err = envInt("CCTV_PRIVACY_BLOCK", 0)
	errs = append(errs, err)
	opt.MaxConcurrent, err = envInt("CCTV_MAX_CONCURRENT", 4)
	errs = append(errs, err)
	if err := errors.Join(errs...); err != nil {
		return nil, nil, err
	}
	st, err := store.New(env("CCTV_DATA_DIR", "data"))
	if err != nil {
		return nil, nil, err
	}
	svc, err := service.New(
		map[string]service.CameraSource{
			bmatraffic.Source: bmatraffic.New("", timeout),
			itic.Source:       itic.New("", os.Getenv("CCTV_FFMPEG"), iticTimeout),
		},
		bmawater.New("", timeout), st, opt)
	return svc, st, err
}

func printJSON(v any) {
	enc := json.NewEncoder(os.Stdout)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func ptr(v *float64) string {
	if v == nil {
		return "-"
	}
	return strconv.FormatFloat(*v, 'f', 2, 64)
}

func printWater(wc model.WaterContext) {
	s := wc.Station
	when := "-"
	if s.MeasuredAt != nil {
		when = s.MeasuredAt.Local().Format("2006-01-02 15:04")
	}
	fmt.Printf("\n%s %s (%s) %s\n", s.Code, s.NameTH, s.DistrictTH, strings.ToUpper(wc.FloodLevel))
	fmt.Printf("  level %s m | warning %s | critical %s | margin to critical %s | BMA status %s | measured %s\n",
		ptr(s.LevelM), ptr(s.WarningM), ptr(s.CriticalM), ptr(wc.MarginM), s.StatusTH, when)
	if len(wc.Cameras) == 0 {
		fmt.Println("  no camera within the radius")
	}
	for _, c := range wc.Cameras {
		if c.Frame == nil {
			fmt.Printf("  %-16s %.2f km  ERROR %s\n", c.Camera.Key, c.DistanceKM, c.FrameError)
			continue
		}
		fmt.Printf("  %-16s %.2f km  %s\n                   %s\n", c.Camera.Key, c.DistanceKM, c.Camera.NameTH, c.Frame.Path)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: cctv-ai serve | refresh | search [words...] | fetch <key|id>... | context <key|id> | water <code> [radius_km] | flood [radius_km] | tools | call <tool> [json]")
}

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, log, os.Args[1], os.Args[2:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, log *slog.Logger, cmd string, args []string) error {
	svc, st, err := build(log)
	if err != nil {
		return err
	}
	switch cmd {
	case "serve":
		fs := flag.NewFlagSet("serve", flag.ContinueOnError)
		addr := fs.String("addr", env("CCTV_ADDR", "127.0.0.1:8090"), "listen address")
		if err := fs.Parse(args); err != nil {
			return err
		}
		key := os.Getenv("CCTV_API_KEY")
		if key == "" && !strings.HasPrefix(*addr, "127.0.0.1:") && !strings.HasPrefix(*addr, "localhost:") {
			return errors.New("CCTV_API_KEY must be set when listening beyond localhost")
		}
		srv := &http.Server{Addr: *addr, Handler: api.New(svc, st.FramesRoot(), key, log), ReadHeaderTimeout: 10 * time.Second}
		if err := startWarmer(ctx, svc, log); err != nil {
			return err
		}
		go func() {
			<-ctx.Done()
			shut, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			_ = srv.Shutdown(shut)
		}()
		log.Info("listening", "addr", *addr, "data", st.Root(), "auth", key != "")
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case "refresh":
		cams, err := svc.Cameras(ctx, true)
		if err != nil {
			return err
		}
		sts, err := svc.Stations(ctx, true)
		if err != nil {
			return err
		}
		fmt.Printf("cameras: %d\nwater stations: %d\ncatalog: %s/catalog\n", len(cams), len(sts), st.Root())
		return nil
	case "search":
		res, err := svc.Search(ctx, service.SearchQuery{Text: strings.Join(args, " "), Limit: 50})
		if err != nil {
			return err
		}
		for _, r := range res {
			fmt.Printf("%-16s %s | %s | %.5f,%.5f\n", r.Camera.Key, r.Camera.NameTH, r.Camera.Direction, r.Camera.Lat, r.Camera.Lng)
		}
		fmt.Printf("%d camera(s)\n", len(res))
		return nil
	case "fetch":
		if len(args) == 0 {
			return errors.New("fetch needs at least one camera key or id")
		}
		type result struct {
			f   *model.Frame
			cam model.Camera
			err error
		}
		results := make([]result, len(args))
		var wg sync.WaitGroup
		for i, k := range args { // fetched in parallel; the service caps concurrency
			wg.Add(1)
			go func() {
				defer wg.Done()
				f, err := svc.Frame(ctx, k, "cli")
				cam, _ := svc.Camera(ctx, k)
				results[i] = result{f, cam, err}
			}()
		}
		wg.Wait()
		failed := 0
		for i, r := range results {
			if r.err != nil {
				failed++
				fmt.Printf("%s\tERROR\t%v\n", args[i], r.err)
				continue
			}
			fmt.Printf("%s\t%dx%d\t%s\t%s\n", r.f.CameraKey, r.f.Width, r.f.Height, r.f.Path, r.cam.NameTH)
		}
		if failed > 0 {
			return fmt.Errorf("%d of %d frame(s) failed", failed, len(args))
		}
		return nil
	case "context":
		if len(args) != 1 {
			return errors.New("context needs exactly one camera key or id")
		}
		out, err := svc.Context(ctx, args[0], "cli", 3)
		if err != nil {
			return err
		}
		printJSON(out)
		return nil
	case "water", "flood":
		radius := 0.0
		rest := args
		if cmd == "water" {
			if len(args) < 1 || len(args) > 2 {
				return errors.New("water needs a station code and an optional radius in km")
			}
			rest = args[1:]
		}
		if len(rest) > 1 {
			return fmt.Errorf("%s takes at most one radius in km", cmd)
		}
		if len(rest) == 1 {
			v, err := strconv.ParseFloat(rest[0], 64)
			if err != nil || v <= 0 || v > 20 {
				return fmt.Errorf("radius must be a number of km above 0 and at most 20, got %q", rest[0])
			}
			radius = v
		}
		var list []model.WaterContext
		if cmd == "water" {
			wc, err := svc.WaterContext(ctx, args[0], "cli", radius, 3)
			if err != nil {
				return err
			}
			list = []model.WaterContext{wc}
		} else {
			list, err = svc.FloodWatch(ctx, "cli", radius, 3)
			if err != nil {
				return err
			}
			if len(list) == 0 {
				fmt.Println("no station at warning or critical level")
			}
		}
		for _, wc := range list {
			printWater(wc)
		}
		return nil
	case "tools":
		printJSON(map[string]any{"system_prompt": tools.SystemPrompt, "tools": tools.OpenAI()})
		return nil
	case "call":
		if len(args) < 1 || len(args) > 2 {
			return errors.New(`call needs a tool name and optional JSON arguments, e.g. call search_cameras '{"q":"สีลม"}'`)
		}
		raw := "{}"
		if len(args) == 2 {
			raw = args[1]
		}
		res, err := tools.Call(ctx, svc, args[0], json.RawMessage(raw), tools.Options{Caller: "cli"})
		if err != nil {
			return err
		}
		// Print the result without the base64 data so it stays readable.
		var pretty any
		_ = json.Unmarshal([]byte(res.Content), &pretty)
		imgs := make([]map[string]any, len(res.Images))
		for i, im := range res.Images {
			imgs[i] = map[string]any{"camera_key": im.CameraKey, "captured_at": im.CapturedAt, "size": fmt.Sprintf("%dx%d", im.Width, im.Height), "data_url_bytes": len(im.DataURL)}
		}
		printJSON(map[string]any{"name": res.Name, "content": pretty, "images": imgs})
		return nil
	default:
		usage()
		return fmt.Errorf("unknown command %q", cmd)
	}
}

// startWarmer keeps a set of cameras fresh in the background while serving.
// CCTV_WARM_CAMERAS: "auto" (default), "off", or a comma list of keys or ids.
func startWarmer(ctx context.Context, svc *service.Service, log *slog.Logger) error {
	setting := strings.TrimSpace(env("CCTV_WARM_CAMERAS", "auto"))
	if strings.EqualFold(setting, "off") {
		log.Info("warmer off")
		return nil
	}
	interval, err := envDuration("CCTV_WARM_INTERVAL", 50*time.Second)
	if err != nil {
		return err
	}
	if interval < 10*time.Second {
		return fmt.Errorf("CCTV_WARM_INTERVAL must be at least 10s, got %s", interval)
	}
	count, err := envInt("CCTV_WARM_COUNT", 20)
	if err != nil {
		return err
	}
	if count < 1 || count > 60 {
		return fmt.Errorf("CCTV_WARM_COUNT must be between 1 and 60, got %d", count)
	}
	var keys []string
	mode := "auto"
	if strings.EqualFold(setting, "auto") {
		keys, err = svc.AutoWarmList(ctx, count)
	} else {
		mode = "list"
		var unknown []string
		keys, unknown, err = svc.ResolveWarmList(ctx, strings.Split(setting, ","))
		if len(unknown) > 0 {
			log.Warn("warm cameras not in the catalog", "unknown", strings.Join(unknown, ","))
		}
	}
	if err != nil {
		return fmt.Errorf("warm list: %w", err)
	}
	log.Info("warmer on", "mode", mode, "cameras", len(keys), "interval", interval.String())
	go service.NewWarmer(svc, keys, interval, mode).Run(ctx)
	return nil
}
