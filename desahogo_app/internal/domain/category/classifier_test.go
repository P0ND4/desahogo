package category_test

import (
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/category"
)

func TestClassifierAssignsCategoryAndGroup(t *testing.T) {
	c := category.NewClassifier("/Users/ana")

	cases := []struct {
		name      string
		path      string
		wantCat   category.CategoryID
		wantGroup string
	}{
		{"app bundle groups by bundle", "/Applications/Slack.app/Contents/MacOS/Slack", category.CategoryApps, "/Applications/Slack.app"},
		{"user app bundle", "/Users/ana/Applications/Tool.app/Contents/Info.plist", category.CategoryApps, "/Users/ana/Applications/Tool.app"},
		{"user caches group by first child", "/Users/ana/Library/Caches/com.spotify.client/Data/a.bin", category.CategoryCaches, "/Users/ana/Library/Caches/com.spotify.client"},
		{"user logs", "/Users/ana/Library/Logs/DiagnosticReports/x.ips", category.CategoryLogs, "/Users/ana/Library/Logs/DiagnosticReports"},
		{"system logs", "/private/var/log/system.log", category.CategoryLogs, "/private/var/log/system.log"},
		{"node_modules groups by outermost folder", "/Users/ana/code/web/node_modules/react/node_modules/x/index.js", category.CategoryDeveloper, "/Users/ana/code/web/node_modules"},
		{"xcode derived data", "/Users/ana/Library/Developer/Xcode/DerivedData/App-abc/Build/x.o", category.CategoryDeveloper, "/Users/ana/Library/Developer/Xcode/DerivedData/App-abc"},
		{"simulators", "/Users/ana/Library/Developer/CoreSimulator/Devices/ID/data/f", category.CategoryDeveloper, "/Users/ana/Library/Developer/CoreSimulator/Devices"},
		{"docker data", "/Users/ana/Library/Containers/com.docker.docker/Data/vms/0/Docker.raw", category.CategoryDeveloper, "/Users/ana/Library/Containers/com.docker.docker"},
		{"go module cache", "/Users/ana/go/pkg/mod/github.com/x/y.go", category.CategoryDeveloper, "/Users/ana/go/pkg/mod"},
		{"trash", "/Users/ana/.Trash/old.mov", category.CategoryTrash, "/Users/ana/.Trash/old.mov"},
		{"downloads wins over extension", "/Users/ana/Downloads/movie.mp4", category.CategoryDownloads, "/Users/ana/Downloads/movie.mp4"},
		{"downloads nested folder groups by child", "/Users/ana/Downloads/project/a.txt", category.CategoryDownloads, "/Users/ana/Downloads/project"},
		{"ios backups", "/Users/ana/Library/Application Support/MobileSync/Backup/ID/Manifest.db", category.CategoryBackups, "/Users/ana/Library/Application Support/MobileSync/Backup/ID"},
		{"photos library is one group", "/Users/ana/Pictures/Photos Library.photoslibrary/originals/A/1.heic", category.CategoryPhotos, "/Users/ana/Pictures/Photos Library.photoslibrary"},
		{"photo by extension case-insensitive", "/Users/ana/Desktop/IMG_1.HEIC", category.CategoryPhotos, "/Users/ana/Desktop/IMG_1.HEIC"},
		{"video by extension", "/Users/ana/Movies/trip.mov", category.CategoryVideos, "/Users/ana/Movies/trip.mov"},
		{"audio by extension", "/Users/ana/Music/song.flac", category.CategoryAudio, "/Users/ana/Music/song.flac"},
		{"document by extension", "/Users/ana/Documents/cv.pdf", category.CategoryDocuments, "/Users/ana/Documents/cv.pdf"},
		{"archive by extension", "/Users/ana/Desktop/installer.dmg", category.CategoryArchives, "/Users/ana/Desktop/installer.dmg"},
		{"app data in user library", "/Users/ana/Library/Application Support/Code/state.db", category.CategoryAppData, "/Users/ana/Library/Application Support/Code"},
		{"images inside app data stay app data", "/Users/ana/Library/Application Support/Slack/logo.png", category.CategoryAppData, "/Users/ana/Library/Application Support/Slack"},
		{"system files", "/System/Library/Kernels/kernel", category.CategorySystem, "/System/Library"},
		{"usr is system", "/usr/lib/libz.dylib", category.CategorySystem, "/usr/lib"},
		{"system library", "/Library/Frameworks/Python.framework/x", category.CategorySystem, "/Library/Frameworks"},
		{"system caches are caches", "/Library/Caches/com.apple.x/y", category.CategoryCaches, "/Library/Caches/com.apple.x"},
		{"swap is system", "/private/var/vm/swapfile0", category.CategorySystem, "/private/var/vm"},
		{"command line tools are developer", "/Library/Developer/CommandLineTools/usr/bin/clang", category.CategoryDeveloper, "/Library/Developer/CommandLineTools"},
		{"android sdk is developer", "/Users/ana/Library/Android/sdk/platforms/x.jar", category.CategoryDeveloper, "/Users/ana/Library/Android/sdk"},
		{"hidden tool folders are app data", "/Users/ana/.vscode/extensions/x/a.js", category.CategoryAppData, "/Users/ana/.vscode"},
		{"hidden file in home is app data", "/Users/ana/.zsh_history", category.CategoryAppData, "/Users/ana/.zsh_history"},
		{"unknown user file", "/Users/ana/notes.weird", category.CategoryOther, "/Users/ana/notes.weird"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := c.Classify(tc.path)
			if got.Category != tc.wantCat || got.Group != tc.wantGroup {
				t.Fatalf("Classify(%q) = {%s %q}, want {%s %q}", tc.path, got.Category, got.Group, tc.wantCat, tc.wantGroup)
			}
		})
	}
}

func TestEveryCategoryHasMetadata(t *testing.T) {
	seen := map[category.CategoryID]bool{}
	for _, cat := range category.AllCategories() {
		if cat.Name == "" || cat.Description == "" || cat.Color == "" {
			t.Fatalf("category %s has incomplete metadata: %+v", cat.ID, cat)
		}
		if seen[cat.ID] {
			t.Fatalf("duplicate category %s", cat.ID)
		}
		seen[cat.ID] = true
	}
	if len(seen) != 15 {
		t.Fatalf("expected 15 categories, got %d", len(seen))
	}
}
