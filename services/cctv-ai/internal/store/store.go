// Package store keeps filtered frames, catalog snapshots and the audit log on disk.
//
// Layout under the data directory:
//
//	frames/<source>/<id>/<UTC timestamp>.jpg   privacy-filtered frames only
//	catalog/<name>.json                        last good catalog snapshot
//	audit.jsonl                                one line per frame request
package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const tsLayout = "20060102T150405.000Z"

var safeSegment = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// Store is safe for concurrent use.
type Store struct {
	root    string
	auditMu sync.Mutex
}

// New creates the data directories.
func New(root string) (*Store, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	for _, d := range []string{"frames", "catalog"} {
		if err := os.MkdirAll(filepath.Join(abs, d), 0o755); err != nil {
			return nil, fmt.Errorf("create data dir: %w", err)
		}
	}
	return &Store{root: abs}, nil
}

// Root is the absolute data directory.
func (s *Store) Root() string { return s.root }

// FramesRoot is the absolute frames directory.
func (s *Store) FramesRoot() string { return filepath.Join(s.root, "frames") }

func (s *Store) cameraDir(source, id string) (string, error) {
	if !safeSegment.MatchString(source) || !safeSegment.MatchString(id) || strings.Contains(source+id, "..") {
		return "", fmt.Errorf("unsafe camera key %q:%q", source, id)
	}
	return filepath.Join(s.root, "frames", source, id), nil
}

func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmp.Name())
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// SaveFrame writes a filtered JPEG and returns its absolute path.
func (s *Store) SaveFrame(source, id string, at time.Time, jpeg []byte) (string, error) {
	dir, err := s.cameraDir(source, id)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create frame dir: %w", err)
	}
	path := filepath.Join(dir, at.UTC().Format(tsLayout)+".jpg")
	if err := writeAtomic(path, jpeg); err != nil {
		return "", fmt.Errorf("save frame: %w", err)
	}
	return path, nil
}

// StoredFrame is a frame file found on disk.
type StoredFrame struct {
	Path       string
	CapturedAt time.Time
	Bytes      int
}

// LatestFrame returns the newest frame of a camera, or ok=false when there is none.
func (s *Store) LatestFrame(source, id string) (StoredFrame, bool, error) {
	frames, err := s.frames(source, id)
	if err != nil || len(frames) == 0 {
		return StoredFrame{}, false, err
	}
	return frames[len(frames)-1], true, nil
}

func (s *Store) frames(source, id string) ([]StoredFrame, error) {
	dir, err := s.cameraDir(source, id)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []StoredFrame
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".jpg") {
			continue
		}
		at, err := time.Parse(tsLayout, strings.TrimSuffix(name, ".jpg"))
		if err != nil {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, StoredFrame{Path: filepath.Join(dir, name), CapturedAt: at, Bytes: int(info.Size())})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CapturedAt.Before(out[j].CapturedAt) })
	return out, nil
}

// Prune keeps at most keep frames of one camera and deletes any older than
// retention. The newest frame is always kept. keep <= 0 means no count limit.
func (s *Store) Prune(source, id string, retention time.Duration, keep int, now time.Time) error {
	frames, err := s.frames(source, id)
	if err != nil {
		return err
	}
	var errs []error
	for i, f := range frames {
		newestFirst := len(frames) - 1 - i // 0 for the newest frame
		if newestFirst == 0 {
			break
		}
		tooMany := keep > 0 && newestFirst >= keep
		if tooMany || now.Sub(f.CapturedAt) > retention {
			if err := os.Remove(f.Path); err != nil && !errors.Is(err, os.ErrNotExist) {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

// Snapshot is a catalog saved with the time it was fetched.
type Snapshot[T any] struct {
	FetchedAt time.Time `json:"fetched_at"`
	Items     []T       `json:"items"`
}

func (s *Store) catalogPath(name string) (string, error) {
	if !safeSegment.MatchString(name) {
		return "", fmt.Errorf("unsafe catalog name %q", name)
	}
	return filepath.Join(s.root, "catalog", name+".json"), nil
}

// SaveSnapshot writes a catalog snapshot.
func SaveSnapshot[T any](s *Store, name string, snap Snapshot[T]) error {
	path, err := s.catalogPath(name)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(path, data)
}

// LoadSnapshot reads a catalog snapshot; ok=false when none was saved yet.
func LoadSnapshot[T any](s *Store, name string) (Snapshot[T], bool, error) {
	var snap Snapshot[T]
	path, err := s.catalogPath(name)
	if err != nil {
		return snap, false, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return snap, false, nil
	}
	if err != nil {
		return snap, false, err
	}
	if err := json.Unmarshal(data, &snap); err != nil {
		return snap, false, fmt.Errorf("read catalog %s: %w", name, err)
	}
	return snap, true, nil
}

// AuditEntry records who asked for which camera and what happened.
type AuditEntry struct {
	At      time.Time `json:"at"`
	Caller  string    `json:"caller"`
	Camera  string    `json:"camera"`
	Action  string    `json:"action"`
	Outcome string    `json:"outcome"` // "fetched", "cached", "stale", "error"
	Detail  string    `json:"detail,omitempty"`
}

// SourceAudit counts frame outcomes for one source.
type SourceAudit struct {
	Fetched, Cached, Stale, Errors int
	LastAt                         time.Time
	LastError                      string
	LastErrorAt                    time.Time
}

// AuditSummary counts frame outcomes per source ("bmatraffic", "itic") from
// the last maxBytes of audit.jsonl, plus the time of the newest entry per source.
func (s *Store) AuditSummary(maxBytes int64) (map[string]*SourceAudit, error) {
	s.auditMu.Lock()
	defer s.auditMu.Unlock()
	out := map[string]*SourceAudit{}
	f, err := os.Open(filepath.Join(s.root, "audit.jsonl"))
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	start := max(int64(0), info.Size()-maxBytes)
	buf := make([]byte, info.Size()-start)
	if _, err := f.ReadAt(buf, start); err != nil {
		return nil, err
	}
	lines := strings.Split(string(buf), "\n")
	if start > 0 && len(lines) > 0 {
		lines = lines[1:] // first line may be cut in half
	}
	for _, line := range lines {
		var e AuditEntry
		if line == "" || json.Unmarshal([]byte(line), &e) != nil {
			continue
		}
		source, _, ok := strings.Cut(e.Camera, ":")
		if !ok {
			continue
		}
		a := out[source]
		if a == nil {
			a = &SourceAudit{}
			out[source] = a
		}
		switch e.Outcome {
		case "fetched":
			a.Fetched++
		case "cached":
			a.Cached++
		case "stale":
			a.Stale++
		case "error":
			a.Errors++
			a.LastError = e.Detail
			a.LastErrorAt = e.At
		}
		if e.At.After(a.LastAt) {
			a.LastAt = e.At
		}
	}
	return out, nil
}

// Audit appends one entry to audit.jsonl.
func (s *Store) Audit(e AuditEntry) error {
	line, err := json.Marshal(e)
	if err != nil {
		return err
	}
	s.auditMu.Lock()
	defer s.auditMu.Unlock()
	f, err := os.OpenFile(filepath.Join(s.root, "audit.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(line, '\n'))
	return err
}
