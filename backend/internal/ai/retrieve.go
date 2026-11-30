package ai

import (
	"context"
	"fmt"
	"strings"
	"time"

	"thaione/backend/internal/cctvai"
	"thaione/backend/internal/model"
)

const (
	maxCamerasPerAnswer = 2
	maxFloodStations    = 6
	nearbyStationKM     = 3
)

// CameraView is one camera in the `cctv` SSE event.
type CameraView struct {
	Key        string      `json:"key"`
	NameTH     string      `json:"name_th"`
	Location   string      `json:"location"`
	Lat        float64     `json:"lat"`
	Lng        float64     `json:"lng"`
	FrameURL   string      `json:"frame_url"`
	CapturedAt *time.Time  `json:"captured_at"`
	Stale      bool        `json:"stale"`
	Assessment *Assessment `json:"assessment"`
}

// FloodView is one station in the `flood` SSE event.
type FloodView struct {
	Code       string   `json:"code"`
	NameTH     string   `json:"name_th"`
	FloodLevel string   `json:"flood_level"`
	LevelM     *float64 `json:"level_m"`
	WarningM   *float64 `json:"warning_m"`
	CriticalM  *float64 `json:"critical_m"`
	MeasuredAt string   `json:"measured_at"`
}

// Retrieved is the output of step 2.
type Retrieved struct {
	Handbook        []model.HandbookEntry
	HandbookUsed    bool
	Cameras         []CameraLook
	Observations    []model.CCTVObservation
	CamerasDown     bool
	Flood           []FloodView
	FloodRequested  bool
	FloodDown       bool
	Forms           []model.FormTemplate
	TrafficAsked    bool
	PlaceWithoutCam bool
}

// Sources returns the handbook citations.
func (r Retrieved) Sources() []model.Source {
	sources := make([]model.Source, 0, len(r.Handbook))
	for _, e := range r.Handbook {
		sources = append(sources, e.ToSource())
	}
	return sources
}

// CameraViews renders the looked-at cameras for the client.
func (r Retrieved) CameraViews() []CameraView {
	views := make([]CameraView, 0, len(r.Cameras))
	for _, l := range r.Cameras {
		v := CameraView{Key: l.Camera.Key, NameTH: l.Camera.DisplayName(), Location: l.Camera.Location,
			Lat: l.Camera.Lat, Lng: l.Camera.Lng, FrameURL: model.FrameURL(l.Camera.Key), Stale: l.Stale, Assessment: l.Assessment}
		if !l.CapturedAt.IsZero() {
			t := l.CapturedAt
			v.CapturedAt = &t
		}
		views = append(views, v)
	}
	return views
}

// retrieve runs step 2: each intent reads its own sources (plan Step 16).
func (a *Assistant) retrieve(ctx context.Context, c Classification, msg string, tr *tracer) Retrieved {
	var r Retrieved
	if c.Has(IntentGov) || c.Has(IntentGeneral) {
		a.retrieveHandbook(ctx, msg, tr, &r)
	}
	if c.Has(IntentTraffic) {
		a.retrieveTraffic(ctx, c.Place, tr, &r)
	}
	if c.Has(IntentFlood) {
		a.retrieveFlood(ctx, c.Place, tr, &r)
	}
	if c.Has(IntentForm) {
		a.retrieveForms(ctx, tr, &r)
	}
	return r
}

func (a *Assistant) retrieveHandbook(ctx context.Context, msg string, tr *tracer, r *Retrieved) {
	span := tr.start(stepRetrieve, "ค้นคู่มือประชาชน (handbook)", map[string]any{"source": "handbook"})
	r.HandbookUsed = true
	entries, err := a.kb.SearchHandbook(ctx, SearchQuery(msg), SourceLimit, MinSourceScore)
	if err != nil {
		a.log.Error("handbook search failed", "err", err)
		span.fail("ค้นคู่มือไม่สำเร็จ", nil)
		return
	}
	r.Handbook = entries
	span.done(fmt.Sprintf("handbook: %d รายการ", len(entries)), map[string]any{"source": "handbook", "count": len(entries)})
}

