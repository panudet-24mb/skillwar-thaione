// Package api exposes the service over HTTP for the AI core.
package api

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/apperr"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/service"
)

// FramesPrefix is the URL prefix that serves stored frame files.
const FramesPrefix = "/v1/frames"

var (
	segmentRe = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
	callerRe  = regexp.MustCompile(`^[A-Za-z0-9_.:@-]{1,64}$`)
)

// Server holds the handlers.
type Server struct {
	svc        *service.Service
	framesRoot string
	apiKey     string // empty means no auth (local development only)
	log        *slog.Logger
	timeout    time.Duration
}

// New builds the HTTP handler.
func New(svc *service.Service, framesRoot, apiKey string, log *slog.Logger) http.Handler {
	if log == nil {
		log = slog.Default()
	}
	// Long enough for a slow iTIC stream plus the rest of a context answer.
	s := &Server{svc: svc, framesRoot: framesRoot, apiKey: apiKey, log: log, timeout: 90 * time.Second}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	mux.HandleFunc("GET /v1/tools", s.tools)
	mux.HandleFunc("GET /v1/cameras", s.searchCameras)
	mux.HandleFunc("GET /v1/cameras/{key}", s.getCamera)
	mux.HandleFunc("GET /v1/cameras/{key}/frame", s.getFrame)
	mux.HandleFunc("GET /v1/cameras/{key}/context", s.getContext)
	mux.HandleFunc("GET /v1/water-stations", s.waterStations)
	mux.HandleFunc("GET /v1/water-stations/{code}", s.getStation)
	mux.HandleFunc("GET /v1/water-stations/{code}/context", s.getWaterContext)
	mux.HandleFunc("GET /v1/flood-watch", s.floodWatch)
	mux.HandleFunc("GET "+FramesPrefix+"/{source}/{id}/{file}", s.serveFrame)
	return s.middleware(mux)
}

func (s *Server) middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		if s.apiKey != "" && r.URL.Path != "/healthz" {
			got := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			if subtle.ConstantTimeCompare([]byte(got), []byte(s.apiKey)) != 1 {
				writeError(w, http.StatusUnauthorized, "missing or wrong API key")
				return
			}
		}
		ctx, cancel := context.WithTimeout(r.Context(), s.timeout)
		defer cancel()
		next.ServeHTTP(w, r.WithContext(ctx))
		s.log.Info("request", "method", r.Method, "path", r.URL.Path, "caller", caller(r), "ms", time.Since(start).Milliseconds())
	})
}

func caller(r *http.Request) string {
	c := r.Header.Get("X-Caller")
	if callerRe.MatchString(c) {
		return c
	}
	return "anonymous"
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func (s *Server) fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, apperr.ErrBadRequest):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, apperr.ErrNotFound):
		writeError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, apperr.ErrUpstream):
		writeError(w, http.StatusBadGateway, err.Error())
	case errors.Is(err, context.DeadlineExceeded):
		writeError(w, http.StatusGatewayTimeout, "timed out")
	default:
		s.log.Error("internal error", "err", err)
		writeError(w, http.StatusInternalServerError, "internal error")
	}
}

func floatParam(r *http.Request, name string) (*float64, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return nil, nil
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return nil, fmt.Errorf("%w: %s must be a number", apperr.ErrBadRequest, name)
	}
	return &v, nil
}

func intParam(r *http.Request, name string, def, max int) (int, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def, nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 1 || v > max {
		return 0, fmt.Errorf("%w: %s must be between 1 and %d", apperr.ErrBadRequest, name, max)
	}
	return v, nil
}

