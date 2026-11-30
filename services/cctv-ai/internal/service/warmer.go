package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/geo"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/model"
)

// WarmerCaller is the audit caller name of background refreshes. Only their
// failures are written to the audit log.
const WarmerCaller = "warmer"

// The automatic pick: cameras next to a canal water-level station first (they
// show whether the street floods), then a few iTIC cameras in Bangkok, which
// are slow to fetch on demand, then the busiest-named intersections.
const (
	nearStationKM  = 0.3
	maxAutoITIC    = 4
	bangkokMinLat  = 13.49
	bangkokMaxLat  = 13.96
	bangkokMinLng  = 100.32
	bangkokMaxLng  = 100.94
	intersectionTH = "แยก"
)

func inBangkok(c model.Camera) bool {
	return c.Lat >= bangkokMinLat && c.Lat <= bangkokMaxLat && c.Lng >= bangkokMinLng && c.Lng <= bangkokMaxLng
}

// AutoWarmList picks up to n camera keys worth keeping fresh.
func (s *Service) AutoWarmList(ctx context.Context, n int) ([]string, error) {
	cams, err := s.Cameras(ctx, false)
	if err != nil {
		return nil, err
	}
	sts, err := s.Stations(ctx, false)
	if err != nil {
		s.opt.Logger.Warn("warm list without water stations", "err", err)
	}
	picked := []string{}
	seen := map[string]bool{}
	add := func(key string) bool { // reports whether key was added
		if len(picked) >= n || seen[key] {
			return false
		}
		seen[key] = true
		picked = append(picked, key)
		return true
	}

	// 1. One camera per station, nearest pairs first. Bangkok's camera list
	// only has bmatraffic and iTIC, so these are traffic cameras by a canal.
	type pair struct {
		key string
		d   float64
	}
	var pairs []pair
	working := make([]model.Camera, 0, len(cams))
	for _, c := range cams {
		if c.Source == "bmatraffic" { // iTIC is too slow to fill this tier
			working = append(working, c)
		}
	}
	for _, st := range sts {
		if strings.EqualFold(st.StatusEN, "out of order") {
			continue
		}
		near, err := geo.Nearest(working, st.Lat, st.Lng, func(c model.Camera) (float64, float64) { return c.Lat, c.Lng }, 1, nearStationKM)
		if err == nil && len(near) == 1 {
			pairs = append(pairs, pair{near[0].Item.Key, near[0].DistanceKM})
		}
	}
	sort.SliceStable(pairs, func(i, j int) bool { return pairs[i].d < pairs[j].d })
	itic := min(maxAutoITIC, n/4)
	for _, p := range pairs {
		if len(picked) >= n-itic {
			break
		}
		add(p.key)
	}
	// 2. A few iTIC cameras in Bangkok.
	added := 0
	for _, c := range cams {
		if added >= itic {
			break
		}
		if c.Source == "itic" && inBangkok(c) && add(c.Key) {
			added++
		}
	}
	// 3. Fill with named intersections, then anything in Bangkok.
	for _, pass := range []func(model.Camera) bool{
		func(c model.Camera) bool {
			return c.Source == "bmatraffic" && strings.Contains(c.NameTH, intersectionTH)
		},
		func(c model.Camera) bool { return inBangkok(c) },
	} {
		for _, c := range cams {
			if len(picked) >= n {
				break
			}
			if pass(c) {
				add(c.Key)
			}
		}
	}
	return picked, nil
}

// ResolveWarmList turns user entries ("603", "itic:ITICM_BMAMI0102") into
// camera keys, reporting the ones that are not in the catalog.
func (s *Service) ResolveWarmList(ctx context.Context, entries []string) ([]string, []string, error) {
	var keys, unknown []string
	seen := map[string]bool{}
	for _, e := range entries {
		e = strings.TrimSpace(e)
		if e == "" {
			continue
		}
		c, err := s.Camera(ctx, e)
		if err != nil {
			unknown = append(unknown, e)
			continue
		}
		if !seen[c.Key] {
			seen[c.Key] = true
			keys = append(keys, c.Key)
		}
	}
	if len(keys) == 0 && len(unknown) > 0 {
		return nil, unknown, fmt.Errorf("none of the warm cameras exist: %s", strings.Join(unknown, ", "))
	}
	return keys, unknown, nil
}