func (a *Assistant) retrieveTraffic(ctx context.Context, place string, tr *tracer, r *Retrieved) {
	r.TrafficAsked = true
	all, matched := a.observationsFor(ctx, place, tr)
	degraded := matched
	if len(degraded) == 0 {
		degraded = all
	}
	if place == "" {
		r.Observations = limitObservations(all)
		return
	}
	if a.cctv == nil || a.vision == nil {
		r.CamerasDown = true
		r.Observations = limitObservations(degraded)
		tr.instant(stepRetrieve, statusError, "กล้องสดใช้งานไม่ได้ (ไม่ได้ตั้งค่า cctv-ai)", map[string]any{"source": "cctv-ai"})
		return
	}
	span := tr.start(stepRetrieve, "ค้นกล้อง cctv-ai: "+place, map[string]any{"source": "cctv-ai", "place": place})
	cams, err := a.searchCameras(ctx, place, maxCamerasPerAnswer)
	if err != nil {
		a.log.Warn("cctv-ai search", "err", err)
		r.CamerasDown = true
		r.Observations = limitObservations(degraded)
		span.fail("cctv-ai ไม่พร้อม ใช้ observation ใน DB แทน", map[string]any{"source": "cctv-ai"})
		return
	}
	span.done(fmt.Sprintf("พบกล้อง %d ตัว", len(cams)), map[string]any{"source": "cctv-ai", "cameras": cameraKeys(cams)})
	if len(cams) == 0 {
		r.PlaceWithoutCam = true
	}
	for _, cam := range cams {
		a.lookCamera(ctx, cam, tr, r)
	}
	if r.CamerasDown && len(r.Cameras) == 0 {
		r.Observations = limitObservations(degraded)
		return
	}
	r.Observations = excludeLooked(matched, r.Cameras)
}

func (a *Assistant) lookCamera(ctx context.Context, cam cctvai.Camera, tr *tracer, r *Retrieved) {
	span := tr.start(stepRetrieve, "ดูภาพล่าสุดและวิเคราะห์ด้วย vision: "+cam.DisplayName(), map[string]any{"source": "vision", "camera": cam.Key})
	look, err := a.vision.Look(ctx, cam.Key)
	if err != nil {
		a.log.Warn("cctv-ai camera context", "camera", cam.Key, "err", err)
		r.CamerasDown = true
		span.fail("ดึงภาพจากกล้องไม่สำเร็จ", map[string]any{"source": "vision", "camera": cam.Key})
		return
	}
	if look.Camera.NameTH == "" {
		look.Camera = cam
	}
	r.Cameras = append(r.Cameras, look)
	if look.Assessment == nil {
		span.fail("วิเคราะห์ภาพไม่สำเร็จ: "+look.AssessError, map[string]any{"source": "vision", "camera": cam.Key})
		return
	}
	as := look.Assessment
	span.done(fmt.Sprintf("%s: congestion=%s vehicles≈%d water=%t", cam.DisplayName(), as.CongestionLevel, as.VehicleEstimate, as.StandingWater),
		map[string]any{"source": "vision", "camera": cam.Key, "assessment": as})
}

// searchCameras retries without a road or junction prefix ("แยกอโศก" to "อโศก").
func (a *Assistant) searchCameras(ctx context.Context, place string, limit int) ([]cctvai.Camera, error) {
	cams, err := a.cctv.SearchCameras(ctx, place, limit)
	if err != nil || len(cams) > 0 {
		return cams, err
	}
	for _, prefix := range []string{"แยก", "ถนน", "ถ.", "สะพาน", "ซอย"} {
		if short, ok := strings.CutPrefix(place, prefix); ok && cleanPlace(short) != "" {
			return a.cctv.SearchCameras(ctx, strings.TrimSpace(short), limit)
		}
	}
	return cams, nil
}

func (a *Assistant) observationsFor(ctx context.Context, place string, tr *tracer) (all, matched []model.CCTVObservation) {
	span := tr.start(stepRetrieve, "อ่าน observation ล่าสุดใน DB", map[string]any{"source": "db"})
	obs, err := a.kb.LatestObservations(ctx)
	if err != nil {
		a.log.Error("latest cctv failed", "err", err)
		span.fail("อ่าน observation ไม่สำเร็จ", nil)
		return nil, nil
	}
	matched = matchObservations(obs, place)
	span.done(fmt.Sprintf("observation: %d จุด (ตรงสถานที่ %d)", len(obs), len(matched)), map[string]any{"source": "db", "count": len(obs), "matched": len(matched)})
	return obs, matched
}

// matchObservations keeps rows whose location names the place; with no place, all rows.
func matchObservations(obs []model.CCTVObservation, place string) []model.CCTVObservation {
	if place == "" {
		return obs
	}
	p := strings.ToLower(place)
	var out []model.CCTVObservation
	for _, o := range obs {
		loc := strings.ToLower(o.LocationName)
		if loc != "" && (strings.Contains(loc, p) || strings.Contains(p, loc)) {
			out = append(out, o)
		}
	}
	return out
}

func excludeLooked(obs []model.CCTVObservation, looks []CameraLook) []model.CCTVObservation {
	var out []model.CCTVObservation
	for _, o := range obs {
		seen := false
		for _, l := range looks {
			if o.CameraID == l.Camera.Key && o.Source == model.SourceVision {
				seen = true
			}
		}
		if !seen {
			out = append(out, o)
		}
	}
	return limitObservations(out)
}

