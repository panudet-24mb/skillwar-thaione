// Package alerts tells users about live conditions at places they follow,
// such as "ตอนนี้อโศกรถติดนะ", and posts public flood alerts (plan Step 17).
package alerts

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"thaione/backend/internal/ai"
	"thaione/backend/internal/cctvai"
	"thaione/backend/internal/model"
)

// DedupeWindow suppresses a repeat alert for the same recipient, place and level.
const DedupeWindow = 30 * time.Minute

// FirstRunDelay is how long after start the watcher makes its first pass.
const FirstRunDelay = 20 * time.Second

// Store is the persistence the watcher uses.
type Store interface {
	AllSubscriptions(ctx context.Context) ([]model.AlertSubscription, error)
	RecentAlertExists(ctx context.Context, userID *int64, place, level string, since time.Time) (bool, error)
	InsertAlert(ctx context.Context, a model.Alert) (model.Alert, error)
}

// Looker returns a camera's latest frame assessment (ai.Vision).
type Looker interface {
	Look(ctx context.Context, key string) (ai.CameraLook, error)
}

// FloodSource lists water stations at warning or critical level (cctv-ai).
type FloodSource interface {
	FloodWatch(ctx context.Context) ([]cctvai.FloodStation, error)
}

// Result reports one watcher pass.
type Result struct {
	CheckedCameras  int           `json:"checked_cameras"`
	CheckedStations int           `json:"checked_stations"`
	Created         []model.Alert `json:"created"`
	Errors          []string      `json:"errors"`
}

// Service creates alerts.
type Service struct {
	store  Store
	looker Looker
	flood  FloodSource
	log    *slog.Logger
	loc    *time.Location
	Now    func() time.Time

	passMu sync.Mutex
}

// New wires the watcher. looker or flood may be nil (that source is skipped).
func New(store Store, looker Looker, flood FloodSource, log *slog.Logger) *Service {
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		loc = time.FixedZone("ICT", 7*3600)
	}
	return &Service{store: store, looker: looker, flood: flood, log: log, loc: loc, Now: time.Now}
}

// Start runs a pass FirstRunDelay after start and then every interval until ctx ends.
func (s *Service) Start(ctx context.Context, interval time.Duration) {
	go func() {
		timer := time.NewTimer(FirstRunDelay)
		defer timer.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-timer.C:
			}
			res := s.RunOnce(ctx)
			s.log.Info("alert watcher pass", "cameras", res.CheckedCameras, "stations", res.CheckedStations, "created", len(res.Created), "errors", len(res.Errors))
			timer.Reset(interval)
		}
	}()
}

// RunOnce checks every followed camera and the flood watch. Passes never overlap.
func (s *Service) RunOnce(ctx context.Context) Result {
	s.passMu.Lock()
	defer s.passMu.Unlock()
	res := Result{Created: []model.Alert{}, Errors: []string{}}
	s.checkSubscriptions(ctx, &res)
	s.checkFlood(ctx, &res)
	return res
}

func (s *Service) checkSubscriptions(ctx context.Context, res *Result) {
	if s.looker == nil {
		return
	}
	subs, err := s.store.AllSubscriptions(ctx)
	if err != nil {
		res.Errors = append(res.Errors, "subscriptions: "+err.Error())
		return
	}
	byCamera := map[string][]model.AlertSubscription{}
	var order []string
	for _, sub := range subs {
		if sub.CameraKey == "" {
			continue
		}
		if _, ok := byCamera[sub.CameraKey]; !ok {
			order = append(order, sub.CameraKey)
		}
		byCamera[sub.CameraKey] = append(byCamera[sub.CameraKey], sub)
	}
	for _, key := range order {
		look, err := s.looker.Look(ctx, key)
		res.CheckedCameras++
		if err != nil {
			res.Errors = append(res.Errors, "camera "+key+": "+err.Error())
			continue
		}
		if look.Assessment == nil || !IsAlertLevel(look.Assessment.CongestionLevel) {
			continue
		}
		observedAt := look.CapturedAt
		if observedAt.IsZero() {
			observedAt = s.Now()
		}
		for _, sub := range byCamera[key] {
			msg := TrafficMessage(sub.Place, look.Assessment.CongestionLevel, look.Camera.DisplayName(), observedAt.In(s.loc))
			s.notify(ctx, res, userAlert(sub, model.AlertTraffic, look.Assessment.CongestionLevel, msg, observedAt))
		}
	}
}

