package duplicates

import (
	"testing"
	"time"
)

func TestSkipDirForDuplicates(t *testing.T) {
	home := "/Users/you"
	cases := map[string]bool{
		"/Users/you":                                       false,
		"/Users/you/Pictures":                              false,
		"/Users/you/Downloads/old-project":                 false,
		"/Users/you/Library":                               true,
		"/Users/you/.Trash":                                true,
		"/Users/you/.config":                               true,
		"/Users/you/code/app/.git":                         true,
		"/Users/you/code/app/node_modules":                 true,
		"/Users/you/Applications/Tool.app":                 true,
		"/Users/you/Pictures/Photos Library.photoslibrary": true,
		"/Users/you/Movies/Edit.fcpbundle":                 true,
		"/Users/you/Music/Song.logicx":                     true,
		"/Users/you/Downloads/Thing.APP":                   true,
		"/Users/you/VMs/disk.sparsebundle":                 true,
		"/Users/you/Documents/Library":                     false, // only the home Library is skipped
		"/Users/you/Documents/app.backup":                  false,
	}
	for dir, want := range cases {
		if got := SkipDirForDuplicates(home, dir); got != want {
			t.Errorf("SkipDirForDuplicates(%q) = %v, want %v", dir, got, want)
		}
	}
}

func TestPickDuplicateKeeperPrefersOldestThenShortestPath(t *testing.T) {
	old := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := old.Add(time.Hour)
	files := []KeeperCandidate{
		{Path: "/Users/you/Downloads/photo copy.jpg", Modified: newer},
		{Path: "/Users/you/Pictures/trip/photo.jpg", Modified: old},
		{Path: "/Users/you/Pictures/photo.jpg", Modified: old},
	}
	if got := PickDuplicateKeeper(files); got != 2 {
		t.Fatalf("keeper = %d, want 2 (oldest, then shortest path)", got)
	}
	tie := []KeeperCandidate{{Path: "/b/x", Modified: old}, {Path: "/a/x", Modified: old}}
	if got := PickDuplicateKeeper(tie); got != 1 {
		t.Fatalf("keeper = %d, want 1 (same length: alphabetical)", got)
	}
	if got := PickDuplicateKeeper(nil); got != -1 {
		t.Fatalf("keeper of nothing = %d, want -1", got)
	}
}