func limitObservations(obs []model.CCTVObservation) []model.CCTVObservation {
	if len(obs) > maxCCTVInPrompt {
		return obs[:maxCCTVInPrompt]
	}
	if obs == nil {
		return []model.CCTVObservation{}
	}
	return obs
}

func (a *Assistant) retrieveFlood(ctx context.Context, place string, tr *tracer, r *Retrieved) {
	r.FloodRequested = true
	if a.cctv == nil {
		r.FloodDown = true
		tr.instant(stepRetrieve, statusError, "ข้อมูลระดับน้ำใช้งานไม่ได้ (ไม่ได้ตั้งค่า cctv-ai)", map[string]any{"source": "flood"})
		return
	}
	var views []FloodView
	if place != "" {
		views = append(views, a.nearbyStations(ctx, place, tr, r)...)
	}
	span := tr.start(stepRetrieve, "flood-watch: สถานีที่เฝ้าระวังหรือวิกฤต", map[string]any{"source": "flood-watch"})
	watch, err := a.cctv.FloodWatch(ctx)
	if err != nil {
		a.log.Warn("cctv-ai flood-watch", "err", err)
		r.FloodDown = true
		span.fail("flood-watch ไม่พร้อม", map[string]any{"source": "flood-watch"})
	} else {
		for _, w := range watch {
			views = append(views, floodView(w.Station, w.FloodLevel))
		}
		span.done(fmt.Sprintf("flood-watch: %d สถานี", len(watch)), map[string]any{"source": "flood-watch", "count": len(watch)})
	}
	r.Flood = dedupeStations(views)
}

func (a *Assistant) nearbyStations(ctx context.Context, place string, tr *tracer, r *Retrieved) []FloodView {
	for _, l := range r.Cameras {
		if len(l.Stations) > 0 {
			return stationViews(l.Stations)
		}
	}
	span := tr.start(stepRetrieve, "สถานีวัดน้ำใกล้ "+place, map[string]any{"source": "water-stations", "place": place})
	cams, err := a.searchCameras(ctx, place, 1)
	if err != nil || len(cams) == 0 {
		span.fail("ไม่พบตำแหน่งของ "+place, map[string]any{"source": "water-stations"})
		return nil
	}
	sts, err := a.cctv.NearbyStations(ctx, cams[0].Lat, cams[0].Lng, nearbyStationKM, 3)
	if err != nil {
		r.FloodDown = true
		span.fail("ดึงสถานีวัดน้ำไม่สำเร็จ", map[string]any{"source": "water-stations"})
		return nil
	}
	span.done(fmt.Sprintf("สถานีใกล้ %s: %d แห่ง", place, len(sts)), map[string]any{"source": "water-stations", "count": len(sts)})
	return stationViews(sts)
}

func stationViews(sts []cctvai.Station) []FloodView {
	views := make([]FloodView, 0, len(sts))
	for _, s := range sts {
		views = append(views, floodView(s, s.FloodLevel()))
	}
	return views
}

func floodView(s cctvai.Station, level string) FloodView {
	name := s.NameTH
	if name == "" {
		name = s.ShortName
	}
	return FloodView{Code: s.Code, NameTH: name, FloodLevel: level, LevelM: s.LevelM, WarningM: s.WarningM, CriticalM: s.CriticalM, MeasuredAt: s.MeasuredAt}
}

func dedupeStations(views []FloodView) []FloodView {
	out := []FloodView{}
	seen := map[string]bool{}
	for _, v := range views {
		if seen[v.Code] || len(out) >= maxFloodStations {
			continue
		}
		seen[v.Code] = true
		out = append(out, v)
	}
	return out
}

func (a *Assistant) retrieveForms(ctx context.Context, tr *tracer, r *Retrieved) {
	span := tr.start(stepRetrieve, "รายการแบบฟอร์ม", map[string]any{"source": "forms"})
	forms, err := a.kb.ListForms(ctx)
	if err != nil {
		a.log.Error("list forms failed", "err", err)
		span.fail("อ่านรายการแบบฟอร์มไม่สำเร็จ", nil)
		return
	}
	r.Forms = forms
	span.done(fmt.Sprintf("แบบฟอร์ม: %d แบบ", len(forms)), map[string]any{"source": "forms", "count": len(forms)})
}

func cameraKeys(cams []cctvai.Camera) []string {
	keys := make([]string, 0, len(cams))
	for _, c := range cams {
		keys = append(keys, c.Key)
	}
	return keys
}
