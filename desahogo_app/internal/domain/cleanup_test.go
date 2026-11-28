package domain_test

import (
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

func TestQuickCleanTargetsOnlyCoverRegenerableLocations(t *testing.T) {
	targets := domain.QuickCleanTargets("/Users/ana")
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
		if got := domain.IsSafeToTrash(home, tc.path); got != tc.want {
			t.Errorf("IsSafeToTrash(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}
