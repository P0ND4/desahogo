package history

import (
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/category"
	"testing"
	"time"
)

const mb = int64(1_000_000)

func snap(id string, at time.Time, free int64, cats map[category.CategoryID]int64, folders ...FolderSize) Snapshot {
	return Snapshot{
		SnapshotSummary: SnapshotSummary{ID: id, TakenAt: at, DiskTotal: 1000_000 * mb, DiskFree: free},
		Categories:      cats,
		Folders:         folders,
	}
}

func TestSnapshotIDIsSortableAndValid(t *testing.T) {
	at := time.Date(2026, 11, 28, 10, 15, 0, 123_000_000, time.FixedZone("x", 3600))
	id := SnapshotID(at)
	if id != "20261128T091500123Z" {
		t.Fatalf("id = %q", id)
	}
	if !ValidSnapshotID(id) {
		t.Fatalf("own id rejected")
	}
	for _, bad := range []string{"", "../x", "20261128T091500123", "20261128T091500123Z/..", "2026112xT091500123Z"} {
		if ValidSnapshotID(bad) {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestCompareSnapshotsReportsCategoryAndFolderDeltas(t *testing.T) {
	t0 := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	from := snap("a", t0, 300_000*mb,
		map[category.CategoryID]int64{category.CategoryDeveloper: 10_000 * mb, category.CategoryCaches: 4_000 * mb, category.CategoryVideos: 500 * mb},
		FolderSize{"/Users/you/Library/Containers/com.docker.docker", 20_000 * mb},
		FolderSize{"/Users/you/Movies", 9_000 * mb},
		FolderSize{"/Users/you/Old", 3_000 * mb},
		FolderSize{"/Users/you/Stable", 1_000 * mb},
	)
	to := snap("b", t0.Add(7*24*time.Hour), 290_000*mb,
		map[category.CategoryID]int64{category.CategoryDeveloper: 15_000 * mb, category.CategoryCaches: 4_000 * mb, category.CategoryLogs: 200 * mb},
		FolderSize{"/Users/you/Library/Containers/com.docker.docker", 25_000 * mb},
		FolderSize{"/Users/you/Movies", 7_000 * mb},
		FolderSize{"/Users/you/Stable", 1_050 * mb},
		FolderSize{"/Users/you/Downloads/new", 800 * mb},
	)
	r := CompareSnapshots(from, to, GrowthOptions{Home: "/Users/you", MinDelta: 100 * mb, Limit: 10})

	if r.From.ID != "a" || r.To.ID != "b" || r.FreeDelta != -10_000*mb {
		t.Fatalf("header = %+v / %+v / %d", r.From, r.To, r.FreeDelta)
	}
	if r.Days != 7 {
		t.Fatalf("days = %v", r.Days)
	}
	wantCats := []CategoryDelta{
		{Category: category.CategoryDeveloper, Before: 10_000 * mb, After: 15_000 * mb, Delta: 5_000 * mb},
		{Category: category.CategoryVideos, Before: 500 * mb, After: 0, Delta: -500 * mb},
		{Category: category.CategoryLogs, Before: 0, After: 200 * mb, Delta: 200 * mb},
	}
	if len(r.Categories) != len(wantCats) {
		t.Fatalf("categories = %+v", r.Categories)
	}
	for i, w := range wantCats {
		g := r.Categories[i]
		if g.Category != w.Category || g.Before != w.Before || g.After != w.After || g.Delta != w.Delta {
			t.Errorf("category %d = %+v, want %+v", i, g, w)
		}
		if g.Color != category.CategoryByID(w.Category).Color {
			t.Errorf("category %d color = %q", i, g.Color)
		}
	}

	if len(r.Grew) != 2 {
		t.Fatalf("grew = %+v", r.Grew)
	}
	if g := r.Grew[0]; g.Path != "/Users/you/Library/Containers/com.docker.docker" || g.Display != "~/Library/Containers/com.docker.docker" ||
		g.Delta != 5_000*mb || g.Status != FolderGrew {
		t.Errorf("grew[0] = %+v", g)
	}
	if g := r.Grew[1]; g.Path != "/Users/you/Downloads/new" || g.Before != 0 || g.After != 800*mb || g.Status != FolderAppeared {
		t.Errorf("grew[1] = %+v", g)
	}
	if len(r.Shrank) != 2 {
		t.Fatalf("shrank = %+v", r.Shrank)
	}
	if s := r.Shrank[0]; s.Path != "/Users/you/Old" || s.After != 0 || s.Delta != -3_000*mb || s.Status != FolderDisappeared {
		t.Errorf("shrank[0] = %+v", s)
	}
	if s := r.Shrank[1]; s.Path != "/Users/you/Movies" || s.Delta != -2_000*mb || s.Status != FolderShrank {
		t.Errorf("shrank[1] = %+v", s)
	}
}

func TestCompareSnapshotsKeepsTheDeepestFolderThatExplainsTheGrowth(t *testing.T) {
	t0 := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	from := snap("a", t0, 0, nil,
		FolderSize{"/Users/you", 100_000 * mb},
		FolderSize{"/Users/you/Library", 50_000 * mb},
		FolderSize{"/Users/you/Library/Caches", 4_000 * mb},
		FolderSize{"/Users/you/Projects", 10_000 * mb},
		FolderSize{"/Users/you/Projects/a", 2_000 * mb},
		FolderSize{"/Users/you/Projects/b", 2_000 * mb},
	)
	to := snap("b", t0.Add(time.Hour), 0, nil,
		FolderSize{"/Users/you", 104_000 * mb},
		FolderSize{"/Users/you/Library", 52_000 * mb},
		FolderSize{"/Users/you/Library/Caches", 6_000 * mb},
		FolderSize{"/Users/you/Projects", 12_000 * mb},
		FolderSize{"/Users/you/Projects/a", 3_000 * mb},
		FolderSize{"/Users/you/Projects/b", 3_000 * mb},
	)
	r := CompareSnapshots(from, to, GrowthOptions{Home: "/Users/you", MinDelta: 100 * mb, Limit: 10})
	var got []string
	for _, g := range r.Grew {
		got = append(got, g.Display)
	}
	// ~/Library is explained by Caches; ~ and Projects are split between two children.
	want := []string{"~", "~/Library/Caches", "~/Projects", "~/Projects/a", "~/Projects/b"}
	if len(got) != len(want) {
		t.Fatalf("grew = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("grew = %v, want %v", got, want)
		}
	}
}

func TestCompareSnapshotsAppliesTheThresholdAndLimit(t *testing.T) {
	t0 := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	from := snap("a", t0, 0, nil, FolderSize{"/a", 1000 * mb}, FolderSize{"/b", 1000 * mb}, FolderSize{"/c", 1000 * mb})
	to := snap("b", t0, 0, nil, FolderSize{"/a", 1099 * mb}, FolderSize{"/b", 1300 * mb}, FolderSize{"/c", 1200 * mb})
	r := CompareSnapshots(from, to, GrowthOptions{MinDelta: 100 * mb, Limit: 1})
	if len(r.Grew) != 1 || r.Grew[0].Path != "/b" || r.Grew[0].Display != "/b" {
		t.Fatalf("grew = %+v", r.Grew)
	}
	if r.Grew == nil || r.Shrank == nil || r.Categories == nil {
		t.Fatalf("lists must be empty, not nil: %+v", r)
	}
}

func TestDefaultBaselinePrefersAWeekOldSnapshot(t *testing.T) {
	day := 24 * time.Hour
	t0 := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	sums := []SnapshotSummary{
		{ID: "c", TakenAt: t0.Add(9 * day)},
		{ID: "a", TakenAt: t0},
		{ID: "b", TakenAt: t0.Add(2 * day)},
		{ID: "d", TakenAt: t0.Add(10 * day)},
	}
	if got := DefaultBaseline(sums, 7*day); got != "b" {
		t.Fatalf("baseline = %q, want b", got)
	}
	// Nothing a week old: the oldest one.
	if got := DefaultBaseline(sums[:1:1], 7*day); got != "" {
		t.Fatalf("single snapshot baseline = %q", got)
	}
	recent := []SnapshotSummary{{ID: "x", TakenAt: t0}, {ID: "y", TakenAt: t0.Add(day)}, {ID: "z", TakenAt: t0.Add(2 * day)}}
	if got := DefaultBaseline(recent, 7*day); got != "x" {
		t.Fatalf("recent baseline = %q, want x", got)
	}
}

func TestPruneFreeSamplesDropsOldOnesAndSorts(t *testing.T) {
	now := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	in := []FreeSample{
		{At: now.Add(-time.Hour), Free: 3},
		{At: now.Add(-91 * 24 * time.Hour), Free: 1},
		{At: now.Add(-89 * 24 * time.Hour), Free: 2},
	}
	got := PruneFreeSamples(in, now, 90*24*time.Hour)
	if len(got) != 2 || got[0].Free != 2 || got[1].Free != 3 {
		t.Fatalf("pruned = %+v", got)
	}
}

func TestDisplayPath(t *testing.T) {
	cases := map[string]string{"/Users/you": "~", "/Users/you/Movies": "~/Movies", "/Users/youth": "/Users/youth", "/Library": "/Library"}
	for in, want := range cases {
		if got := DisplayPath(in, "/Users/you"); got != want {
			t.Errorf("DisplayPath(%q) = %q, want %q", in, got, want)
		}
	}
	if got := DisplayPath("/x", ""); got != "/x" {
		t.Errorf("no home: %q", got)
	}
}
