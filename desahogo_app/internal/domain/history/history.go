package history

import (
	"fmt"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/category"
	"regexp"
	"sort"
	"strings"
	"time"
)

// SnapshotSummary is the header of a scan snapshot: when it was taken and how
// full the disk was.
type SnapshotSummary struct {
	ID           string    `json:"id"`
	TakenAt      time.Time `json:"takenAt"`
	DiskTotal    int64     `json:"diskTotal"`
	DiskFree     int64     `json:"diskFree"`
	ScannedBytes int64     `json:"scannedBytes"`
	ScannedFiles int64     `json:"scannedFiles"`
}

// FolderSize is the size of one watched folder at snapshot time.
type FolderSize struct {
	Path  string `json:"path"`
	Bytes int64  `json:"bytes"`
}

// Snapshot is the compact record kept after every full scan.
type Snapshot struct {
	SnapshotSummary
	Categories map[category.CategoryID]int64 `json:"categories"`
	// Folders are the watched folders, largest first.
	Folders []FolderSize `json:"folders"`
}

// FreeSample is one reading of the free space of the startup disk.
type FreeSample struct {
	At    time.Time `json:"at"`
	Free  int64     `json:"free"`
	Total int64     `json:"total"`
}

// snapshotIDLayout is the UTC time down to milliseconds, so IDs sort by time.
const snapshotIDLayout = "20060102T150405"

var snapshotIDPattern = regexp.MustCompile(`^[0-9]{8}T[0-9]{9}Z$`)

// SnapshotID derives the identifier of a snapshot taken at t.
func SnapshotID(t time.Time) string {
	u := t.UTC()
	ms := u.Nanosecond() / int(time.Millisecond)
	return fmt.Sprintf("%s%03dZ", u.Format(snapshotIDLayout), ms)
}

// ValidSnapshotID reports whether id has the exact shape SnapshotID produces.
func ValidSnapshotID(id string) bool { return snapshotIDPattern.MatchString(id) }

// FolderStatus tells how a watched folder changed between two snapshots.
type FolderStatus string

const (
	FolderGrew   FolderStatus = "grew"
	FolderShrank FolderStatus = "shrank"
	// FolderAppeared was not watched before: new, or under the size floor.
	FolderAppeared FolderStatus = "appeared"
	// FolderDisappeared is no longer watched: removed, or under the size floor.
	FolderDisappeared FolderStatus = "disappeared"
)

// FolderDelta is the change of one watched folder.
type FolderDelta struct {
	Path string `json:"path"`
	// Display is Path with the home folder shown as "~".
	Display string       `json:"display"`
	Before  int64        `json:"before"`
	After   int64        `json:"after"`
	Delta   int64        `json:"delta"`
	Status  FolderStatus `json:"status"`
}

// CategoryDelta is the change of one category's total size.
type CategoryDelta struct {
	Category category.CategoryID `json:"category"`
	Color    string              `json:"color"`
	Before   int64               `json:"before"`
	After    int64               `json:"after"`
	Delta    int64               `json:"delta"`
}

// GrowthReport compares two snapshots.
type GrowthReport struct {
	From SnapshotSummary `json:"from"`
	To   SnapshotSummary `json:"to"`
	// Days between both snapshots.
	Days         float64         `json:"days"`
	FreeDelta    int64           `json:"freeDelta"`
	ScannedDelta int64           `json:"scannedDelta"`
	Categories   []CategoryDelta `json:"categories"`
	// Grew is largest growth first; Shrank largest decrease first.
	Grew   []FolderDelta `json:"grew"`
	Shrank []FolderDelta `json:"shrank"`
}

// GrowthOptions tunes CompareSnapshots.
type GrowthOptions struct {
	Home string
	// MinDelta is the smallest absolute folder change reported.
	MinDelta int64
	// Limit is the most folders each list keeps; 0 keeps all.
	Limit int
}

// explainShare is how much of a folder's change one subfolder must account for
// to hide the folder: the subfolder already tells where the space went.
const explainShare = 0.8

