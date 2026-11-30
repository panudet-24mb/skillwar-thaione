package itic

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/apperr"
)

const list = `{"item":[
 {"title":"(กรุงเทพมหานคร) ถนนสาทรหน้าสถานเอกอัครราชทูตเยอรมนี","camid":"ITICM_BMAMI0076","latitude":"13.72","longitude":"100.54","organization":"iTIC Motion","geocode":"1028","hls_url":"https://camera1.iticfoundation.org/hls/10.8.0.15_8552.m3u8"},
 {"title":"suspended","camid":"ITICM_X1","latitude":"13.7","longitude":"100.5","hls_url":"https://camerai1.iticfoundation.org/hls/tempsus.m3u8"},
 {"title":"no stream","camid":"ITICM_X2","latitude":"13.7","longitude":"100.5"},
 {"title":"foreign host","camid":"ITICM_X3","latitude":"13.7","longitude":"100.5","hls_url":"https://evil.example.com/a.m3u8"},
 {"title":"plain http","camid":"ITICM_X4","latitude":"13.7","longitude":"100.5","hls_url":"http://camera1.iticfoundation.org/hls/a.m3u8"},
 {"title":"bad id","camid":"../x","latitude":"13.7","longitude":"100.5","hls_url":"https://camera1.iticfoundation.org/hls/b.m3u8"},
 {"title":"DOH","camid":"DOH-PER-3-008","latitude":"13.9","longitude":"100.6","organization":"กรมทางหลวง","hls_url":"https://camerai1.iticfoundation.org/pass2/streaming1.highwaytraffic.go.th/PER-3/PER_3_008_IN.stream/playlist.m3u8"}
]}`

func TestParseKeepsOnlyOwnLiveStreams(t *testing.T) {
	p, err := Parse([]byte(list))
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Cameras) != 2 || p.Cameras[0].Key != "itic:ITICM_BMAMI0076" || p.Cameras[1].ID != "DOH-PER-3-008" {
		t.Fatalf("cameras = %+v", p.Cameras)
	}
	if p.Streams["ITICM_BMAMI0076"] == "" || p.Streams["ITICM_X1"] != "" {
		t.Fatalf("streams = %v", p.Streams)
	}
}

func TestParseErrors(t *testing.T) {
	for name, raw := range map[string]string{"not json": "<html>", "only suspended": `{"item":[{"camid":"A","latitude":"1","longitude":"1","hls_url":"https://camerai1.iticfoundation.org/hls/tempsus.m3u8"}]}`} {
		if _, err := Parse([]byte(raw)); !errors.Is(err, apperr.ErrUpstream) {
			t.Errorf("%s: err = %v, want ErrUpstream", name, err)
		}
	}
}

// fakeFFmpeg writes a script that prints "JPEGDATA" and records its arguments.
func fakeFFmpeg(t *testing.T, exitCode int) (string, string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell script fake needs a POSIX shell")
	}
	dir := t.TempDir()
	args := filepath.Join(dir, "args")
	script := filepath.Join(dir, "ffmpeg")
	body := "#!/bin/sh\nprintf '%s\\n' \"$@\" > '" + args + "'\n"
	if exitCode == 0 {
		body += "printf JPEGDATA\n"
	} else {
		body += "echo 'Server returned 404' >&2\nexit 1\n"
	}
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	return script, args
}

func listServer(t *testing.T) string {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(list)) }))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestFetchFrameRunsFFmpegOnTheStream(t *testing.T) {
	bin, argsFile := fakeFFmpeg(t, 0)
	c := New(listServer(t), bin, 5*time.Second)
	// No FetchCameras call first: the client must reload the list itself.
	got, err := c.FetchFrame(context.Background(), "ITICM_BMAMI0076")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "JPEGDATA" {
		t.Fatalf("got %q", got)
	}
	args, _ := os.ReadFile(argsFile)
	for _, want := range []string{"https://camera1.iticfoundation.org/hls/10.8.0.15_8552.m3u8", "https,tls,tcp,crypto", "pipe:1"} {
		if !strings.Contains(string(args), want) {
			t.Errorf("ffmpeg args missing %q:\n%s", want, args)
		}
	}
}

func TestFetchFrameErrors(t *testing.T) {
	bin, _ := fakeFFmpeg(t, 1)
	c := New(listServer(t), bin, 5*time.Second)
	if _, err := c.FetchFrame(context.Background(), "ITICM_BMAMI0076"); !errors.Is(err, apperr.ErrUpstream) {
		t.Errorf("ffmpeg failure: err = %v, want ErrUpstream", err)
	}
	if _, err := c.FetchFrame(context.Background(), "ITICM_X1"); !errors.Is(err, apperr.ErrNotFound) {
		t.Errorf("suspended camera: err = %v, want ErrNotFound", err)
	}
	if _, err := c.FetchFrame(context.Background(), "../etc/passwd"); !errors.Is(err, apperr.ErrBadRequest) {
		t.Errorf("bad id: err = %v, want ErrBadRequest", err)
	}
}
