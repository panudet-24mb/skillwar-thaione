// Package model holds the data shapes shared by sources, the service and the API.
package model

import "time"

// Camera is one public camera in the catalog.
type Camera struct {
	Key       string  `json:"key"` // "<source>:<id>", unique across sources
	ID        string  `json:"id"`
	Source    string  `json:"source"` // e.g. "bmatraffic"
	Kind      string  `json:"kind"`   // "traffic" or "flood"
	NameTH    string  `json:"name_th"`
	NameEN    string  `json:"name_en"`
	Location  string  `json:"location"`
	Direction string  `json:"direction"`
	Lat       float64 `json:"lat"`
	Lng       float64 `json:"lng"`
}

// WaterStation is one water-level gauge. Levels are in metres.
type WaterStation struct {
	Code               string     `json:"code"`
	NameTH             string     `json:"name_th"`
	NameEN             string     `json:"name_en"`
	ShortName          string     `json:"short_name"`
	DistrictTH         string     `json:"district_th"`
	DistrictEN         string     `json:"district_en"`
	River              string     `json:"river"`
	Lat                float64    `json:"lat"`
	Lng                float64    `json:"lng"`
	LevelM             *float64   `json:"level_m"`
	WarningM           *float64   `json:"warning_m"`
	CriticalM          *float64   `json:"critical_m"`
	BankLeftM          *float64   `json:"bank_left_m"`
	BankRightM         *float64   `json:"bank_right_m"`
	StatusTH           string     `json:"status_th"`
	StatusEN           string     `json:"status_en"`
	MeasuredAt         *time.Time `json:"measured_at"`
	MinutesSinceUpdate *int       `json:"minutes_since_update"`
}

// Frame is a privacy-filtered JPEG saved on disk.
type Frame struct {
	CameraKey  string    `json:"camera_key"`
	Path       string    `json:"path"` // absolute path on the service host
	URL        string    `json:"url"`  // API path that serves the same file
	CapturedAt time.Time `json:"captured_at"`
	Width      int       `json:"width"`
	Height     int       `json:"height"`
	Bytes      int       `json:"bytes"`
	Privacy    string    `json:"privacy"`
	Cached     bool      `json:"cached"` // reused from disk instead of asking the camera
	Stale      bool      `json:"stale"`  // the camera failed; this is the last frame that worked
}

// Nearby pairs an item with its distance from the query point.
type NearbyCamera struct {
	Camera     Camera  `json:"camera"`
	DistanceKM float64 `json:"distance_km"`
}

type NearbyStation struct {
	Station    WaterStation `json:"station"`
	DistanceKM float64      `json:"distance_km"`
}

// Context is everything the AI core needs about one place in one call.
type Context struct {
	Camera        Camera          `json:"camera"`
	Frame         *Frame          `json:"frame"`
	FrameError    string          `json:"frame_error,omitempty"`
	WaterStations []NearbyStation `json:"water_stations"`
	Notice        string          `json:"notice"`
}

// CameraFrame is a camera near a water station with its latest frame.
type CameraFrame struct {
	Camera     Camera  `json:"camera"`
	DistanceKM float64 `json:"distance_km"`
	Frame      *Frame  `json:"frame"`
	FrameError string  `json:"frame_error,omitempty"`
}

// Flood levels computed from a station's level and thresholds.
const (
	FloodUnknown  = "unknown"
	FloodNormal   = "normal"
	FloodWarning  = "warning"
	FloodCritical = "critical"
)

// WaterContext pairs one water-level station with the cameras around it.
type WaterContext struct {
	Station    WaterStation  `json:"station"`
	FloodLevel string        `json:"flood_level"`          // normal, warning, critical or unknown
	MarginM    *float64      `json:"margin_to_critical_m"` // critical minus level; negative means above critical
	Cameras    []CameraFrame `json:"cameras"`
	Notice     string        `json:"notice"`
}
