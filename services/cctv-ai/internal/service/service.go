// Package service ties the sources, the privacy filter and the store together.
// It is what the API and the CLI call.
package service

import (
	"context"
	"errors"
	"fmt"
	"image/jpeg"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/apperr"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/geo"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/model"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/privacy"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/store"
)

// Notice is attached to every context answer so the AI core passes the rules on.
const Notice = "Use frames for aggregate scene facts only (traffic density, standing water, smoke). " +
	"Never identify, describe or track a person or a vehicle plate."

// CameraSource lists cameras and returns raw frames.
type CameraSource interface {
	FetchCameras(ctx context.Context) ([]model.Camera, error)
	FetchFrame(ctx context.Context, id string) ([]byte, error)
}

// StationSource lists water-level stations.
type StationSource interface {
	FetchStations(ctx context.Context) ([]model.WaterStation, error)
}

// Options tune caching and the privacy filter.
type Options struct {
	FrameCache     time.Duration // reuse a frame this long before asking the camera again
	CatalogCache   time.Duration // camera list refresh interval
	StationCache   time.Duration // water levels refresh interval
	FrameRetention time.Duration // delete frames older than this; also the stale-fallback window
	FrameKeep      int           // frames kept per camera (newest first); 0 means no limit
	PrivacyBlock   int           // 0 = keep original frames; 2 or more = mosaic block size in pixels
	MaxConcurrent  int           // concurrent camera fetches
	FrameURLPrefix string        // API path prefix that serves frame files
	Now            func() time.Time
	Logger         *slog.Logger
}

type cached[T any] struct {
	mu      sync.Mutex
	items   []T
	fetched time.Time
}

// Service is safe for concurrent use.
type Service struct {
	cams     map[string]CameraSource // by source name
	stations StationSource
	store    *store.Store
	opt      Options
	sem      chan struct{}

	camCache     cached[model.Camera]
	stationCache cached[model.WaterStation]

	keyLocksMu sync.Mutex
	keyLocks   map[string]*sync.Mutex

	warmMu sync.Mutex
	warmer *Warmer
}

// New builds a service. cams maps a source name (e.g. "bmatraffic") to its client.
func New(cams map[string]CameraSource, stations StationSource, st *store.Store, opt Options) (*Service, error) {
	if !privacy.ValidBlock(opt.PrivacyBlock) {
		return nil, fmt.Errorf("privacy block must be 0 (off) or at least 2, got %d", opt.PrivacyBlock)
	}
	if opt.MaxConcurrent < 1 {
		opt.MaxConcurrent = 1
	}
	if opt.Now == nil {
		opt.Now = time.Now
	}
	if opt.Logger == nil {
		opt.Logger = slog.Default()
	}
	return &Service{
		cams: cams, stations: stations, store: st, opt: opt,
		sem: make(chan struct{}, opt.MaxConcurrent), keyLocks: map[string]*sync.Mutex{},
	}, nil
}

// load refreshes a cached catalog. On upstream failure it falls back to the
// last snapshot on disk, so the AI core keeps working when a site is down.
func load[T any](ctx context.Context, s *Service, c *cached[T], name string, ttl time.Duration, force bool,
	fetch func(context.Context) ([]T, error)) ([]T, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := s.opt.Now()
	if !force && c.items != nil && now.Sub(c.fetched) < ttl {
		return c.items, nil
	}
	if !force && c.items == nil {
		if snap, ok, err := store.LoadSnapshot[T](s.store, name); err == nil && ok && now.Sub(snap.FetchedAt) < ttl {
			c.items, c.fetched = snap.Items, snap.FetchedAt
			return c.items, nil
		}
	}
	items, err := fetch(ctx)
	if err == nil {
		c.items, c.fetched = items, now
		if serr := store.SaveSnapshot(s.store, name, store.Snapshot[T]{FetchedAt: now, Items: items}); serr != nil {
			s.opt.Logger.Warn("save catalog snapshot", "catalog", name, "err", serr)
		}
		return items, nil
	}
	if c.items != nil {
		s.opt.Logger.Warn("refresh failed, using cached catalog", "catalog", name, "err", err)
		return c.items, nil
	}
	if snap, ok, serr := store.LoadSnapshot[T](s.store, name); serr == nil && ok {
		s.opt.Logger.Warn("refresh failed, using catalog snapshot from disk", "catalog", name, "fetched_at", snap.FetchedAt, "err", err)
		c.items, c.fetched = snap.Items, snap.FetchedAt
		return c.items, nil
	}
	return nil, err
}

