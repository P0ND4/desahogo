package scan

import (
	"errors"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/category"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/history"
)

var (
	// ErrNotEnoughSnapshots is returned when there is nothing to compare yet.
	ErrNotEnoughSnapshots = errors.New("at least two scans are needed to compare")
	// ErrSnapshotNotFound is returned for an ID that is not in the history.
	ErrSnapshotNotFound = errors.New("snapshot not found")
	// ErrInvalidComparison is returned when both sides are the same snapshot.
	ErrInvalidComparison = errors.New("choose two different snapshots")
)

// HistoryStore persists scan snapshots and free space samples.
type HistoryStore interface {
	SaveSnapshot(history.Snapshot) error
	// ListSnapshots returns every readable snapshot header, oldest first.
	ListSnapshots() ([]history.SnapshotSummary, error)
	LoadSnapshot(id string) (history.Snapshot, error)
	// PruneSnapshots deletes the oldest snapshots beyond keep.
	PruneSnapshots(keep int) error
	LoadSamples() ([]history.FreeSample, error)
	SaveSamples([]history.FreeSample) error
}

// History policy.
const (
	historyKeepSnapshots = 60
	historyKeepSamples   = 90 * 24 * time.Hour
	historySampleEvery   = time.Hour
	// Watched folders: down to watchHomeDepth levels under the home folder and
	// watchRootDepth under "/", at least watchMinBytes, the largest watchMaxFolders.
	watchHomeDepth  = 4
	watchRootDepth  = 3
	watchMinBytes   = 100 * 1000 * 1000
	watchMaxFolders = 2000
	growthMinDelta  = 100 * 1000 * 1000
	growthLimit     = 30
	baselineMinAge  = 7 * 24 * time.Hour
)

// HistoryDeps groups the collaborators of HistoryService.
type HistoryDeps struct {
	Store    HistoryStore
	Disk     ports.DiskStats
	DiskPath string
	Home     string
	Now      func() time.Time
}

// HistoryOverview is what the history screen shows first.
type HistoryOverview struct {
	// Snapshots are the recorded scans, oldest first.
	Snapshots []history.SnapshotSummary `json:"snapshots"`
	// Samples are free space readings, oldest first.
	Samples []history.FreeSample `json:"samples"`
	// DefaultFromID is the snapshot the latest one is compared with by default.
	DefaultFromID string `json:"defaultFromId"`
	Home          string `json:"home"`
}

// HistoryService records a compact snapshot after every full scan, samples
// free space over time and compares snapshots.
type HistoryService struct {
	deps HistoryDeps

	mu      sync.Mutex
	samples []history.FreeSample
	loaded  bool
}

// NewHistoryService wires the history use case.
func NewHistoryService(d HistoryDeps) *HistoryService {
	if d.DiskPath == "" {
		d.DiskPath = "/"
	}
	if d.Now == nil {
		d.Now = time.Now
	}
	return &HistoryService{deps: d}
}