func (s *Service) checkFlood(ctx context.Context, res *Result) {
	if s.flood == nil {
		return
	}
	stations, err := s.flood.FloodWatch(ctx)
	if err != nil {
		res.Errors = append(res.Errors, "flood-watch: "+err.Error())
		return
	}
	for _, st := range stations {
		res.CheckedStations++
		if st.FloodLevel != cctvai.FloodWarning && st.FloodLevel != cctvai.FloodCritical {
			continue
		}
		observedAt, err := time.Parse(time.RFC3339, st.Station.MeasuredAt)
		if err != nil {
			observedAt = s.Now()
		}
		place := stationPlace(st.Station)
		s.notify(ctx, res, model.Alert{
			Kind: model.AlertFlood, Place: place, Level: st.FloodLevel, ObservedAt: observedAt,
			Message: FloodMessage(place, st.FloodLevel, st.Station.LevelM, observedAt.In(s.loc)),
		})
	}
}

// OnObservation alerts the followers of a place when the CCTV team ingests a high or severe reading.
func (s *Service) OnObservation(ctx context.Context, o model.CCTVObservation) []model.Alert {
	res := Result{Created: []model.Alert{}}
	if !IsAlertLevel(o.CongestionLevel) {
		return res.Created
	}
	subs, err := s.store.AllSubscriptions(ctx)
	if err != nil {
		s.log.Error("alerts for observation", "err", err)
		return res.Created
	}
	for _, sub := range subs {
		if !SubscriptionMatches(sub, o) {
			continue
		}
		msg := TrafficMessage(sub.Place, o.CongestionLevel, o.CameraID+" "+o.LocationName, o.ObservedAt.In(s.loc))
		s.notify(ctx, &res, userAlert(sub, model.AlertTraffic, o.CongestionLevel, msg, o.ObservedAt))
	}
	return res.Created
}

func userAlert(sub model.AlertSubscription, kind, level, msg string, observedAt time.Time) model.Alert {
	uid := sub.UserID
	return model.Alert{UserID: &uid, Kind: kind, Place: sub.Place, Level: level, Message: msg, CameraKey: sub.CameraKey, ObservedAt: observedAt}
}

// notify stores the alert unless the same recipient got this place and level within DedupeWindow.
func (s *Service) notify(ctx context.Context, res *Result, a model.Alert) {
	dup, err := s.store.RecentAlertExists(ctx, a.UserID, a.Place, a.Level, s.Now().Add(-DedupeWindow))
	if err != nil {
		res.Errors = append(res.Errors, "dedupe: "+err.Error())
		return
	}
	if dup {
		return
	}
	saved, err := s.store.InsertAlert(ctx, a)
	if err != nil {
		res.Errors = append(res.Errors, "insert alert: "+err.Error())
		return
	}
	saved.FrameURL = model.FrameURL(saved.CameraKey)
	res.Created = append(res.Created, saved)
}

// IsAlertLevel reports congestion worth an alert.
func IsAlertLevel(level string) bool { return level == "high" || level == "severe" }

// SubscriptionMatches pairs an ingested observation with a followed place.
func SubscriptionMatches(sub model.AlertSubscription, o model.CCTVObservation) bool {
	if sub.CameraKey != "" && sub.CameraKey == o.CameraID {
		return true
	}
	place, loc := strings.ToLower(sub.Place), strings.ToLower(o.LocationName)
	return place != "" && loc != "" && (strings.Contains(loc, place) || strings.Contains(place, loc))
}

// TrafficMessage is the short Thai notice, e.g. "ตอนนี้อโศกรถติดนะ (กล้อง TF-RW-03 อโศก-เพชร 13:05)".
func TrafficMessage(place, level, camera string, at time.Time) string {
	what := "รถติดนะ"
	if level == "severe" {
		what = "รถติดหนักมาก เลี่ยงได้ควรเลี่ยงนะ"
	}
	return fmt.Sprintf("ตอนนี้%s%s (กล้อง %s %s)", place, what, strings.TrimSpace(camera), at.Format("15:04"))
}

// FloodMessage is the short Thai public flood notice.
func FloodMessage(place, level string, levelM *float64, at time.Time) string {
	reading := ""
	if levelM != nil {
		reading = fmt.Sprintf(" %.2f ม.", *levelM)
	}
	if level == cctvai.FloodCritical {
		return fmt.Sprintf("ระดับน้ำ%sวิกฤต ระวังน้ำล้นตลิ่ง (%s%s)", place, at.Format("15:04"), reading)
	}
	return fmt.Sprintf("ระดับน้ำ%sถึงระดับเฝ้าระวัง (%s%s)", place, at.Format("15:04"), reading)
}

func stationPlace(st cctvai.Station) string {
	if st.ShortName != "" {
		return st.ShortName
	}
	if st.NameTH != "" {
		return st.NameTH
	}
	return st.Code
}