// CompareSnapshots reports what changed from one snapshot to a later one.
func CompareSnapshots(from, to Snapshot, opt GrowthOptions) GrowthReport {
	r := GrowthReport{
		From:         from.SnapshotSummary,
		To:           to.SnapshotSummary,
		Days:         to.TakenAt.Sub(from.TakenAt).Hours() / 24,
		FreeDelta:    to.DiskFree - from.DiskFree,
		ScannedDelta: to.ScannedBytes - from.ScannedBytes,
		Categories:   compareCategories(from.Categories, to.Categories),
		Grew:         []FolderDelta{},
		Shrank:       []FolderDelta{},
	}

	before := make(map[string]int64, len(from.Folders))
	for _, f := range from.Folders {
		before[f.Path] = f.Bytes
	}
	var deltas []FolderDelta
	seen := make(map[string]bool, len(to.Folders))
	for _, f := range to.Folders {
		seen[f.Path] = true
		b, ok := before[f.Path]
		d := FolderDelta{Path: f.Path, Before: b, After: f.Bytes, Delta: f.Bytes - b}
		switch {
		case !ok:
			d.Status = FolderAppeared
		case d.Delta >= 0:
			d.Status = FolderGrew
		default:
			d.Status = FolderShrank
		}
		deltas = append(deltas, d)
	}
	for _, f := range from.Folders {
		if !seen[f.Path] {
			deltas = append(deltas, FolderDelta{Path: f.Path, Before: f.Bytes, Delta: -f.Bytes, Status: FolderDisappeared})
		}
	}

	var grew, shrank []FolderDelta
	for _, d := range deltas {
		if abs64(d.Delta) < opt.MinDelta || d.Delta == 0 {
			continue
		}
		d.Display = DisplayPath(d.Path, opt.Home)
		if d.Delta > 0 {
			grew = append(grew, d)
		} else {
			shrank = append(shrank, d)
		}
	}
	r.Grew = append(r.Grew, topDeltas(grew, opt.Limit)...)
	r.Shrank = append(r.Shrank, topDeltas(shrank, opt.Limit)...)
	return r
}

// topDeltas drops folders explained by one subfolder and sorts by size of change.
func topDeltas(ds []FolderDelta, limit int) []FolderDelta {
	kept := make([]FolderDelta, 0, len(ds))
	for _, d := range ds {
		if !explainedByChild(d, ds) {
			kept = append(kept, d)
		}
	}
	sort.Slice(kept, func(i, j int) bool {
		a, b := abs64(kept[i].Delta), abs64(kept[j].Delta)
		if a != b {
			return a > b
		}
		return kept[i].Display < kept[j].Display
	})
	if limit > 0 && len(kept) > limit {
		kept = kept[:limit]
	}
	return kept
}

func explainedByChild(d FolderDelta, all []FolderDelta) bool {
	prefix := d.Path + "/"
	if d.Path == "/" {
		prefix = "/"
	}
	need := float64(abs64(d.Delta)) * explainShare
	for _, c := range all {
		if c.Path != d.Path && strings.HasPrefix(c.Path, prefix) && float64(abs64(c.Delta)) >= need {
			return true
		}
	}
	return false
}

func compareCategories(from, to map[category.CategoryID]int64) []CategoryDelta {
	out := []CategoryDelta{}
	ids := make(map[category.CategoryID]bool, len(from)+len(to))
	for id := range from {
		ids[id] = true
	}
	for id := range to {
		ids[id] = true
	}
	for id := range ids {
		d := CategoryDelta{Category: id, Color: category.CategoryByID(id).Color, Before: from[id], After: to[id]}
		d.Delta = d.After - d.Before
		if d.Delta != 0 {
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := abs64(out[i].Delta), abs64(out[j].Delta)
		if a != b {
			return a > b
		}
		return out[i].Category < out[j].Category
	})
	return out
}

// DefaultBaseline picks the snapshot to compare the latest one with: the most
// recent one at least minAge older, else the oldest. "" when there is only one.
func DefaultBaseline(sums []SnapshotSummary, minAge time.Duration) string {
	if len(sums) < 2 {
		return ""
	}
	sorted := append([]SnapshotSummary(nil), sums...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].TakenAt.Before(sorted[j].TakenAt) })
	latest := sorted[len(sorted)-1]
	for i := len(sorted) - 2; i >= 0; i-- {
		if latest.TakenAt.Sub(sorted[i].TakenAt) >= minAge {
			return sorted[i].ID
		}
	}
	return sorted[0].ID
}

// PruneFreeSamples keeps the samples newer than maxAge, oldest first.
func PruneFreeSamples(samples []FreeSample, now time.Time, maxAge time.Duration) []FreeSample {
	cutoff := now.Add(-maxAge)
	out := make([]FreeSample, 0, len(samples))
	for _, s := range samples {
		if !s.At.Before(cutoff) {
			out = append(out, s)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}

// DisplayPath shows the home folder as "~".
func DisplayPath(p, home string) string {
	if home == "" || home == "/" {
		return p
	}
	if p == home {
		return "~"
	}
	if strings.HasPrefix(p, home+"/") {
		return "~" + p[len(home):]
	}
	return p
}

func abs64(n int64) int64 {
	if n < 0 {
		return -n
	}
	return n
}
