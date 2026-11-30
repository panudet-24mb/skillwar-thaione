// Package bmawater reads the BMA Department of Drainage and Sewerage water-level stations.
//
// The map at https://weather.bangkok.go.th/water/ loads every station from
// POST /water/PageMap/GoogleMap with the form field payload=TEST_DATA_GOES_HERE
// (the value the page itself sends). wl_in is the current level in metres;
// warning and critical are the station's thresholds.
package bmawater

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/apperr"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/model"
)

const (
	Source    = "bmawater"
	BaseURL   = "https://weather.bangkok.go.th"
	Endpoint  = "/water/PageMap/GoogleMap"
	UserAgent = "Mozilla/5.0 (ThaiOne CCTV-AI; +https://github.com/panudet-24mb/skillwar-thaione)"
	maxBytes  = 32 << 20
)

var dotnetDate = regexp.MustCompile(`^/Date\((-?\d+)\)/$`)

func num(v any) *float64 {
	switch t := v.(type) {
	case float64:
		return &t
	case string:
		if f, err := strconv.ParseFloat(strings.TrimSpace(t), 64); err == nil {
			return &f
		}
	}
	return nil
}

func text(v any) string {
	s, ok := v.(string)
	if !ok {
		return ""
	}
	return strings.Join(strings.Fields(s), " ")
}

func when(v any) *time.Time {
	m := dotnetDate.FindStringSubmatch(strings.TrimSpace(text(v)))
	if m == nil {
		return nil
	}
	ms, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return nil
	}
	t := time.UnixMilli(ms).UTC()
	return &t
}

// ParseStations converts the endpoint's JSON into stations.
func ParseStations(raw []byte) ([]model.WaterStation, error) {
	var rows []map[string]any
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, apperr.Upstreamf(Source, "expected a JSON list of stations: %v", err)
	}
	seen := map[string]bool{}
	var out []model.WaterStation
	for _, r := range rows {
		code := text(r["water_code"])
		lat, lng := num(r["latitude"]), num(r["longitude"])
		if code == "" || lat == nil || lng == nil || seen[code] {
			continue
		}
		seen[code] = true
		var minutes *int
		if m := num(r["datediffnow"]); m != nil {
			v := int(*m)
			minutes = &v
		}
		out = append(out, model.WaterStation{
			Code:       code,
			NameTH:     strings.TrimRight(text(r["water_name"]), "*"),
			NameEN:     strings.TrimRight(text(r["water_name_en"]), "*"),
			ShortName:  text(r["water_shortname"]),
			DistrictTH: text(r["district_name"]),
			DistrictEN: text(r["district_name_en"]),
			River:      text(r["river_name"]),
			Lat:        *lat, Lng: *lng,
			LevelM:             num(r["wl_in"]),
			WarningM:           num(r["warning"]),
			CriticalM:          num(r["critical"]),
			BankLeftM:          num(r["left_bank"]),
			BankRightM:         num(r["right_bank"]),
			StatusTH:           text(r["txtStatus"]),
			StatusEN:           text(r["txtStatus_en"]),
			MeasuredAt:         when(r["site_timestamp"]),
			MinutesSinceUpdate: minutes,
		})
	}
	if len(out) == 0 {
		return nil, apperr.Upstreamf(Source, "no usable stations in response")
	}
	return out, nil
}

// Client fetches the station list.
type Client struct {
	base string
	http *http.Client
}

// New builds a client. base may be empty for the real site.
func New(base string, timeout time.Duration) *Client {
	if base == "" {
		base = BaseURL
	}
	return &Client{base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: timeout}}
}

// FetchStations downloads and parses every station.
func (c *Client) FetchStations(ctx context.Context) ([]model.WaterStation, error) {
	form := url.Values{"payload": {"TEST_DATA_GOES_HERE"}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+Endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, apperr.Upstream(Source, err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", UserAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, apperr.Upstream(Source, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return nil, apperr.Upstream(Source, fmt.Errorf("read body: %w", err))
	}
	if len(body) > maxBytes {
		return nil, apperr.Upstreamf(Source, "response larger than %d bytes", maxBytes)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, apperr.Upstreamf(Source, "HTTP %d", resp.StatusCode)
	}
	return ParseStations(body)
}
