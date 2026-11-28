package duplicates

import (
	"path/filepath"
	"strings"
	"time"
)

// DuplicateMinBytes is the smallest file the duplicate finder compares.
const DuplicateMinBytes int64 = 1 << 20

// packageExtensions are macOS packages: folders Finder shows as a single
// document. Their files belong together, so the duplicate finder never looks
// inside them (removing one file would break the package).
var packageExtensions = map[string]struct{}{
	".app": {}, ".photoslibrary": {}, ".photolibrary": {}, ".aplibrary": {}, ".musiclibrary": {},
	".tvlibrary": {}, ".imovielibrary": {}, ".theater": {}, ".fcpbundle": {}, ".logicx": {}, ".band": {},
	".bundle": {}, ".framework": {}, ".plugin": {}, ".kext": {}, ".xcarchive": {}, ".xcodeproj": {},
	".xcworkspace": {}, ".dsym": {}, ".sparsebundle": {}, ".pkg": {}, ".rtfd": {}, ".pages": {},
	".numbers": {}, ".key": {}, ".lrdata": {}, ".lrcat-data": {}, ".vmwarevm": {}, ".pvm": {}, ".utm": {},
}

// SkipDirForDuplicates reports whether the duplicate finder must not descend
// into dir: the home Library and Trash, hidden folders (.git included),
// node_modules and macOS packages.
func SkipDirForDuplicates(home, dir string) bool {
	d, h := filepath.Clean(dir), filepath.Clean(home)
	if d == h {
		return false
	}
	if d == filepath.Join(h, "Library") || d == filepath.Join(h, ".Trash") {
		return true
	}
	name := filepath.Base(d)
	if strings.HasPrefix(name, ".") || name == "node_modules" {
		return true
	}
	_, pkg := packageExtensions[strings.ToLower(filepath.Ext(name))]
	return pkg
}

// KeeperCandidate is a copy of a duplicated file.
type KeeperCandidate struct {
	Path     string
	Modified time.Time
}

// PickDuplicateKeeper suggests which copy to keep: the oldest one (likely the
// original), then the shortest path, then the alphabetically first. It returns
// -1 for an empty list. It is only a default selection the user can change.
func PickDuplicateKeeper(files []KeeperCandidate) int {
	best := -1
	for i, f := range files {
		if best < 0 || keepBefore(f, files[best]) {
			best = i
		}
	}
	return best
}

func keepBefore(a, b KeeperCandidate) bool {
	if !a.Modified.Equal(b.Modified) {
		return a.Modified.Before(b.Modified)
	}
	if len(a.Path) != len(b.Path) {
		return len(a.Path) < len(b.Path)
	}
	return a.Path < b.Path
}