func (s *Server) searchCameras(w http.ResponseWriter, r *http.Request) {
	q := service.SearchQuery{Text: r.URL.Query().Get("q"), Kind: r.URL.Query().Get("kind")}
	var err error
	if q.Lat, err = floatParam(r, "lat"); err != nil {
		s.fail(w, err)
		return
	}
	if q.Lng, err = floatParam(r, "lng"); err != nil {
		s.fail(w, err)
		return
	}
	radius, err := floatParam(r, "radius_km")
	if err != nil {
		s.fail(w, err)
		return
	}
	if radius != nil {
		q.RadiusKM = *radius
	}
	if q.Limit, err = intParam(r, "limit", 20, 600); err != nil {
		s.fail(w, err)
		return
	}
	res, err := s.svc.Search(r.Context(), q)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"count": len(res), "cameras": res})
}

func (s *Server) getCamera(w http.ResponseWriter, r *http.Request) {
	cam, err := s.svc.Camera(r.Context(), r.PathValue("key"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cam)
}

func (s *Server) getFrame(w http.ResponseWriter, r *http.Request) {
	f, err := s.svc.Frame(r.Context(), r.PathValue("key"), caller(r))
	if err != nil {
		s.fail(w, err)
		return
	}
	if r.URL.Query().Get("format") == "jpeg" {
		w.Header().Set("X-Frame-Captured-At", f.CapturedAt.Format(time.RFC3339))
		w.Header().Set("X-Frame-Privacy", f.Privacy)
		w.Header().Set("Cache-Control", "no-store")
		http.ServeFile(w, r, f.Path)
		return
	}
	writeJSON(w, http.StatusOK, f)
}

func (s *Server) getContext(w http.ResponseWriter, r *http.Request) {
	radius, err := floatParam(r, "radius_km")
	if err != nil {
		s.fail(w, err)
		return
	}
	rk := 0.0
	if radius != nil {
		rk = *radius
	}
	out, err := s.svc.Context(r.Context(), r.PathValue("key"), caller(r), rk)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) waterStations(w http.ResponseWriter, r *http.Request) {
	lat, err := floatParam(r, "lat")
	if err != nil {
		s.fail(w, err)
		return
	}
	lng, err := floatParam(r, "lng")
	if err != nil {
		s.fail(w, err)
		return
	}
	limit, err := intParam(r, "limit", 10, 500)
	if err != nil {
		s.fail(w, err)
		return
	}
	if lat == nil || lng == nil {
		all, err := s.svc.Stations(r.Context(), false)
		if err != nil {
			s.fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"count": len(all), "stations": all})
		return
	}
	radius, err := floatParam(r, "radius_km")
	if err != nil {
		s.fail(w, err)
		return
	}
	rk := 0.0
	if radius != nil {
		rk = *radius
	}
	res, err := s.svc.NearbyStations(r.Context(), *lat, *lng, rk, limit)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"count": len(res), "stations": res})
}

