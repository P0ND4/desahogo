package scan

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/category"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/history"
)

const mB = int64(1_000_000)

type memHistoryStore struct {
	mu        sync.Mutex
	snaps     map[string]history.Snapshot
	samples   []history.FreeSample
	saveErr   error
	saves     int
	sampleWrt int
}

func newMemHistoryStore() *memHistoryStore {
	return &memHistoryStore{snaps: map[string]history.Snapshot{}}
}

func (s *memHistoryStore) SaveSnapshot(v history.Snapshot) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saveErr != nil {
		return s.saveErr
	}
	s.saves++
	s.snaps[v.ID] = v
	return nil
}

func (s *memHistoryStore) ids() []string {
	ids := make([]string, 0, len(s.snaps))
	for id := range s.snaps {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

func (s *memHistoryStore) ListSnapshots() ([]history.SnapshotSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []history.SnapshotSummary
	for _, id := range s.ids() {
		out = append(out, s.snaps[id].SnapshotSummary)
	}
	return out, nil
}

func (s *memHistoryStore) LoadSnapshot(id string) (history.Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.snaps[id]
	if !ok {
		return history.Snapshot{}, errors.New("not found")
	}
	return v, nil
}

func (s *memHistoryStore) PruneSnapshots(keep int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	ids := s.ids()
	for len(ids) > keep {
		delete(s.snaps, ids[0])
		ids = ids[1:]
	}
	return nil
}

func (s *memHistoryStore) LoadSamples() ([]history.FreeSample, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]history.FreeSample(nil), s.samples...), nil
}

func (s *memHistoryStore) SaveSamples(v []history.FreeSample) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sampleWrt++
	s.samples = append([]history.FreeSample(nil), v...)
	return nil
}

type mapWalker struct {
	files  map[string]int64
	failed error
}

func (w *mapWalker) Walk(_ context.Context, _ []string, emit func(ports.FileRecord), _ func(string, error)) error {
	for p, s := range w.files {
		emit(ports.FileRecord{Path: p, Size: s})
	}
	return w.failed
}

type stepClock struct {
	mu  sync.Mutex
	now time.Time
}

func (c *stepClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *stepClock) advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	c.mu.Unlock()
}

func newHistoryFixture() (*HistoryService, *memHistoryStore, *fakeDisk, *stepClock) {
	store := newMemHistoryStore()
	disk := &fakeDisk{total: 1000 * gB, free: 300 * gB}
	clock := &stepClock{now: time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)}
	h := NewHistoryService(HistoryDeps{Store: store, Disk: disk, Home: "/Users/you", Now: clock.Now})
	return h, store, disk, clock
}

func indexOf(files map[string]int64) *spaceDir {
	b := newDirIndexBuilder()
	for p, size := range files {
		b.add(p, size, category.CategoryOther)
	}
	return b.finish()
}

func folderPaths(fs []history.FolderSize) map[string]int64 {
	out := map[string]int64{}
	for _, f := range fs {
		out[f.Path] = f.Bytes
	}
	return out
}

func TestWatchFoldersFollowsDepthAndSizeRules(t *testing.T) {
	root := indexOf(map[string]int64{
		"/Users/you/a/b/c/d/e/f.bin":   200 * mB, // depth 4 under home is d; e is too deep
		"/Users/you/small/x.bin":       50 * mB,  // under the size floor
		"/Library/Caches/x/y/z/f.bin":  300 * mB, // depth 3 under / is x
		"/Applications/Big.app/f.bin":  150 * mB,
		"/Users/Shared/tiny/f.bin":     10 * mB,
		"/Users/you/Library/Caches/ok": 100 * mB, // exactly the floor
	})
	got := folderPaths(watchFolders(root, "/Users/you", 100*mB, 2000))
	want := map[string]int64{
		"/Users":                    360 * mB,
		"/Users/you":                350 * mB,
		"/Users/you/a":              200 * mB,
		"/Users/you/a/b":            200 * mB,
		"/Users/you/a/b/c":          200 * mB,
		"/Users/you/a/b/c/d":        200 * mB,
		"/Users/you/Library":        100 * mB,
		"/Users/you/Library/Caches": 100 * mB,
		"/Library":                  300 * mB,
		"/Library/Caches":           300 * mB,
		"/Library/Caches/x":         300 * mB,
		"/Applications":             150 * mB,
		"/Applications/Big.app":     150 * mB,
	}
	if len(got) != len(want) {
		t.Fatalf("folders = %v", got)
	}
	for p, b := range want {
		if got[p] != b {
			t.Errorf("%s = %d, want %d (all: %v)", p, got[p], b, got)
		}
	}
}

