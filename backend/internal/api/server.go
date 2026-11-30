// Package api is the HTTP layer of the ThaiOne core API under /api/v1.
package api

import (
	"context"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"thaione/backend/internal/ai"
	"thaione/backend/internal/auth"
	"thaione/backend/internal/model"
	"thaione/backend/internal/sealbox"
)

// Store is the persistence the handlers use.
type Store interface {
	Ping(ctx context.Context) error
	LoginUser(ctx context.Context, phone, name string) (model.User, error)
	LoginByNationalID(ctx context.Context, lookup, sealed, name, nameEn string) (model.User, bool, error)
	FindByNationalID(ctx context.Context, lookup string) (model.User, error)
	GetUser(ctx context.Context, id int64) (model.User, error)
	SaveChatMessage(ctx context.Context, userID int64, sessionID string, msg model.ChatMessage) error
	ChatHistory(ctx context.Context, userID int64, sessionID string, limit int) ([]model.ChatMessage, error)
	ChatSessions(ctx context.Context, userID int64, limit int) ([]model.ChatSession, error)
	InsertObservation(ctx context.Context, o model.CCTVObservation) (model.CCTVObservation, error)
	LatestObservations(ctx context.Context) ([]model.CCTVObservation, error)
	ListForms(ctx context.Context) ([]model.FormTemplate, error)
	GetForm(ctx context.Context, id int64) (model.FormTemplate, error)
	CreateSubmission(ctx context.Context, userID, templateID int64, data model.FormData) (model.Submission, error)
	GetSubmission(ctx context.Context, id int64) (model.Submission, error)
	ListSubmissions(ctx context.Context, userID int64) ([]model.Submission, error)
	CreateRequest(ctx context.Context, userID, submissionID int64, service string, now time.Time) (model.Request, error)
	ListRequests(ctx context.Context, userID int64) ([]model.Request, error)
	GetRequest(ctx context.Context, id int64) (model.RequestDetail, error)
	ListAdminRequests(ctx context.Context, status string) ([]model.AdminRequest, error)
	UpdateRequestStatus(ctx context.Context, id, staffID int64, to, note string, now time.Time) (model.Request, error)
	CreateSubscription(ctx context.Context, userID int64, place, cameraKey string) (model.AlertSubscription, error)
	ListSubscriptions(ctx context.Context, userID int64) ([]model.AlertSubscription, error)
	DeleteSubscription(ctx context.Context, userID, id int64) error
	ListAlerts(ctx context.Context, userID *int64, limit int) ([]model.Alert, error)
	MarkAlertRead(ctx context.Context, userID, id int64) error
}

// Assistant answers chat turns.
type Assistant interface {
	Run(ctx context.Context, in ai.Input, emit ai.Emitter) (ai.Output, error)
}

// HealthChecker reports whether the AI model is ready.
type HealthChecker interface {
	Check(ctx context.Context) error
}

// Deps are the server's collaborators.
type Deps struct {
	Store     Store
	Assistant Assistant
	AIHealth  HealthChecker
	CCTV      CCTVService  // optional: frames, subscriptions and the cctv_ai health check
	Alerts    AlertService // optional: alert watcher
	Tokens    *auth.Issuer
	// CardReader and IDVault enable POST /auth/id-card; nil disables it.
	CardReader CardReader
	IDVault    *auth.IDVault
	CCTVAPIKey string
	// Kiosk and Seal enable the kiosk endpoints; both nil turns them off.
	Kiosk KioskStore
	Seal  *sealbox.Box
	// TTS reads answers aloud (POST /tts); nil answers 503.
	TTS        Speaker
	WebOrigins []string
	Log        *slog.Logger
	Now        func() time.Time
}

// Server holds the handlers.
type Server struct {
	Deps
	log      *slog.Logger
	sessions *sessionStore
	ttsLimit *rateLimiter
}

// New builds the HTTP handler.
func New(d Deps) http.Handler {
	if d.Now == nil {
		d.Now = time.Now
	}
	s := &Server{Deps: d, log: d.Log, sessions: newSessionStore(1000, time.Hour), ttsLimit: newRateLimiter(ttsPerMinute, time.Minute)}
	mux := http.NewServeMux()
	s.routes(mux)
	return s.recoverPanics(s.cors(mux))
}