// WarmStatus is what the dashboard shows about background refreshes.
type WarmStatus struct {
	Enabled     bool       `json:"enabled"`
	Mode        string     `json:"mode"` // "auto" or "list"
	Keys        []string   `json:"keys"`
	Interval    string     `json:"interval"`
	IntervalSec int        `json:"interval_seconds"`
	LastRoundAt *time.Time `json:"last_round_at"`
	LastRoundMS int64      `json:"last_round_ms"`
	LastOK      int        `json:"last_ok"`
	LastFailed  int        `json:"last_failed"`
	Skipped     int        `json:"rounds_skipped"` // a round still running when the next was due
}

// Warmer refreshes a fixed set of cameras so a call from the AI finds a
// fresh frame in the cache instead of waiting for the camera.
type Warmer struct {
	svc      *Service
	keys     []string
	interval time.Duration
	mode     string

	mu      sync.Mutex
	status  WarmStatus
	running bool
}

// NewWarmer builds a warmer; Run starts it.
func NewWarmer(svc *Service, keys []string, interval time.Duration, mode string) *Warmer {
	w := &Warmer{svc: svc, keys: keys, interval: interval, mode: mode}
	w.status = WarmStatus{Enabled: true, Mode: mode, Keys: keys, Interval: interval.String(), IntervalSec: int(interval.Seconds())}
	svc.setWarmer(w)
	return w
}

// Status returns a copy of the current status.
func (w *Warmer) Status() WarmStatus {
	w.mu.Lock()
	defer w.mu.Unlock()
	st := w.status
	st.Keys = append([]string(nil), w.status.Keys...)
	return st
}

// Run refreshes once at start and then every interval, until ctx ends.
func (w *Warmer) Run(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	w.round(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			w.round(ctx)
		}
	}
}

// round fetches every camera in parallel; the service caps concurrency.
// A round that would overlap the previous one is skipped, not queued.
func (w *Warmer) round(ctx context.Context) {
	w.mu.Lock()
	if w.running {
		w.status.Skipped++
		w.mu.Unlock()
		return
	}
	w.running = true
	w.mu.Unlock()

	go func() {
		start := time.Now()
		var ok, failed int
		var mu sync.Mutex
		var wg sync.WaitGroup
		for _, key := range w.keys {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, err := w.svc.Frame(ctx, key, WarmerCaller)
				mu.Lock()
				if err != nil {
					failed++
				} else {
					ok++
				}
				mu.Unlock()
			}()
		}
		wg.Wait()
		at := time.Now()
		w.mu.Lock()
		w.running = false
		w.status.LastRoundAt = &at
		w.status.LastRoundMS = at.Sub(start).Milliseconds()
		w.status.LastOK, w.status.LastFailed = ok, failed
		w.mu.Unlock()
		if failed > 0 {
			w.svc.opt.Logger.Warn("warm round had failures", "ok", ok, "failed", failed, "ms", at.Sub(start).Milliseconds())
		}
	}()
}

func (s *Service) setWarmer(w *Warmer) {
	s.warmMu.Lock()
	s.warmer = w
	s.warmMu.Unlock()
}

// warmMaxAge is how old a frame may be before a warm round fetches it again:
// a little under the interval, so every round refreshes every camera.
func (s *Service) warmMaxAge() time.Duration {
	s.warmMu.Lock()
	defer s.warmMu.Unlock()
	if s.warmer == nil {
		return s.opt.FrameCache
	}
	return s.warmer.interval * 8 / 10
}

// WarmStatus reports the background refresher, or Enabled=false when there is none.
func (s *Service) WarmStatus() WarmStatus {
	s.warmMu.Lock()
	w := s.warmer
	s.warmMu.Unlock()
	if w == nil {
		return WarmStatus{Enabled: false, Keys: []string{}}
	}
	return w.Status()
}