// Cameras returns every camera from every source.
func (s *Service) Cameras(ctx context.Context, force bool) ([]model.Camera, error) {
	return load(ctx, s, &s.camCache, "cameras", s.opt.CatalogCache, force, func(ctx context.Context) ([]model.Camera, error) {
		var all []model.Camera
		var errs []error
		for name, src := range s.cams {
			cams, err := src.FetchCameras(ctx)
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", name, err))
				continue
			}
			all = append(all, cams...)
		}
		if len(all) == 0 {
			if len(errs) == 0 {
				return nil, apperr.Upstreamf("cameras", "no camera sources configured")
			}
			return nil, errors.Join(errs...)
		}
		for _, e := range errs {
			s.opt.Logger.Warn("camera source failed", "err", e)
		}
		return all, nil
	})
}

// Stations returns every water-level station.
func (s *Service) Stations(ctx context.Context, force bool) ([]model.WaterStation, error) {
	if s.stations == nil {
		return nil, nil
	}
	return load(ctx, s, &s.stationCache, "water-stations", s.opt.StationCache, force, s.stations.FetchStations)
}

// Camera finds one camera by key ("bmatraffic:603") or by bare id ("603").
func (s *Service) Camera(ctx context.Context, key string) (model.Camera, error) {
	cams, err := s.Cameras(ctx, false)
	if err != nil {
		return model.Camera{}, err
	}
	key = strings.TrimSpace(key)
	for _, c := range cams {
		if c.Key == key || c.ID == key {
			return c, nil
		}
	}
	return model.Camera{}, fmt.Errorf("%w: camera %q", apperr.ErrNotFound, key)
}

// SearchQuery filters cameras. Empty fields do not filter.
type SearchQuery struct {
	Text     string // every word must appear in a name, location or direction
	Kind     string // "traffic" or "flood"
	Lat, Lng *float64
	RadiusKM float64
	Limit    int
}

// Search finds cameras by words and/or distance, nearest first when a point is given.
func (s *Service) Search(ctx context.Context, q SearchQuery) ([]model.NearbyCamera, error) {
	if (q.Lat == nil) != (q.Lng == nil) {
		return nil, fmt.Errorf("%w: lat and lng must be given together", apperr.ErrBadRequest)
	}
	if q.Limit <= 0 {
		q.Limit = 20
	}
	cams, err := s.Cameras(ctx, false)
	if err != nil {
		return nil, err
	}
	words := strings.Fields(strings.ToLower(q.Text))
	var matched []model.Camera
	for _, c := range cams {
		if q.Kind != "" && c.Kind != q.Kind {
			continue
		}
		hay := strings.ToLower(strings.Join([]string{c.NameTH, c.NameEN, c.Location, c.Direction, c.Key}, " "))
		ok := true
		for _, w := range words {
			if !strings.Contains(hay, w) {
				ok = false
				break
			}
		}
		if ok {
			matched = append(matched, c)
		}
	}
	if q.Lat == nil {
		if len(matched) > q.Limit {
			matched = matched[:q.Limit]
		}
		out := make([]model.NearbyCamera, len(matched))
		for i, c := range matched {
			out[i] = model.NearbyCamera{Camera: c, DistanceKM: -1}
		}
		return out, nil
	}
	scored, err := geo.Nearest(matched, *q.Lat, *q.Lng, func(c model.Camera) (float64, float64) { return c.Lat, c.Lng }, q.Limit, q.RadiusKM)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", apperr.ErrBadRequest, err)
	}
	out := make([]model.NearbyCamera, len(scored))
	for i, sc := range scored {
		out[i] = model.NearbyCamera{Camera: sc.Item, DistanceKM: round(sc.DistanceKM)}
	}
	return out, nil
}

// NearbyStations returns water-level stations around a point.
func (s *Service) NearbyStations(ctx context.Context, lat, lng, radiusKM float64, limit int) ([]model.NearbyStation, error) {
	sts, err := s.Stations(ctx, false)
	if err != nil {
		return nil, err
	}
	scored, err := geo.Nearest(sts, lat, lng, func(w model.WaterStation) (float64, float64) { return w.Lat, w.Lng }, limit, radiusKM)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", apperr.ErrBadRequest, err)
	}
	out := make([]model.NearbyStation, len(scored))
	for i, sc := range scored {
		out[i] = model.NearbyStation{Station: sc.Item, DistanceKM: round(sc.DistanceKM)}
	}
	return out, nil
}

func round(km float64) float64 { return math.Round(km*1000) / 1000 }

// frameSize reads a stored JPEG's dimensions without decoding the pixels.
func frameSize(path string) (int, int) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	cfg, err := jpeg.DecodeConfig(f)
	if err != nil {
		return 0, 0
	}
	return cfg.Width, cfg.Height
}

func (s *Service) keyLock(key string) *sync.Mutex {
	s.keyLocksMu.Lock()
	defer s.keyLocksMu.Unlock()
	l, ok := s.keyLocks[key]
	if !ok {
		l = &sync.Mutex{}
		s.keyLocks[key] = l
	}
	return l
}