func TestWatchFoldersKeepsTheLargestWithinTheCap(t *testing.T) {
	files := map[string]int64{}
	for i := 0; i < 10; i++ {
		files[fmt.Sprintf("/data/f%02d/x.bin", i)] = int64(100+i) * mB
	}
	got := watchFolders(indexOf(files), "/Users/you", 100*mB, 4)
	if len(got) != 4 || got[0].Path != "/data" || got[1].Path != "/data/f09" || got[3].Path != "/data/f07" {
		t.Fatalf("folders = %+v", got)
	}
}

func TestScanRecordsASnapshotAndASample(t *testing.T) {
	h, store, _, _ := newHistoryFixture()
	w := &mapWalker{files: map[string]int64{
		"/Users/you/Library/Caches/a/big.bin": 400 * mB,
		"/Users/you/Movies/m.mov":             900 * mB,
	}}
	svc := NewScanService(w, category.NewClassifier("/Users/you"), 10, time.Now).WithHistory(h)
	if _, err := svc.Scan(context.Background(), []string{"/"}, nil); err != nil {
		t.Fatal(err)
	}
	ov, err := h.History()
	if err != nil {
		t.Fatal(err)
	}
	if len(ov.Snapshots) != 1 || len(ov.Samples) != 1 {
		t.Fatalf("overview = %+v", ov)
	}
	s := ov.Snapshots[0]
	if s.ID != "20261101T090000000Z" || s.DiskFree != 300*gB || s.DiskTotal != 1000*gB ||
		s.ScannedBytes != 1300*mB || s.ScannedFiles != 2 {
		t.Fatalf("summary = %+v", s)
	}
	full, _ := store.LoadSnapshot(s.ID)
	if full.Categories[category.CategoryCaches] != 400*mB || full.Categories[category.CategoryVideos] != 900*mB {
		t.Fatalf("categories = %v", full.Categories)
	}
	if got := folderPaths(full.Folders); got["/Users/you/Library/Caches/a"] != 400*mB || got["/Users/you/Movies"] != 900*mB {
		t.Fatalf("folders = %v", got)
	}
	if ov.Samples[0].Free != 300*gB || ov.Home != "/Users/you" {
		t.Fatalf("sample = %+v", ov.Samples[0])
	}
}

func TestAFailedScanRecordsNothing(t *testing.T) {
	h, store, _, _ := newHistoryFixture()
	w := &mapWalker{files: map[string]int64{"/a/b": 1}, failed: context.Canceled}
	svc := NewScanService(w, category.NewClassifier("/Users/you"), 10, time.Now).WithHistory(h)
	if _, err := svc.Scan(context.Background(), []string{"/"}, nil); err == nil {
		t.Fatal("expected the walk error")
	}
	if store.saves != 0 || store.sampleWrt != 0 {
		t.Fatalf("saved %d snapshots, %d sample writes", store.saves, store.sampleWrt)
	}
}

func TestAHistoryErrorDoesNotFailTheScan(t *testing.T) {
	h, store, _, _ := newHistoryFixture()
	store.saveErr = errors.New("disk full")
	svc := NewScanService(&mapWalker{files: map[string]int64{"/a/b": 1}}, category.NewClassifier("/Users/you"), 10, time.Now).WithHistory(h)
	if _, err := svc.Scan(context.Background(), []string{"/"}, nil); err != nil {
		t.Fatalf("scan failed: %v", err)
	}
}

