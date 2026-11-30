package api

import (
	"crypto/subtle"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"thaione/backend/internal/model"
)

var congestionLevels = map[string]bool{"low": true, "medium": true, "high": true, "severe": true}

// cctvInput mirrors the published schema exactly; unknown fields are rejected (FR4.3).
type cctvInput struct {
	CameraID        *string           `json:"camera_id"`
	LocationName    *string           `json:"location_name"`
	Lat             *float64          `json:"lat"`
	Lng             *float64          `json:"lng"`
	ObservedAt      *string           `json:"observed_at"`
	VehicleCount    *int              `json:"vehicle_count"`
	PersonCount     *int              `json:"person_count"`
	CongestionLevel *string           `json:"congestion_level"`
	Events          []model.CCTVEvent `json:"events"`
}

func (s *Server) handleCreateObservation(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("X-API-Key")
	if key == "" || subtle.ConstantTimeCompare([]byte(key), []byte(s.CCTVAPIKey)) != 1 {
		s.writeError(w, r, errBadAPIKey)
		return
	}
	var in cctvInput
	if err := decodeJSON(w, r, &in, true); err != nil {
		s.writeError(w, r, err)
		return
	}
	obs, err := in.validate()
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	saved, err := s.Store.InsertObservation(r.Context(), obs)
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	if s.Alerts != nil {
		if created := s.Alerts.OnObservation(r.Context(), saved); len(created) > 0 {
			s.log.Info("alerts from cctv ingest", "camera", saved.CameraID, "level", saved.CongestionLevel, "created", len(created))
		}
	}
	writeJSON(w, http.StatusCreated, saved)
}

func (in cctvInput) validate() (model.CCTVObservation, error) {
	missing := func(field string) error {
		return badRequest("validation_failed", "ต้องมีช่อง "+field, field)
	}
	invalid := func(field, msg string) error {
		return badRequest("validation_failed", "ช่อง "+field+": "+msg, field)
	}
	switch {
	case in.CameraID == nil || strings.TrimSpace(*in.CameraID) == "":
		return model.CCTVObservation{}, missing("camera_id")
	case in.LocationName == nil || strings.TrimSpace(*in.LocationName) == "":
		return model.CCTVObservation{}, missing("location_name")
	case in.Lat == nil:
		return model.CCTVObservation{}, missing("lat")
	case in.Lng == nil:
		return model.CCTVObservation{}, missing("lng")
	case in.ObservedAt == nil:
		return model.CCTVObservation{}, missing("observed_at")
	case in.VehicleCount == nil:
		return model.CCTVObservation{}, missing("vehicle_count")
	case in.PersonCount == nil:
		return model.CCTVObservation{}, missing("person_count")
	case in.CongestionLevel == nil:
		return model.CCTVObservation{}, missing("congestion_level")
	}
	observedAt, err := time.Parse(time.RFC3339, *in.ObservedAt)
	switch {
	case utf8.RuneCountInString(*in.CameraID) > 100:
		return model.CCTVObservation{}, invalid("camera_id", "ยาวเกิน 100 ตัวอักษร")
	case utf8.RuneCountInString(*in.LocationName) > 200:
		return model.CCTVObservation{}, invalid("location_name", "ยาวเกิน 200 ตัวอักษร")
	case *in.Lat < -90 || *in.Lat > 90:
		return model.CCTVObservation{}, invalid("lat", "ต้องอยู่ระหว่าง -90 ถึง 90")
	case *in.Lng < -180 || *in.Lng > 180:
		return model.CCTVObservation{}, invalid("lng", "ต้องอยู่ระหว่าง -180 ถึง 180")
	case err != nil:
		return model.CCTVObservation{}, invalid("observed_at", "ต้องเป็นเวลา RFC3339 เช่น 2026-11-30T10:15:00+07:00")
	case *in.VehicleCount < 0:
		return model.CCTVObservation{}, invalid("vehicle_count", "ต้องไม่ติดลบ")
	case *in.PersonCount < 0:
		return model.CCTVObservation{}, invalid("person_count", "ต้องไม่ติดลบ")
	case !congestionLevels[*in.CongestionLevel]:
		return model.CCTVObservation{}, invalid("congestion_level", "ต้องเป็น low, medium, high หรือ severe")
	case len(in.Events) > 50:
		return model.CCTVObservation{}, invalid("events", "ไม่เกิน 50 รายการ")
	}
	for _, e := range in.Events {
		if strings.TrimSpace(e.Type) == "" || utf8.RuneCountInString(e.Type) > 50 || utf8.RuneCountInString(e.Description) > 500 {
			return model.CCTVObservation{}, invalid("events", "แต่ละรายการต้องมี type (ไม่เกิน 50) และ description ไม่เกิน 500 ตัวอักษร")
		}
	}
	return model.CCTVObservation{
		CameraID: strings.TrimSpace(*in.CameraID), LocationName: strings.TrimSpace(*in.LocationName),
		Lat: *in.Lat, Lng: *in.Lng, ObservedAt: observedAt,
		VehicleCount: *in.VehicleCount, PersonCount: *in.PersonCount,
		CongestionLevel: *in.CongestionLevel, Events: in.Events,
	}, nil
}

func (s *Server) handleLatestObservations(w http.ResponseWriter, r *http.Request) {
	items, err := s.Store.LatestObservations(r.Context())
	if err != nil {
		s.writeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
