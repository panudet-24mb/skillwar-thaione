package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/apperr"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/geo"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/model"
)

// No public live camera points at Bangkok's canals today, so a station is
// paired with the traffic cameras around it: they show whether the street
// next to the canal is flooding.

const (
	defaultWaterRadiusKM = 1.0
	defaultWaterCameras  = 3
	maxWaterCameras      = 10
	maxFloodStations     = 20
)

// FloodLevel compares a station's level with its own thresholds.
// Stations reported out of order are "unknown" whatever their last reading.
func FloodLevel(s model.WaterStation) (string, *float64) {
	if s.LevelM == nil || strings.EqualFold(s.StatusEN, "out of order") {
		return model.FloodUnknown, nil
	}
	var margin *float64
	if s.CriticalM != nil {
		m := round(*s.CriticalM - *s.LevelM)
		margin = &m
	}
	switch {
	case s.CriticalM != nil && *s.LevelM >= *s.CriticalM:
		return model.FloodCritical, margin
	case s.WarningM != nil && *s.LevelM >= *s.WarningM:
		return model.FloodWarning, margin
	case s.WarningM == nil && s.CriticalM == nil:
		return model.FloodUnknown, nil
	default:
		return model.FloodNormal, margin
	}
}

// Station finds one water-level station by code (case-insensitive).
func (s *Service) Station(ctx context.Context, code string) (model.WaterStation, error) {
	sts, err := s.Stations(ctx, false)
	if err != nil {
		return model.WaterStation{}, err
	}
	for _, st := range sts {
		if strings.EqualFold(st.Code, strings.TrimSpace(code)) {
			return st, nil
		}
	}
	return model.WaterStation{}, fmt.Errorf("%w: water station %q", apperr.ErrNotFound, code)
}

// WaterContext returns a station, its flood level and frames from up to
// maxCams cameras within radiusKM. A camera that fails is reported, not fatal.
func (s *Service) WaterContext(ctx context.Context, code, caller string, radiusKM float64, maxCams int) (model.WaterContext, error) {
	st, err := s.Station(ctx, code)
	if err != nil {
		return model.WaterContext{}, err
	}
	return s.waterContext(ctx, st, caller, radiusKM, maxCams)
}

func (s *Service) waterContext(ctx context.Context, st model.WaterStation, caller string, radiusKM float64, maxCams int) (model.WaterContext, error) {
	if radiusKM <= 0 {
		radiusKM = defaultWaterRadiusKM
	}
	if maxCams <= 0 {
		maxCams = defaultWaterCameras
	}
	if maxCams > maxWaterCameras {
		maxCams = maxWaterCameras
	}
	level, margin := FloodLevel(st)
	out := model.WaterContext{Station: st, FloodLevel: level, MarginM: margin, Cameras: []model.CameraFrame{}, Notice: Notice}
	cams, err := s.Cameras(ctx, false)
	if err != nil {
		return out, err
	}
	near, err := geo.Nearest(cams, st.Lat, st.Lng, func(c model.Camera) (float64, float64) { return c.Lat, c.Lng }, maxCams, radiusKM)
	if err != nil {
		return out, fmt.Errorf("%w: %v", apperr.ErrBadRequest, err)
	}
	out.Cameras = make([]model.CameraFrame, len(near))
	var wg sync.WaitGroup
	for i, n := range near {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cf := model.CameraFrame{Camera: n.Item, DistanceKM: round(n.DistanceKM)}
			if f, err := s.Frame(ctx, n.Item.Key, caller); err != nil {
				cf.FrameError = err.Error()
			} else {
				cf.Frame = f
			}
			out.Cameras[i] = cf
		}()
	}
	wg.Wait()
	return out, nil
}

// FloodWatch returns every station at warning or critical level (or reported
// as Alert/Critical by the BMA) with the cameras around it, worst first.
func (s *Service) FloodWatch(ctx context.Context, caller string, radiusKM float64, maxCams int) ([]model.WaterContext, error) {
	sts, err := s.Stations(ctx, false)
	if err != nil {
		return nil, err
	}
	type pick struct {
		st   model.WaterStation
		rank int
		gap  float64
	}
	var picks []pick
	for _, st := range sts {
		level, margin := FloodLevel(st)
		rank := 0
		switch {
		case level == model.FloodCritical || strings.EqualFold(st.StatusEN, "Critical"):
			rank = 2
		case level == model.FloodWarning || strings.EqualFold(st.StatusEN, "Alert"):
			rank = 1
		}
		if rank == 0 {
			continue
		}
		gap := 0.0
		if margin != nil {
			gap = *margin
		}
		picks = append(picks, pick{st, rank, gap})
	}
	sort.SliceStable(picks, func(i, j int) bool {
		if picks[i].rank != picks[j].rank {
			return picks[i].rank > picks[j].rank
		}
		return picks[i].gap < picks[j].gap
	})
	if len(picks) > maxFloodStations {
		picks = picks[:maxFloodStations]
	}
	out := make([]model.WaterContext, 0, len(picks))
	for _, p := range picks {
		wc, err := s.waterContext(ctx, p.st, caller, radiusKM, maxCams)
		if err != nil {
			return nil, err
		}
		out = append(out, wc)
	}
	return out, nil
}
