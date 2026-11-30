package bmatraffic

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/panudet-24mb/skillwar-thaione/services/cctv-ai/internal/apperr"
)

const page = `<script>var locations = [  ['603','BR-05-01 แยกสีลม-นราธิวาส','Silom-Naradhiwas Intersection','แยกสีลม-นราธิวาส','From Surasak Intersection',13.7262,100.52797,'10.0.0.1','pin.png'],
['1318','TF1-LK-02	ถ.ร่มเกล้า','-','-','-',13.7546,100.7462,'10.0.0.2','pin.png'],
['603','duplicate','-','-','-',13.7,100.5,'x','pin.png'],
['9','no position','-','-','-',0,0,'x','pin.png'] ];</script>`

func TestParseCameras(t *testing.T) {
	cams, err := ParseCameras(page)
	if err != nil {
		t.Fatal(err)
	}
	if len(cams) != 2 {
		t.Fatalf("got %d cameras, want 2 (duplicate and 0,0 dropped)", len(cams))
	}
	if cams[0].Key != "bmatraffic:603" || cams[0].NameEN != "Silom-Naradhiwas Intersection" || cams[0].Lat != 13.7262 {
		t.Fatalf("first camera = %+v", cams[0])
	}
	if cams[1].NameTH != "TF1-LK-02 ถ.ร่มเกล้า" || cams[1].NameEN != "" {
		t.Fatalf("tab and '-' not cleaned: %+v", cams[1])
	}
}

func TestParseCamerasMissingList(t *testing.T) {
	for name, html := range map[string]string{"no array": "<html></html>", "empty array": "locations = [ ];"} {
		if _, err := ParseCameras(html); !errors.Is(err, apperr.ErrUpstream) {
			t.Errorf("%s: err = %v, want ErrUpstream", name, err)
		}
	}
}

// fakeSite mimics bmatraffic: PlayVideo needs the map page as referer and a session cookie.
func fakeSite(t *testing.T, frameType string) *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/index.aspx", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "ASP.NET_SessionId", Value: "abc"})
		w.Write([]byte(page))
	})
	mux.HandleFunc("/PlayVideo.aspx", func(w http.ResponseWriter, r *http.Request) {
		if c, err := r.Cookie("ASP.NET_SessionId"); err != nil || c.Value != "abc" || r.Referer() == "" {
			hj, _ := w.(http.Hijacker)
			conn, _, _ := hj.Hijack()
			conn.Close() // the real site resets the connection
			return
		}
		w.Write([]byte("<html>player</html>"))
	})
	mux.HandleFunc("/show.aspx", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", frameType)
		w.Write([]byte("frame-" + r.URL.Query().Get("image")))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestFetchFrameOpensSessionAndSendsReferer(t *testing.T) {
	c := New(fakeSite(t, "image/jpeg").URL, 5*time.Second)
	got, err := c.FetchFrame(context.Background(), "603")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "frame-603" {
		t.Fatalf("got %q", got)
	}
}

func TestFetchFrameRejectsNonImage(t *testing.T) {
	c := New(fakeSite(t, "text/html").URL, 5*time.Second)
	if _, err := c.FetchFrame(context.Background(), "603"); !errors.Is(err, apperr.ErrUpstream) {
		t.Fatalf("err = %v, want ErrUpstream", err)
	}
}

func TestFetchFrameRejectsNonNumericID(t *testing.T) {
	c := New(fakeSite(t, "image/jpeg").URL, 5*time.Second)
	if _, err := c.FetchFrame(context.Background(), "../etc"); !errors.Is(err, apperr.ErrBadRequest) {
		t.Fatalf("err = %v, want ErrBadRequest", err)
	}
}

func TestFetchCameras(t *testing.T) {
	c := New(fakeSite(t, "image/jpeg").URL, 5*time.Second)
	cams, err := c.FetchCameras(context.Background())
	if err != nil || len(cams) != 2 {
		t.Fatalf("cams=%d err=%v", len(cams), err)
	}
}

// statefulSite mimics the real behaviour: show.aspx returns the camera the
// session last opened with PlayVideo.aspx, not the one in its own parameter.
func statefulSite(t *testing.T) *httptest.Server {
	var mu sync.Mutex
	current := map[string]string{} // session cookie -> camera id
	next := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/index.aspx", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		next++
		id := fmt.Sprintf("s%d", next)
		mu.Unlock()
		http.SetCookie(w, &http.Cookie{Name: "ASP.NET_SessionId", Value: id})
		w.Write([]byte(page))
	})
	mux.HandleFunc("/PlayVideo.aspx", func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie("ASP.NET_SessionId")
		if err != nil {
			http.Error(w, "no session", http.StatusForbidden)
			return
		}
		mu.Lock()
		current[c.Value] = r.URL.Query().Get("ID")
		mu.Unlock()
		time.Sleep(20 * time.Millisecond) // widen the race window
	})
	mux.HandleFunc("/show.aspx", func(w http.ResponseWriter, r *http.Request) {
		c, _ := r.Cookie("ASP.NET_SessionId")
		mu.Lock()
		cam := current[c.Value]
		mu.Unlock()
		w.Header().Set("Content-Type", "image/jpeg")
		w.Write([]byte("frame-" + cam))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv
}

func TestConcurrentFetchesGetTheirOwnCamera(t *testing.T) {
	c := New(statefulSite(t).URL, 5*time.Second)
	ids := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12"}
	var wg sync.WaitGroup
	got := make([]string, len(ids))
	errs := make([]error, len(ids))
	for i, id := range ids {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b, err := c.FetchFrame(context.Background(), id)
			got[i], errs[i] = string(b), err
		}()
	}
	wg.Wait()
	for i, id := range ids {
		if errs[i] != nil || got[i] != "frame-"+id {
			t.Errorf("camera %s got %q err=%v (picture of another camera)", id, got[i], errs[i])
		}
	}
}
