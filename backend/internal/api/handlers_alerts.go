package api

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"thaione/backend/internal/alerts"
	"thaione/backend/internal/cctvai"
	"thaione/backend/internal/model"
)

const (
	alertListLimit     = 50
	maxPlaceRunes      = 40
	frameCacheSeconds  = "30"
	subscribeTimeout   = 8 * time.Second
	adminRunTimeout    = 150 * time.Second
	cameraSearchPrefix = "แยก"
)

var cameraKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,120}$`)

var (
	errCCTVUnavailable = &apiError{Status: http.StatusServiceUnavailable, Code: "cctv_unavailable", Message: "ระบบกล้อง (cctv-ai) ไม่พร้อมใช้งานชั่วคราว"}
	errNoCamera        = &apiError{Status: http.StatusNotFound, Code: "camera_not_found", Message: "ไม่พบกล้องสาธารณะของสถานที่นี้ ลองระบุชื่อถนนหรือแยกใกล้เคียง"}
)

// CCTVService is the cctv-ai client as the HTTP layer uses it.
type CCTVService interface {
	SearchCameras(ctx context.Context, q string, limit int) ([]cctvai.Camera, error)
	Frame(ctx context.Context, key string) ([]byte, error)
	Check(ctx context.Context) error
}

// AlertService runs the alert watcher.
type AlertService interface {
	RunOnce(ctx context.Context) alerts.Result
	OnObservation(ctx context.Context, o model.CCTVObservation) []model.Alert
}

// handleFrame proxies a camera's latest JPEG from cctv-ai.
func (s *Server) handleFrame(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	if !cameraKeyPattern.MatchString(key) {
		s.writeError(w, r, badRequest("validation_failed", "รหัสกล้องไม่ถูกต้อง", "key"))
		return
	}
	if s.CCTV == nil {
		s.writeError(w, r, errCCTVUnavailable)
		return
	}
	jpeg, err := s.CCTV.Frame(r.Context(), key)
	switch {
	case errors.Is(err, cctvai.ErrNotFound):
		s.writeError(w, r, errNotFound)
		return
	case err != nil:
		s.log.Warn("cctv frame", "camera", key, "err", err)
		s.writeError(w, r, errCCTVUnavailable)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "public, max-age="+frameCacheSeconds)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(jpeg)
}

// handleListAlerts returns the user's alerts plus public ones; without a token, public only.
func (s *Server) handleListAlerts(w http.ResponseWriter, r *http.Request) {
	user, err := s.optionalUser(r, false)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	var uid *int64
	if user != nil {
		uid = &user.ID
	}
	items, err := s.Store.ListAlerts(r.Context(), uid, alertListLimit)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	for i := range items {
		items[i].FrameURL = model.FrameURL(items[i].CameraKey)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

type subscriptionRequest struct {
	Place string `json:"place"`
}

// handleCreateSubscription follows a place after resolving it to a cctv-ai camera.
func (s *Server) handleCreateSubscription(w http.ResponseWriter, r *http.Request, u model.User) {
	var req subscriptionRequest
	if err := decodeJSON(w, r, &req, false); err != nil {
		s.writeError(w, r, err)
		return
	}
	place := strings.Join(strings.Fields(req.Place), " ")
	if n := utf8.RuneCountInString(place); n < 2 || n > maxPlaceRunes {
		s.writeError(w, r, badRequest("validation_failed", "ช่อง place: ต้องยาว 2 ถึง 40 ตัวอักษร", "place"))
		return
	}
	cam, err := s.resolveCamera(r.Context(), place)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	sub, err := s.Store.CreateSubscription(r.Context(), u.ID, place, cam.Key)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, sub)
}

func (s *Server) resolveCamera(ctx context.Context, place string) (cctvai.Camera, error) {
	if s.CCTV == nil {
		return cctvai.Camera{}, errCCTVUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, subscribeTimeout)
	defer cancel()
	cams, err := s.CCTV.SearchCameras(ctx, place, 1)
	if err == nil && len(cams) == 0 {
		if short, ok := strings.CutPrefix(place, cameraSearchPrefix); ok && strings.TrimSpace(short) != "" {
			cams, err = s.CCTV.SearchCameras(ctx, strings.TrimSpace(short), 1)
		}
	}
	if err != nil {
		s.log.Warn("resolve camera", "place", place, "err", err)
		return cctvai.Camera{}, errCCTVUnavailable
	}
	if len(cams) == 0 {
		return cctvai.Camera{}, errNoCamera
	}
	return cams[0], nil
}

func (s *Server) handleListSubscriptions(w http.ResponseWriter, r *http.Request, u model.User) {
	items, err := s.Store.ListSubscriptions(r.Context(), u.ID)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleDeleteSubscription(w http.ResponseWriter, r *http.Request, u model.User) {
	id, err := pathID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if err := s.Store.DeleteSubscription(r.Context(), u.ID, id); err != nil {
		s.writeError(w, r, storeErr(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleReadAlert(w http.ResponseWriter, r *http.Request, u model.User) {
	id, err := pathID(r)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if err := s.Store.MarkAlertRead(r.Context(), u.ID, id); err != nil {
		s.writeError(w, r, storeErr(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"id": id, "read": true})
}

// handleAdminRunAlerts runs one watcher pass now (demo and operations).
func (s *Server) handleAdminRunAlerts(w http.ResponseWriter, r *http.Request, _ model.User) {
	if s.Alerts == nil {
		s.writeError(w, r, errCCTVUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), adminRunTimeout)
	defer cancel()
	writeJSON(w, http.StatusOK, s.Alerts.RunOnce(ctx))
}