func TestRecordScanKeepsTheLastSixtySnapshots(t *testing.T) {
	h, store, _, clock := newHistoryFixture()
	for i := 0; i < 62; i++ {
		if err := h.recordScan(ScanResult{}, indexOf(nil)); err != nil {
			t.Fatal(err)
		}
		clock.advance(time.Hour)
	}
	ov, _ := h.History()
	if len(store.snaps) != 60 || len(ov.Snapshots) != 60 || ov.Snapshots[0].ID != "20261101T110000000Z" {
		t.Fatalf("kept %d snapshots, first %s", len(store.snaps), ov.Snapshots[0].ID)
	}
}

func TestObserveFreeSamplesAtMostHourlyAndKeepsNinetyDays(t *testing.T) {
	h, store, _, clock := newHistoryFixture()
	store.samples = []history.FreeSample{{At: clock.Now().Add(-100 * 24 * time.Hour), Free: 1}}
	h.ObserveFree(1000*gB, 10*gB)
	clock.advance(30 * time.Minute)
	h.ObserveFree(1000*gB, 11*gB) // throttled
	clock.advance(31 * time.Minute)
	h.ObserveFree(1000*gB, 12*gB)
	if store.sampleWrt != 2 {
		t.Fatalf("sample writes = %d, want 2", store.sampleWrt)
	}
	if len(store.samples) != 2 || store.samples[0].Free != 10*gB || store.samples[1].Free != 12*gB {
		t.Fatalf("samples = %+v", store.samples)
	}
	// A scan always records a sample, even right after one.
	if err := h.recordScan(ScanResult{}, indexOf(nil)); err != nil {
		t.Fatal(err)
	}
	if len(store.samples) != 3 {
		t.Fatalf("samples after scan = %d", len(store.samples))
	}
}

func TestCompareUsesTheDefaultBaselineAndValidatesIDs(t *testing.T) {
	h, _, disk, clock := newHistoryFixture()
	if _, err := h.Compare("", ""); !errors.Is(err, ErrNotEnoughSnapshots) {
		t.Fatalf("compare with no snapshots: %v", err)
	}
	sizes := []int64{1000, 1500, 4000}
	for i, size := range sizes {
		disk.set(int64(300-i*10) * gB)
		root := indexOf(map[string]int64{"/Users/you/Docker/disk.img": size * mB})
		if err := h.recordScan(ScanResult{}, root); err != nil {
			t.Fatal(err)
		}
		clock.advance(4 * 24 * time.Hour)
	}
	ov, _ := h.History()
	if ov.DefaultFromID != ov.Snapshots[0].ID {
		t.Fatalf("default from = %s, want the 8-day-old %s", ov.DefaultFromID, ov.Snapshots[0].ID)
	}
	r, err := h.Compare("", "")
	if err != nil {
		t.Fatal(err)
	}
	if r.From.ID != ov.Snapshots[0].ID || r.To.ID != ov.Snapshots[2].ID || r.FreeDelta != -20*gB {
		t.Fatalf("report = %+v", r)
	}
	if len(r.Grew) == 0 || r.Grew[0].Display != "~/Docker" || r.Grew[0].Delta != 3000*mB {
		t.Fatalf("grew = %+v", r.Grew)
	}
	r, err = h.Compare(ov.Snapshots[1].ID, "")
	if err != nil || r.From.ID != ov.Snapshots[1].ID {
		t.Fatalf("explicit compare = %+v, %v", r.From, err)
	}
	if _, err := h.Compare("../x", ""); !errors.Is(err, ErrSnapshotNotFound) {
		t.Fatalf("unknown id: %v", err)
	}
	if _, err := h.Compare(ov.Snapshots[2].ID, ov.Snapshots[2].ID); !errors.Is(err, ErrInvalidComparison) {
		t.Fatalf("same id: %v", err)
	}
}
