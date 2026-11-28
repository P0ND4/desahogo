package cleanup

import (
	"path/filepath"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// CleanupTarget is a location whose direct children are regenerable and can
// be moved to the Trash by the quick clean action. The folder itself is kept.
type CleanupTarget struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Path        string `json:"path"`
}

// QuickCleanTargets lists the only locations quick clean is allowed to touch.
// Every entry must be data that apps or tools rebuild on demand.
func QuickCleanTargets(home string) []CleanupTarget {
	h := filepath.Clean(home)
	return []CleanupTarget{
		{"user_caches", "App caches", "Temporary files apps rebuild automatically", h + "/Library/Caches"},
		{"user_logs", "Logs", "Old diagnostic and crash logs", h + "/Library/Logs"},
		{"xcode_derived", "Xcode DerivedData", "Build products Xcode regenerates", h + "/Library/Developer/Xcode/DerivedData"},
		{"simulator_cache", "Simulator caches", "iOS Simulator caches", h + "/Library/Developer/CoreSimulator/Caches"},
		{"npm_cache", "npm cache", "Downloaded npm packages", h + "/.npm/_cacache"},
		{"gradle_cache", "Gradle cache", "Downloaded Gradle dependencies and build caches", h + "/.gradle/caches"},
	}
}

// protectedHomeFolders are folders that must never be trashed as a whole,
// relative to the user home.
var protectedHomeFolders = []string{
	"Library", "Documents", "Desktop", "Downloads", "Pictures", "Movies", "Music",
	"Applications", "Public", ".Trash",
	"Library/Caches", "Library/Logs", "Library/Application Support", "Library/Containers",
	"Library/Group Containers", "Library/Developer", "Library/Preferences", "Library/Mobile Documents",
	"Library/CloudStorage",
}

// protectedHomeTrees are subtrees where nothing may be trashed.
var protectedHomeTrees = []string{".Trash", "Library/Keychains"}

// FoldPath maps a path to the form APFS compares names in by default:
// Unicode NFC and case-insensitive. Comparisons against protected locations
// must use it, or "library" would slip past a check for "Library".
func FoldPath(p string) string {
	return strings.ToLower(norm.NFC.String(p))
}

// IsSafeToTrash reports whether a user-chosen path may be moved to the Trash.
// Allowed: anything inside the user home except protected folders and trees,
// and application bundles placed directly in /Applications. Names compare
// case- and normalization-insensitively, as APFS does by default.
func IsSafeToTrash(home, path string) bool {
	if path == "" || !filepath.IsAbs(path) {
		return false
	}
	p := FoldPath(filepath.Clean(path))
	h := FoldPath(filepath.Clean(home))

	if filepath.Dir(p) == "/applications" && strings.HasSuffix(p, ".app") && filepath.Base(p) != ".app" {
		return true
	}
	if !strings.HasPrefix(p, h+"/") {
		return false
	}
	rel := p[len(h)+1:]
	for _, f := range protectedHomeFolders {
		if rel == FoldPath(f) {
			return false
		}
	}
	for _, tree := range protectedHomeTrees {
		t := FoldPath(tree)
		if rel == t || strings.HasPrefix(rel, t+"/") {
			return false
		}
	}
	return true
}