func (s *Server) getStation(w http.ResponseWriter, r *http.Request) {
	st, err := s.svc.Station(r.Context(), r.PathValue("code"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// waterParams reads radius_km and cameras for the water endpoints.
func waterParams(r *http.Request) (float64, int, error) {
	radius, err := floatParam(r, "radius_km")
	if err != nil {
		return 0, 0, err
	}
	if radius != nil && (*radius <= 0 || *radius > 20) {
		return 0, 0, fmt.Errorf("%w: radius_km must be above 0 and at most 20", apperr.ErrBadRequest)
	}
	cams, err := intParam(r, "cameras", 3, 10)
	if err != nil {
		return 0, 0, err
	}
	rk := 0.0
	if radius != nil {
		rk = *radius
	}
	return rk, cams, nil
}

func (s *Server) getWaterContext(w http.ResponseWriter, r *http.Request) {
	rk, cams, err := waterParams(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	out, err := s.svc.WaterContext(r.Context(), r.PathValue("code"), caller(r), rk, cams)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) floodWatch(w http.ResponseWriter, r *http.Request) {
	rk, cams, err := waterParams(r)
	if err != nil {
		s.fail(w, err)
		return
	}
	out, err := s.svc.FloodWatch(r.Context(), caller(r), rk, cams)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"count": len(out), "stations": out, "notice": service.Notice})
}

func (s *Server) serveFrame(w http.ResponseWriter, r *http.Request) {
	source, id, file := r.PathValue("source"), r.PathValue("id"), r.PathValue("file")
	for _, seg := range []string{source, id, file} {
		if !segmentRe.MatchString(seg) || strings.Contains(seg, "..") {
			writeError(w, http.StatusBadRequest, "invalid frame path")
			return
		}
	}
	if !strings.HasSuffix(file, ".jpg") {
		writeError(w, http.StatusBadRequest, "invalid frame path")
		return
	}
	path := filepath.Join(s.framesRoot, source, id, file)
	if _, err := os.Stat(path); err != nil {
		writeError(w, http.StatusNotFound, "frame not found (it may have been pruned)")
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=3600")
	http.ServeFile(w, r, path)
}

// tools describes the endpoints as function-calling tools for the AI core.
func (s *Server) tools(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"notice": service.Notice,
		"tools": []map[string]any{
			{
				"name":        "search_cameras",
				"description": "Find public Bangkok cameras by place words (Thai or English) and/or near a point. Returns camera keys.",
				"http":        "GET /v1/cameras?q={q}&lat={lat}&lng={lng}&radius_km={radius_km}&limit={limit}",
				"parameters": map[string]any{"type": "object", "properties": map[string]any{
					"q":         map[string]any{"type": "string", "description": "place words, e.g. สีลม or Rama 9"},
					"lat":       map[string]any{"type": "number"},
					"lng":       map[string]any{"type": "number"},
					"radius_km": map[string]any{"type": "number"},
					"limit":     map[string]any{"type": "integer", "minimum": 1, "maximum": 600},
				}},
			},
			{
				"name":        "get_camera_context",
				"description": "Latest frame of one camera plus water-level stations within radius_km. Use the frame URL as the image input for analysis.",
				"http":        "GET /v1/cameras/{key}/context?radius_km={radius_km}",
				"parameters": map[string]any{"type": "object", "required": []string{"key"}, "properties": map[string]any{
					"key":       map[string]any{"type": "string", "description": "camera key such as bmatraffic:603"},
					"radius_km": map[string]any{"type": "number", "default": 3},
				}},
			},
			{
				"name":        "get_water_levels",
				"description": "Water-level stations near a point with level, warning and critical thresholds in metres.",
				"http":        "GET /v1/water-stations?lat={lat}&lng={lng}&radius_km={radius_km}&limit={limit}",
				"parameters": map[string]any{"type": "object", "required": []string{"lat", "lng"}, "properties": map[string]any{
					"lat": map[string]any{"type": "number"}, "lng": map[string]any{"type": "number"},
					"radius_km": map[string]any{"type": "number"}, "limit": map[string]any{"type": "integer"},
				}},
			},
			{
				"name":        "get_water_station_context",
				"description": "One water-level station with its flood level and the latest frames of the street cameras around it.",
				"http":        "GET /v1/water-stations/{code}/context?radius_km={radius_km}&cameras={cameras}",
				"parameters": map[string]any{"type": "object", "required": []string{"code"}, "properties": map[string]any{
					"code":      map[string]any{"type": "string", "description": "station code such as WL.SRE.01"},
					"radius_km": map[string]any{"type": "number", "default": 1},
					"cameras":   map[string]any{"type": "integer", "default": 3, "maximum": 10},
				}},
			},
			{
				"name":        "flood_watch",
				"description": "Every water-level station at warning or critical level, worst first, each with the latest frames of nearby street cameras.",
				"http":        "GET /v1/flood-watch?radius_km={radius_km}&cameras={cameras}",
				"parameters": map[string]any{"type": "object", "properties": map[string]any{
					"radius_km": map[string]any{"type": "number", "default": 1},
					"cameras":   map[string]any{"type": "integer", "default": 3, "maximum": 10},
				}},
			},
		},
	})
}
