// Package itic reads the iTIC Foundation cameras that Longdo Traffic
// (https://traffic.longdo.com) and iTIC Live (https://live.iticfoundation.org) show.
//
// Both sites load the same list from https://traffic.longdo.com/camera.json.
// Still-image URLs in that list point at private addresses and time out, so a
// frame is taken from the camera's HLS stream with ffmpeg. Cameras whose stream
// is the shared "tempsus" placeholder (a "temporarily suspended" slide) are left out.
package itic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/apperr"
	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/model"
)

const (
	Source    = "itic"
	ListURL   = "https://traffic.longdo.com/camera.json"
	Referer   = "https://live.iticfoundation.org/"
	UserAgent = "Mozilla/5.0 (ThaiOne CCTV-AI; +https://github.com/panudet-24mb/skillwar-thaione)"
	maxList   = 16 << 20
	maxFrame  = 8 << 20
	// allowedHostSuffix keeps ffmpeg pointed at iTIC's own stream servers only.
	allowedHostSuffix = ".iticfoundation.org"
)

var safeID = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

type item struct {
	Title        string `json:"title"`
	CamID        string `json:"camid"`
	Latitude     string `json:"latitude"`
	Longitude    string `json:"longitude"`
	Organization string `json:"organization"`
	Geocode      string `json:"geocode"`
	HLS          string `json:"hls_url"`
}

// Parsed is the camera list plus each camera's stream URL.
type Parsed struct {
	Cameras []model.Camera
	Streams map[string]string // camera id -> HLS URL
}

func usableStream(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || !strings.HasSuffix(u.Hostname(), allowedHostSuffix) {
		return false
	}
	return !strings.HasSuffix(u.Path, "/tempsus.m3u8") && strings.HasSuffix(u.Path, ".m3u8")
}

// Parse reads camera.json. Cameras without a live stream of their own are dropped.
func Parse(raw []byte) (Parsed, error) {
	var doc struct {
		Item []item `json:"item"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return Parsed{}, apperr.Upstreamf(Source, "camera list is not JSON: %v", err)
	}
	out := Parsed{Streams: map[string]string{}}
	for _, it := range doc.Item {
		id := strings.TrimSpace(it.CamID)
		if !safeID.MatchString(id) || out.Streams[id] != "" || !usableStream(it.HLS) {
			continue
		}
		lat, err1 := strconv.ParseFloat(strings.TrimSpace(it.Latitude), 64)
		lng, err2 := strconv.ParseFloat(strings.TrimSpace(it.Longitude), 64)
		if err1 != nil || err2 != nil || (lat == 0 && lng == 0) {
			continue
		}
		name := strings.Join(strings.Fields(it.Title), " ")
		out.Streams[id] = strings.TrimSpace(it.HLS)
		out.Cameras = append(out.Cameras, model.Camera{
			Key: Source + ":" + id, ID: id, Source: Source, Kind: "traffic",
			NameTH: name, Location: strings.Join(strings.Fields(it.Organization), " "),
			Lat: lat, Lng: lng,
		})
	}
	if len(out.Cameras) == 0 {
		return Parsed{}, apperr.Upstreamf(Source, "no camera with a live stream in the list")
	}
	return out, nil
}

// Client lists iTIC cameras and grabs one frame per request with ffmpeg.
type Client struct {
	listURL string
	ffmpeg  string
	timeout time.Duration
	http    *http.Client

	mu      sync.Mutex
	streams map[string]string
}

// New builds a client. listURL may be empty for the real list; ffmpeg is the
// path of the ffmpeg binary (empty means look it up on PATH).
func New(listURL, ffmpeg string, timeout time.Duration) *Client {
	if listURL == "" {
		listURL = ListURL
	}
	return &Client{listURL: listURL, ffmpeg: ffmpeg, timeout: timeout, http: &http.Client{Timeout: timeout}, streams: map[string]string{}}
}

// FetchCameras downloads the list and remembers each stream URL.
func (c *Client) FetchCameras(ctx context.Context) ([]model.Camera, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.listURL, nil)
	if err != nil {
		return nil, apperr.Upstream(Source, err)
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Referer", "https://traffic.longdo.com/cameralist")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, apperr.Upstream(Source, err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxList+1))
	if err != nil {
		return nil, apperr.Upstream(Source, fmt.Errorf("read list: %w", err))
	}
	if len(body) > maxList {
		return nil, apperr.Upstreamf(Source, "camera list larger than %d bytes", maxList)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, apperr.Upstreamf(Source, "camera list: HTTP %d", resp.StatusCode)
	}
	parsed, err := Parse(body)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	c.streams = parsed.Streams
	c.mu.Unlock()
	return parsed.Cameras, nil
}

func (c *Client) stream(ctx context.Context, id string) (string, error) {
	c.mu.Lock()
	u, ok := c.streams[id]
	c.mu.Unlock()
	if ok {
		return u, nil
	}
	// The catalog may come from a disk snapshot after a restart: reload the list once.
	if _, err := c.FetchCameras(ctx); err != nil {
		return "", err
	}
	c.mu.Lock()
	u, ok = c.streams[id]
	c.mu.Unlock()
	if !ok {
		return "", fmt.Errorf("%w: itic camera %q has no live stream", apperr.ErrNotFound, id)
	}
	return u, nil
}

// FetchFrame returns one JPEG frame from the camera's HLS stream.
func (c *Client) FetchFrame(ctx context.Context, id string) ([]byte, error) {
	if !safeID.MatchString(id) {
		return nil, fmt.Errorf("%w: invalid itic camera id %q", apperr.ErrBadRequest, id)
	}
	u, err := c.stream(ctx, id)
	if err != nil {
		return nil, err
	}
	if !usableStream(u) {
		return nil, apperr.Upstreamf(Source, "camera %s: stream URL not allowed", id)
	}
	bin := c.ffmpeg
	if bin == "" {
		if bin, err = exec.LookPath("ffmpeg"); err != nil {
			return nil, apperr.Upstreamf(Source, "ffmpeg is not installed; it is needed to read iTIC streams")
		}
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	// Arguments are passed as a list (no shell). The protocol whitelist stops a
	// playlist from sending ffmpeg to local files or plain HTTP.
	cmd := exec.CommandContext(ctx, bin,
		"-hide_banner", "-loglevel", "error", "-nostdin",
		"-protocol_whitelist", "https,tls,tcp,crypto",
		"-rw_timeout", strconv.FormatInt(c.timeout.Microseconds(), 10),
		"-user_agent", UserAgent,
		"-headers", "Referer: "+Referer+"\r\n",
		"-live_start_index", "-1", // start at the newest segment
		"-i", u,
		"-frames:v", "1", "-q:v", "3", "-f", "image2", "-vcodec", "mjpeg", "pipe:1",
	)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	if err := cmd.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return nil, apperr.Upstreamf(Source, "camera %s: stream timed out", id)
		}
		msg := strings.TrimSpace(stderr.String())
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return nil, apperr.Upstreamf(Source, "camera %s: ffmpeg failed: %v %s", id, err, msg)
	}
	if out.Len() == 0 || out.Len() > maxFrame {
		return nil, apperr.Upstreamf(Source, "camera %s: ffmpeg returned %d bytes", id, out.Len())
	}
	return out.Bytes(), nil
}