func (s *Server) routes(mux *http.ServeMux) {
	const p = "/api/v1"
	mux.HandleFunc("GET "+p+"/health", s.handleHealth)
	mux.HandleFunc("POST "+p+"/auth/login", s.handleLogin)
	mux.HandleFunc("POST "+p+"/auth/id-card", s.handleIDCardScan)
	mux.HandleFunc("POST "+p+"/auth/id-card/confirm", s.handleIDCardConfirm)
	mux.HandleFunc("GET "+p+"/me", s.withUser(s.handleMe))
	mux.HandleFunc("POST "+p+"/chat", s.handleChat)
	mux.HandleFunc("GET "+p+"/chat/history", s.withUser(s.handleChatHistory))
	mux.HandleFunc("POST "+p+"/tts", s.handleTTS)
	mux.HandleFunc("GET "+p+"/chat/sessions", s.withUser(s.handleChatSessions))
	mux.HandleFunc("POST "+p+"/cctv/observations", s.handleCreateObservation)
	mux.HandleFunc("GET "+p+"/cctv/observations/latest", s.handleLatestObservations)
	mux.HandleFunc("GET "+p+"/cctv/frames/{key}", s.handleFrame)
	mux.HandleFunc("GET "+p+"/alerts", s.handleListAlerts)
	mux.HandleFunc("POST "+p+"/alerts/subscriptions", s.withUser(s.handleCreateSubscription))
	mux.HandleFunc("GET "+p+"/alerts/subscriptions", s.withUser(s.handleListSubscriptions))
	mux.HandleFunc("DELETE "+p+"/alerts/subscriptions/{id}", s.withUser(s.handleDeleteSubscription))
	mux.HandleFunc("POST "+p+"/alerts/{id}/read", s.withUser(s.handleReadAlert))
	mux.HandleFunc("GET "+p+"/admin/alerts/run", s.withStaff(s.handleAdminRunAlerts))
	mux.HandleFunc("GET "+p+"/forms", s.handleListForms)
	mux.HandleFunc("GET "+p+"/forms/{id}", s.handleGetForm)
	mux.HandleFunc("POST "+p+"/submissions", s.withUser(s.handleCreateSubmission))
	mux.HandleFunc("GET "+p+"/submissions", s.withUser(s.handleListSubmissions))
	mux.HandleFunc("GET "+p+"/submissions/{id}", s.withUser(s.handleGetSubmission))
	mux.HandleFunc("GET "+p+"/submissions/{id}/document", s.withUserOrQueryToken(s.handleDocument))
	mux.HandleFunc("POST "+p+"/requests", s.withUser(s.handleCreateRequest))
	mux.HandleFunc("GET "+p+"/requests", s.withUser(s.handleListRequests))
	mux.HandleFunc("GET "+p+"/requests/{id}", s.withUser(s.handleGetRequest))
	mux.HandleFunc("GET "+p+"/admin/requests", s.withStaff(s.handleAdminListRequests))
	mux.HandleFunc("PATCH "+p+"/admin/requests/{id}/status", s.withStaff(s.handleAdminUpdateStatus))
	s.kioskRoutes(mux, p)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, &apiError{Code: "not_found", Message: "ไม่พบ endpoint นี้"})
	})
}

// cors allows the configured web origins.
func (s *Server) cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && slices.Contains(s.WebOrigins, origin) {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Vary", "Origin")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-API-Key")
			h.Set("Access-Control-Max-Age", "600")
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// recoverPanics turns a panic into a JSON 500 without leaking the stack (NFR3).
func (s *Server) recoverPanics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				if v == http.ErrAbortHandler {
					panic(v)
				}
				s.log.Error("panic", "path", r.URL.Path, "value", v)
				writeJSON(w, http.StatusInternalServerError, &apiError{Code: "internal_error", Message: "ระบบขัดข้อง กรุณาลองใหม่"})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type userHandler func(w http.ResponseWriter, r *http.Request, u model.User)

// optionalUser returns nil when no token is sent and an error for a bad token.
func (s *Server) optionalUser(r *http.Request, allowQuery bool) (*model.User, error) {
	token := auth.BearerToken(r.Header.Get("Authorization"))
	if token == "" && allowQuery {
		token = strings.TrimSpace(r.URL.Query().Get("token"))
	}
	if token == "" {
		return nil, nil
	}
	id, err := s.Tokens.Verify(token)
	if err != nil {
		return nil, errUnauthorized
	}
	u, err := s.Store.GetUser(r.Context(), id)
	if err != nil {
		return nil, errUnauthorized
	}
	s.revealNationalID(&u)
	return &u, nil
}

func (s *Server) requireUser(next userHandler, allowQuery bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, err := s.optionalUser(r, allowQuery)
		if err != nil {
			s.writeError(w, r, err)
			return
		}
		if u == nil {
			s.writeError(w, r, errUnauthorized)
			return
		}
		next(w, r, *u)
	}
}

func (s *Server) withUser(next userHandler) http.HandlerFunc { return s.requireUser(next, false) }

func (s *Server) withUserOrQueryToken(next userHandler) http.HandlerFunc {
	return s.requireUser(next, true)
}

// withStaff allows only the staff role (FR2.3).
func (s *Server) withStaff(next userHandler) http.HandlerFunc {
	return s.withUser(func(w http.ResponseWriter, r *http.Request, u model.User) {
		if !u.IsStaff() {
			s.writeError(w, r, errForbidden)
			return
		}
		next(w, r, u)
	})
}
