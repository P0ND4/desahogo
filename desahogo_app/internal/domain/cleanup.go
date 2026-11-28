package domain

import (
	"path/filepath"
	"strings"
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

// IsSafeToTrash reports whether a user-chosen path may be moved to the Trash.
// Allowed: anything inside the user home except protected folders and trees,
// and application bundles placed directly in /Applications.
func IsSafeToTrash(home, path string) bool {
	if path == "" || !filepath.IsAbs(path) {
		return false
	}
	p := filepath.Clean(path)
	h := filepath.Clean(home)

	if filepath.Dir(p) == "/Applications" && strings.HasSuffix(p, ".app") {
		return true
	}
	if !strings.HasPrefix(p, h+"/") {
		return false
	}
	rel := p[len(h)+1:]
	for _, f := range protectedHomeFolders {
		if rel == f {
			return false
		}
	}
	for _, tree := range protectedHomeTrees {
		if rel == tree || strings.HasPrefix(rel, tree+"/") {
			return false
		}
	}
	return true
}
