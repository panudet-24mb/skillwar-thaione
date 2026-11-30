package service

import (
	"context"
	"sort"
	"time"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/model"
)

// SourceInfo describes where a source comes from, for the dashboard.
type SourceInfo struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	URL   string `json:"url"`
	Kind  string `json:"kind"` // "camera" or "water"
	Notes string `json:"notes"`
}

// Known describes the sources the service reads.
var Known = []SourceInfo{
	{"bmatraffic", "กล้องจราจร กทม. (BMA Traffic)", "http://www.bmatraffic.com", "camera",
		"ภาพนิ่งประมาณ 352x288 จาก show.aspx ต้องเปิด session และส่ง Referer"},
	{"itic", "iTIC / Longdo Traffic", "https://traffic.longdo.com/cameralist", "camera",
		"รายชื่อจาก camera.json ภาพตัดจาก HLS ด้วย ffmpeg ใช้ 10 ถึง 30 วินาทีต่อภาพ ตัดกล้องที่ระงับการเผยแพร่ชั่วคราวออก"},
	{"bmawater", "ระดับน้ำ สำนักการระบายน้ำ กทม.", "https://weather.bangkok.go.th/water/", "water",
		"ระดับน้ำ เกณฑ์เตือนภัยและวิกฤต อัปเดตทุก 5 นาทีโดยประมาณ"},
}

// Unusable lists sources that were checked and why they are not read.
var Unusable = []SourceInfo{
	{"dds-cctv", "กล้องแม่น้ำเจ้าพระยา สำนักการระบายน้ำ", "https://dds.bangkok.go.th/cctv.php", "camera",
		"ส่วนกล้องถูกปิดไว้ในหน้าเว็บ คลิป YouTube ที่เหลือเป็นวิดีโอประชาสัมพันธ์ ไม่ใช่ภาพสด"},
	{"thaiwater", "กล้องริมน้ำ คลังข้อมูลน้ำแห่งชาติ", "https://www.thaiwater.net/water/cctv", "camera",
		"106 ตัว กล้องในกรุงเทพฯ และปริมณฑลเป็น Flash/RTMP ที่ปิดแล้ว หรือโดเมนเลิกใช้ ที่ใช้ได้มีแค่เขื่อน กฟผ. 10 แห่งในต่างจังหวัด"},
	{"bmawaterflow", "ระบบวัดอัตราการไหล สำนักการระบายน้ำ", "https://bmawaterflow.bangkok.go.th", "camera",
		"รูปประจำสถานีเป็นรูปตอนติดตั้งปี 2568 ไม่ใช่ภาพสด"},
	{"highwaytraffic", "กล้องกรมทางหลวง", "https://www.highwaytraffic.go.th/DOHMobile/Modules/CCTV2.aspx", "camera",
		"หลายกล้องค้างภาพเก่าหลายปี บางตัวมีใน iTIC แล้ว"},
	{"worldcam", "Worldcam Bangkok CCTV", "https://worldcam.eu/webcams/asia/thailand/14097-bangkok-cctv-traffic", "camera",
		"เว็บต่างประเทศที่รวบรวมต่อ ไม่ใช่แหล่งทางการ"},
}

// SourceStats is one source's state for the dashboard.
type SourceStats struct {
	SourceInfo
	Items       int            `json:"items"`
	Breakdown   map[string]int `json:"breakdown,omitempty"` // e.g. flood levels for water
	CatalogAt   *time.Time     `json:"catalog_at"`          // when the list was fetched
	Fetched     int            `json:"frames_fetched"`
	Cached      int            `json:"frames_cached"`
	Stale       int            `json:"frames_stale"`
	Errors      int            `json:"frame_errors"`
	LastFrameAt *time.Time     `json:"last_frame_at"`
	LastError   string         `json:"last_error,omitempty"`
	LastErrorAt *time.Time     `json:"last_error_at,omitempty"`
}

// Sources reports every source with counts and recent frame outcomes.
func (s *Service) Sources(ctx context.Context) ([]SourceStats, []SourceInfo, error) {
	cams, camErr := s.Cameras(ctx, false)
	sts, stErr := s.Stations(ctx, false)
	audit, err := s.store.AuditSummary(4 << 20)
	if err != nil {
		s.opt.Logger.Warn("read audit summary", "err", err)
	}
	s.camCache.mu.Lock()
	camAt := s.camCache.fetched
	s.camCache.mu.Unlock()
	s.stationCache.mu.Lock()
	stAt := s.stationCache.fetched
	s.stationCache.mu.Unlock()

	count := map[string]int{}
	for _, c := range cams {
		count[c.Source]++
	}
	out := make([]SourceStats, 0, len(Known))
	for _, k := range Known {
		st := SourceStats{SourceInfo: k}
		switch k.Kind {
		case "camera":
			st.Items = count[k.ID]
			if !camAt.IsZero() && camErr == nil {
				t := camAt
				st.CatalogAt = &t
			}
			if a := audit[k.ID]; a != nil {
				st.Fetched, st.Cached, st.Stale, st.Errors, st.LastError = a.Fetched, a.Cached, a.Stale, a.Errors, a.LastError
				if !a.LastAt.IsZero() {
					t := a.LastAt
					st.LastFrameAt = &t
				}
				if !a.LastErrorAt.IsZero() {
					t := a.LastErrorAt
					st.LastErrorAt = &t
				}
			}
			if camErr != nil {
				st.LastError = camErr.Error()
			}
		case "water":
			st.Items = len(sts)
			st.Breakdown = map[string]int{}
			for _, w := range sts {
				level, _ := FloodLevel(w)
				st.Breakdown[level]++
			}
			if !stAt.IsZero() && stErr == nil {
				t := stAt
				st.CatalogAt = &t
			}
			if stErr != nil {
				st.LastError = stErr.Error()
			}
		}
		out = append(out, st)
	}
	return out, Unusable, nil
}

// StationRow is a station with its computed flood level, for tables.
type StationRow struct {
	model.WaterStation
	FloodLevel string   `json:"flood_level"`
	MarginM    *float64 `json:"margin_to_critical_m"`
}

// StationRows returns every station with its flood level, worst first.
func (s *Service) StationRows(ctx context.Context) ([]StationRow, error) {
	sts, err := s.Stations(ctx, false)
	if err != nil {
		return nil, err
	}
	rank := map[string]int{model.FloodCritical: 0, model.FloodWarning: 1, model.FloodNormal: 2, model.FloodUnknown: 3}
	rows := make([]StationRow, len(sts))
	for i, st := range sts {
		level, margin := FloodLevel(st)
		rows[i] = StationRow{WaterStation: st, FloodLevel: level, MarginM: margin}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		if rank[rows[i].FloodLevel] != rank[rows[j].FloodLevel] {
			return rank[rows[i].FloodLevel] < rank[rows[j].FloodLevel]
		}
		return rows[i].Code < rows[j].Code
	})
	return rows, nil
}
