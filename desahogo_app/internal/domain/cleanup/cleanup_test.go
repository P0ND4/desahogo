package cleanup_test

import (
	"strings"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/cleanup"
)

func TestQuickCleanTargetsOnlyCoverRegenerableLocations(t *testing.T) {
	targets := cleanup.QuickCleanTargets("/Users/ana")
	want := map[string]string{
		"user_caches":     "/Users/ana/Library/Caches",
		"user_logs":       "/Users/ana/Library/Logs",
		"xcode_derived":   "/Users/ana/Library/Developer/Xcode/DerivedData",
		"simulator_cache": "/Users/ana/Library/Developer/CoreSimulator/Caches",
		"npm_cache":       "/Users/ana/.npm/_cacache",
		"gradle_cache":    "/Users/ana/.gradle/caches",
	}
	if len(targets) != len(want) {
		t.Fatalf("got %d targets, want %d", len(targets), len(want))
	}
	for _, tg := range targets {
		if want[tg.ID] != tg.Path {
			t.Fatalf("target %s path = %q, want %q", tg.ID, tg.Path, want[tg.ID])
		}
		if tg.Name == "" || tg.Description == "" {
			t.Fatalf("target %s lacks name/description", tg.ID)
		}
	}
}

func TestIsSafeToTrash(t *testing.T) {
	home := "/Users/ana"
	cases := []struct {
		path string
		want bool
	}{
		{"/Users/ana/Downloads/big.dmg", true},
		{"/Users/ana/Library/Caches/com.app", true},
		{"/Users/ana/code/web/node_modules", true},
		{"/Applications/Slack.app", true},
		{"/Users/ana/Applications/Tool.app", true},
		{"/Users/ana", false},
		{"/Users/ana/", false},
		{"/Users/ana/Library", false},
		{"/Users/ana/Documents", false},
		{"/Users/ana/Desktop", false},
		{"/Users/ana/Downloads", false},
		{"/Users/ana/Pictures", false},
		{"/Users/ana/Movies", false},
		{"/Users/ana/Music", false},
		{"/Users/ana/.Trash", false},
		{"/Users/ana/.Trash/old.mov", false},
		{"/Users/ana/Library/Caches", false},
		{"/Users/ana/Library/Application Support", false},
		{"/Users/ana/../bob/file", false},
		{"relative/path", false},
		{"/System/Library/Kernels/kernel", false},
		{"/Applications", false},
		{"/Applications/Utilities/Terminal.app/Contents", false},
		{"/Users/bob/secret", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := cleanup.IsSafeToTrash(home, tc.path); got != tc.want {
			t.Errorf("IsSafeToTrash(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

// APFS volumes are case-insensitive and normalization-insensitive by default,
// so protected folders must be recognized whatever their case or Unicode form.
func TestIsSafeToTrashIgnoresCaseAndUnicodeForm(t *testing.T) {
	home := "/Users/ana"
	folders := []string{
		"Library", "Documents", "Desktop", "Downloads", "Pictures", "Movies", "Music",
		"Applications", "Public", ".Trash",
		"Library/Caches", "Library/Logs", "Library/Application Support", "Library/Containers",
		"Library/Group Containers", "Library/Developer", "Library/Preferences", "Library/Mobile Documents",
		"Library/CloudStorage",
	}
	variants := func(s string) []string {
		mixed := []rune(s)
		for i := range mixed {
			if i%2 == 0 {
				mixed[i] = []rune(strings.ToUpper(string(mixed[i])))[0]
			} else {
				mixed[i] = []rune(strings.ToLower(string(mixed[i])))[0]
			}
		}
		return []string{strings.ToLower(s), strings.ToUpper(s), string(mixed)}
	}
	for _, f := range folders {
		for _, v := range variants(f) {
			p := home + "/" + v
			if cleanup.IsSafeToTrash(home, p) {
				t.Errorf("IsSafeToTrash(%q) = true, want false", p)
			}
		}
	}
	for _, tree := range []string{".Trash", "Library/Keychains"} {
		for _, v := range variants(tree) {
			for _, p := range []string{home + "/" + v, home + "/" + v + "/login.keychain-db"} {
				if cleanup.IsSafeToTrash(home, p) {
					t.Errorf("IsSafeToTrash(%q) = true, want false", p)
				}
			}
		}
	}
	blocked := []string{
		"/USERS/ANA/Library",
		"/users/ana/documents",
		"/Users/ANA/library/keychains/login.keychain-db",
		"/APPLICATIONS",
		"/applications/Utilities/Terminal.app/Contents",
		"/Users/ana/Library/../library",
		"/Users/bob/secret",
	}
	for _, p := range blocked {
		if cleanup.IsSafeToTrash(home, p) {
			t.Errorf("IsSafeToTrash(%q) = true, want false", p)
		}
	}
	// A home folder spelled in decomposed (NFD) form must match its composed (NFC) twin.
	nfdHome := "/Users/jose\u0301"
	nfcHome := "/Users/jos\u00e9"
	if cleanup.IsSafeToTrash(nfcHome, nfdHome+"/Library") {
		t.Errorf("NFD spelling of the home Library was allowed")
	}
	if !cleanup.IsSafeToTrash(nfcHome, nfcHome+"/Do\u0301cuments") {
		t.Errorf("an accented look-alike of Documents is an ordinary folder and must stay allowed")
	}
	allowed := []string{
		"/applications/Slack.app",
		"/Applications/Slack.APP",
		"/APPLICATIONS/Foo.App",
		"/users/ana/Downloads/big.dmg",
		"/Users/ana/library/caches/com.app",
		"/Users/ana/LIBRARY/Keychains-notes.txt",
		"/Users/ana/Documents/report.pdf",
		nfdHome + "/Downloads/a.dmg",
	}
	allowedHome := map[string]string{nfdHome + "/Downloads/a.dmg": nfcHome}
	for _, p := range allowed {
		h := home
		if v, ok := allowedHome[p]; ok {
			h = v
		}
		if !cleanup.IsSafeToTrash(h, p) {
			t.Errorf("IsSafeToTrash(%q, %q) = false, want true", h, p)
		}
	}
}