// recordScan saves the snapshot of a finished scan, keeps the newest ones and
// records a free space sample.
func (h *HistoryService) recordScan(res ScanResult, root *spaceDir) error {
	now := h.deps.Now()
	total, free, diskErr := h.deps.Disk.Usage(h.deps.DiskPath)
	snap := history.Snapshot{
		SnapshotSummary: history.SnapshotSummary{
			ID: history.SnapshotID(now), TakenAt: now.UTC(), DiskTotal: total, DiskFree: free,
			ScannedBytes: res.Report.TotalBytes, ScannedFiles: res.Report.TotalFiles,
		},
		Categories: make(map[category.CategoryID]int64, len(res.Report.Categories)),
		Folders:    watchFolders(root, h.deps.Home, watchMinBytes, watchMaxFolders),
	}
	for _, c := range res.Report.Categories {
		if c.Bytes > 0 {
			snap.Categories[c.ID] = c.Bytes
		}
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if err := h.deps.Store.SaveSnapshot(snap); err != nil {
		return err
	}
	pruneErr := h.deps.Store.PruneSnapshots(historyKeepSnapshots)
	var sampleErr error
	if diskErr == nil {
		sampleErr = h.addSampleLocked(history.FreeSample{At: now.UTC(), Free: free, Total: total}, true)
	}
	return errors.Join(pruneErr, sampleErr)
}

// ObserveFree records a free space reading, at most once per hour.
func (h *HistoryService) ObserveFree(total, free int64) {
	h.mu.Lock()
	defer h.mu.Unlock()
	_ = h.addSampleLocked(history.FreeSample{At: h.deps.Now().UTC(), Free: free, Total: total}, false)
}

func (h *HistoryService) loadSamplesLocked() {
	if h.loaded {
		return
	}
	samples, err := h.deps.Store.LoadSamples()
	if err != nil {
		samples = nil
	}
	h.samples = samples
	h.loaded = true
}

func (h *HistoryService) addSampleLocked(s history.FreeSample, force bool) error {
	h.loadSamplesLocked()
	if n := len(h.samples); !force && n > 0 && s.At.Sub(h.samples[n-1].At) < historySampleEvery {
		return nil
	}
	h.samples = history.PruneFreeSamples(append(h.samples, s), s.At, historyKeepSamples)
	return h.deps.Store.SaveSamples(h.samples)
}

// History lists the recorded scans and the free space series.
func (h *HistoryService) History() (HistoryOverview, error) {
	sums, err := h.deps.Store.ListSnapshots()
	if err != nil {
		return HistoryOverview{}, err
	}
	if sums == nil {
		sums = []history.SnapshotSummary{}
	}
	h.mu.Lock()
	h.loadSamplesLocked()
	samples := append([]history.FreeSample{}, h.samples...)
	h.mu.Unlock()
	return HistoryOverview{
		Snapshots:     sums,
		Samples:       samples,
		DefaultFromID: history.DefaultBaseline(sums, baselineMinAge),
		Home:          h.deps.Home,
	}, nil
}

// Compare reports what changed between two snapshots. An empty toID means the
// latest snapshot; an empty fromID the default baseline for it.
func (h *HistoryService) Compare(fromID, toID string) (history.GrowthReport, error) {
	sums, err := h.deps.Store.ListSnapshots()
	if err != nil {
		return history.GrowthReport{}, err
	}
	if len(sums) < 2 {
		return history.GrowthReport{}, ErrNotEnoughSnapshots
	}
	byID := make(map[string]history.SnapshotSummary, len(sums))
	for _, s := range sums {
		byID[s.ID] = s
	}
	if toID == "" {
		toID = sums[len(sums)-1].ID
	}
	to, ok := byID[toID]
	if !ok {
		return history.GrowthReport{}, ErrSnapshotNotFound
	}
	if fromID == "" {
		var earlier []history.SnapshotSummary
		for _, s := range sums {
			if s.TakenAt.Before(to.TakenAt) || s.ID == to.ID {
				earlier = append(earlier, s)
			}
		}
		fromID = history.DefaultBaseline(earlier, baselineMinAge)
		if fromID == "" {
			return history.GrowthReport{}, ErrNotEnoughSnapshots
		}
	}
	from, ok := byID[fromID]
	if !ok {
		return history.GrowthReport{}, ErrSnapshotNotFound
	}
	if from.ID == to.ID {
		return history.GrowthReport{}, ErrInvalidComparison
	}
	if from.TakenAt.After(to.TakenAt) {
		fromID, toID = toID, fromID
	}
	a, err := h.deps.Store.LoadSnapshot(fromID)
	if err != nil {
		return history.GrowthReport{}, errors.Join(ErrSnapshotNotFound, err)
	}
	b, err := h.deps.Store.LoadSnapshot(toID)
	if err != nil {
		return history.GrowthReport{}, errors.Join(ErrSnapshotNotFound, err)
	}
	return history.CompareSnapshots(a, b, history.GrowthOptions{Home: h.deps.Home, MinDelta: growthMinDelta, Limit: growthLimit}), nil
}

// watchFolders lists the folders of the index worth following over time,
// largest first: at least minBytes, down to watchHomeDepth levels under home
// and watchRootDepth under "/". At most maxN are kept.
func watchFolders(root *spaceDir, home string, minBytes int64, maxN int) []history.FolderSize {
	out := []history.FolderSize{}
	if root == nil {
		return out
	}
	home = path.Clean("/" + home)
	homeDepth := pathDepth(home)
	var walk func(d *spaceDir, p string, depth int)
	walk = func(d *spaceDir, p string, depth int) {
		for _, c := range d.children {
			if c.bytes < minBytes {
				break // children are sorted largest first
			}
			cp := path.Join(p, c.name)
			limit := watchRootDepth
			if home != "/" && (cp == home || strings.HasPrefix(cp, home+"/")) {
				limit = homeDepth + watchHomeDepth
			}
			cd := depth + 1
			leadsHome := home != "/" && strings.HasPrefix(home, cp+"/")
			if cd <= limit {
				out = append(out, history.FolderSize{Path: cp, Bytes: c.bytes})
			}
			if cd < limit || leadsHome {
				walk(c, cp, cd)
			}
		}
	}
	walk(root, "/", 0)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Bytes > out[j].Bytes })
	if maxN > 0 && len(out) > maxN {
		out = out[:maxN]
	}
	return out
}

func pathDepth(p string) int {
	if p == "/" {
		return 0
	}
	return strings.Count(p, "/")
}
