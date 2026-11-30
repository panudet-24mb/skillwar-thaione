// Package bmatraffic reads BMA traffic CCTV (http://www.bmatraffic.com).
//
// The map page embeds every camera as a JavaScript array:
//
//	locations = [ ['603','BR-05-01 แยกสีลม-นราธิวาส','Silom-...','...','From ...',13.7262,100.52797,'10.x.x.x','pin.png'], ... ];
//
// A frame is served by show.aspx?image=<id> once the session has opened
// PlayVideo.aspx?ID=<id>, so the client keeps one cookie session.
package bmatraffic

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/apperr"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/model"
)

const (
	Source    = "bmatraffic"
	BaseURL   = "http://www.bmatraffic.com"
	UserAgent = "Mozilla/5.0 (ThaiOne CCTV-AI; +https://github.com/panudet-24mb/skillwar-thaione)"
	// Re-open the session after this long so the cookie does not expire mid-run.
	sessionMaxAge = 10 * time.Minute
	maxPageBytes  = 8 << 20
	maxFrameBytes = 4 << 20
)

var (
	arrayRe = regexp.MustCompile(`(?s)locations\s*=\s*\[(.*?)\];`)
	rowRe   = regexp.MustCompile(`\['(\d+)','(.*?)','(.*?)','(.*?)','(.*?)',(-?[\d.]+),(-?[\d.]+),`)
)

func clean(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if s == "-" {
		return ""
	}
	return s
}

// ParseCameras extracts the camera list from the map page HTML.
func ParseCameras(html string) ([]model.Camera, error) {
	m := arrayRe.FindStringSubmatch(html)
	if m == nil {
		return nil, apperr.Upstreamf(Source, "camera list not found in page")
	}
	seen := map[string]bool{}
	var cams []model.Camera
	for _, r := range rowRe.FindAllStringSubmatch(m[1], -1) {
		lat, err1 := strconv.ParseFloat(r[6], 64)
		lng, err2 := strconv.ParseFloat(r[7], 64)
		if err1 != nil || err2 != nil || (lat == 0 && lng == 0) || seen[r[1]] {
			continue // rows without a position cannot be matched to anything
		}
		seen[r[1]] = true
		cams = append(cams, model.Camera{
			Key: Source + ":" + r[1], ID: r[1], Source: Source, Kind: "traffic",
			NameTH: clean(r[2]), NameEN: clean(r[3]), Location: clean(r[4]), Direction: clean(r[5]),
			Lat: lat, Lng: lng,
		})
	}
	if len(cams) == 0 {
		return nil, apperr.Upstreamf(Source, "camera list is empty")
	}
	return cams, nil
}

// Client talks to bmatraffic.com with one cookie session.
type Client struct {
	base   string
	http   *http.Client
	mu     sync.Mutex
	opened time.Time
}

// New builds a client. base may be empty for the real site (tests pass a test server URL).
func New(base string, timeout time.Duration) *Client {
	if base == "" {
		base = BaseURL
	}
	jar, _ := cookiejar.New(nil)
	return &Client{base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: timeout, Jar: jar}}
}

func (c *Client) get(ctx context.Context, path string, q url.Values, referer string, limit int64) (*http.Response, []byte, error) {
	u := c.base + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, nil, apperr.Upstream(Source, err)
	}
	req.Header.Set("User-Agent", UserAgent)
	if referer != "" {
		req.Header.Set("Referer", referer)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, nil, apperr.Upstream(Source, fmt.Errorf("%s: %w", path, err))
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, nil, apperr.Upstream(Source, fmt.Errorf("%s: read body: %w", path, err))
	}
	if int64(len(body)) > limit {
		return nil, nil, apperr.Upstreamf(Source, "%s: response larger than %d bytes", path, limit)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, nil, apperr.Upstreamf(Source, "%s: HTTP %d", path, resp.StatusCode)
	}
	return resp, body, nil
}

func (c *Client) ensureSession(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if time.Since(c.opened) < sessionMaxAge {
		return nil
	}
	jar, _ := cookiejar.New(nil)
	c.http.Jar = jar
	if _, _, err := c.get(ctx, "/index.aspx", nil, "", maxPageBytes); err != nil {
		return err
	}
	c.opened = time.Now()
	return nil
}

// FetchCameras downloads and parses the camera list.
func (c *Client) FetchCameras(ctx context.Context) ([]model.Camera, error) {
	_, body, err := c.get(ctx, "/index.aspx", nil, "", maxPageBytes)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.opened = time.Now()
	c.mu.Unlock()
	return ParseCameras(string(body))
}

// FetchFrame returns the raw image bytes of one camera. The caller must
// pass them through the privacy filter before storing or serving them.
func (c *Client) FetchFrame(ctx context.Context, id string) ([]byte, error) {
	if _, err := strconv.Atoi(id); err != nil {
		return nil, fmt.Errorf("%w: bmatraffic camera id must be numeric, got %q", apperr.ErrBadRequest, id)
	}
	if err := c.ensureSession(ctx); err != nil {
		return nil, err
	}
	// The site resets the connection when PlayVideo.aspx is opened without the map page as referer.
	if _, _, err := c.get(ctx, "/PlayVideo.aspx", url.Values{"ID": {id}}, c.base+"/index.aspx", maxPageBytes); err != nil {
		return nil, err
	}
	resp, body, err := c.get(ctx, "/show.aspx", url.Values{"image": {id}}, c.base+"/PlayVideo.aspx?ID="+id, maxFrameBytes)
	if err != nil {
		return nil, err
	}
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "image/") {
		return nil, apperr.Upstreamf(Source, "camera %s: expected an image, got %q", id, ct)
	}
	return body, nil
}
