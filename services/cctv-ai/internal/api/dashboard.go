package api

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

//go:embed dashboard.html
var dashboardHTML []byte

//go:embed static
var staticFiles embed.FS

// The pages hold no data of their own; they send the API key on their calls.
const pageCSP = "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
	"font-src https://fonts.gstatic.com; script-src 'self' 'unsafe-inline'; connect-src 'self'"

// publicPath reports paths served without the API key: the pages and their static files.
func publicPath(p string) bool {
	return p == "/" || p == "/healthz" || p == "/map" || strings.HasPrefix(p, "/map/static/")
}

func pageHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", pageCSP)
}

// dashboard serves the one-page view of every source, camera and water station.
func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	pageHeaders(w)
	_, _ = w.Write(dashboardHTML)
}

// mapPage serves the 3D map of Thailand.
func (s *Server) mapPage(w http.ResponseWriter, r *http.Request) {
	page, err := staticFiles.ReadFile("static/map.html")
	if err != nil {
		s.fail(w, err)
		return
	}
	pageHeaders(w)
	_, _ = w.Write(page)
}

// staticHandler serves the map's province shapes and the vendored Three.js.
func staticHandler() http.Handler {
	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err) // the embed path is fixed at build time
	}
	files := http.StripPrefix("/map/static/", http.FileServerFS(sub))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") || strings.HasSuffix(r.URL.Path, ".html") {
			http.NotFound(w, r) // no directory listings, and map.html only via /map
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=3600")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		files.ServeHTTP(w, r)
	})
}

func (s *Server) sources(w http.ResponseWriter, r *http.Request) {
	stats, unusable, err := s.svc.Sources(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sources": stats, "unusable": unusable, "warmer": s.svc.WarmStatus()})
}

func (s *Server) stationTable(w http.ResponseWriter, r *http.Request) {
	rows, err := s.svc.StationRows(r.Context())
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"count": len(rows), "stations": rows})
}