func (s *Service) toFrame(c model.Camera, f store.StoredFrame, w, h int, cached, stale bool) *model.Frame {
	if w == 0 || h == 0 {
		w, h = frameSize(f.Path)
	}
	return &model.Frame{
		CameraKey: c.Key, Path: f.Path,
		URL:        fmt.Sprintf("%s/%s/%s/%s", strings.TrimRight(s.opt.FrameURLPrefix, "/"), c.Source, c.ID, filepath.Base(f.Path)),
		CapturedAt: f.CapturedAt, Width: w, Height: h, Bytes: f.Bytes,
		Privacy: privacy.Describe(s.opt.PrivacyBlock),
		Cached:  cached, Stale: stale,
	}
}

// Frame returns a privacy-filtered frame, fetching a new one when the cached one is too old.
// caller names who asked (for the audit log).
func (s *Service) Frame(ctx context.Context, key, caller string) (*model.Frame, error) {
	cam, err := s.Camera(ctx, key)
	if err != nil {
		return nil, err
	}
	src, ok := s.cams[cam.Source]
	if !ok {
		return nil, fmt.Errorf("%w: no client for source %q", apperr.ErrNotFound, cam.Source)
	}
	audit := func(outcome, detail string) {
		if caller == WarmerCaller && outcome != "error" {
			return // background refreshes would drown the audit log
		}
		if err := s.store.Audit(store.AuditEntry{At: s.opt.Now().UTC(), Caller: caller, Camera: cam.Key, Action: "frame", Outcome: outcome, Detail: detail}); err != nil {
			s.opt.Logger.Warn("audit write failed", "err", err)
		}
	}

	lock := s.keyLock(cam.Key)
	lock.Lock()
	defer lock.Unlock()

	latest, haveLatest, err := s.store.LatestFrame(cam.Source, cam.ID)
	if err != nil {
		s.opt.Logger.Warn("read cached frames", "camera", cam.Key, "err", err)
	}
	now := s.opt.Now()
	maxAge := s.opt.FrameCache
	if caller == WarmerCaller {
		// The warmer refreshes on its own schedule; the longer cache is for callers.
		maxAge = s.warmMaxAge()
	}
	if haveLatest && now.Sub(latest.CapturedAt) < maxAge {
		audit("cached", "")
		return s.toFrame(cam, latest, 0, 0, true, false), nil
	}

	select {
	case s.sem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	raw, ferr := src.FetchFrame(ctx, cam.ID)
	<-s.sem

	var res privacy.Result
	if ferr == nil {
		res, ferr = privacy.Filter(raw, s.opt.PrivacyBlock)
		raw = nil // only the stored copy is used from here on
		if ferr != nil {
			ferr = apperr.Upstream(cam.Source, ferr)
		}
	}
	if ferr != nil {
		if haveLatest && now.Sub(latest.CapturedAt) < s.opt.FrameRetention {
			audit("stale", ferr.Error())
			return s.toFrame(cam, latest, 0, 0, true, true), nil
		}
		audit("error", ferr.Error())
		return nil, ferr
	}
	captured := s.opt.Now() // after the fetch: slow streams take tens of seconds
	path, err := s.store.SaveFrame(cam.Source, cam.ID, captured, res.JPEG)
	if err != nil {
		audit("error", err.Error())
		return nil, err
	}
	if err := s.store.Prune(cam.Source, cam.ID, s.opt.FrameRetention, s.opt.FrameKeep, captured); err != nil {
		s.opt.Logger.Warn("prune old frames", "camera", cam.Key, "err", err)
	}
	audit("fetched", "")
	return s.toFrame(cam, store.StoredFrame{Path: path, CapturedAt: captured.UTC(), Bytes: len(res.JPEG)}, res.Width, res.Height, false, false), nil
}

// Context returns a camera, its latest frame and the water stations around it.
// A failed frame does not fail the whole answer: the error is reported in FrameError.
func (s *Service) Context(ctx context.Context, key, caller string, radiusKM float64) (model.Context, error) {
	cam, err := s.Camera(ctx, key)
	if err != nil {
		return model.Context{}, err
	}
	if radiusKM <= 0 {
		radiusKM = 3
	}
	out := model.Context{Camera: cam, Notice: Notice, WaterStations: []model.NearbyStation{}}
	if f, err := s.Frame(ctx, cam.Key, caller); err != nil {
		out.FrameError = err.Error()
	} else {
		out.Frame = f
	}
	if sts, err := s.NearbyStations(ctx, cam.Lat, cam.Lng, radiusKM, 3); err != nil {
		s.opt.Logger.Warn("water stations unavailable", "err", err)
	} else if sts != nil {
		out.WaterStations = sts
	}
	return out, nil
}
