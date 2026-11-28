//go:build darwin

package macos

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAdminAppleScriptQuotesOnlySafeScripts(t *testing.T) {
	got, err := adminAppleScript("/usr/bin/tmutil deletelocalsnapshots 2026-11-20-101010")
	if err != nil {
		t.Fatal(err)
	}
	want := `do shell script "/usr/bin/tmutil deletelocalsnapshots 2026-11-20-101010" with administrator privileges`
	if got != want {
		t.Fatalf("got %q", got)
	}
	for _, bad := range []string{"", `a" & do shell script "rm`, `a\b`, "a\nb", "$(id)", "a`id`"} {
		if _, err := adminAppleScript(bad); err == nil {
			t.Errorf("%q must be rejected", bad)
		}
	}
}

func TestLocalFSReadsWithoutFollowingSymlinks(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "a.bin")
	if err := os.WriteFile(f, make([]byte, 10_000), 0o644); err != nil {
		t.Fatal(err)
	}
	old := time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := os.Chtimes(f, old.Add(time.Hour), old); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(f, filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}

	fs := LocalFS{}
	entries, err := fs.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]string{}
	for _, e := range entries {
		switch {
		case e.IsSymlink:
			kinds[e.Name] = "link"
		case e.IsDir:
			kinds[e.Name] = "dir"
		default:
			kinds[e.Name] = "file"
		}
	}
	if kinds["a.bin"] != "file" || kinds["sub"] != "dir" || kinds["link"] != "link" {
		t.Fatalf("kinds = %v", kinds)
	}

	meta, err := fs.Stat(f)
	if err != nil {
		t.Fatal(err)
	}
	if meta.IsDir || meta.Size < 10_000 || !meta.Modified.Equal(old) || !meta.Accessed.Equal(old.Add(time.Hour)) {
		t.Fatalf("meta = %+v", meta)
	}
	if _, err := fs.Stat(filepath.Join(dir, "missing")); err == nil {
		t.Fatal("missing files fail")
	}
}

func TestPurgeableIsNonNegative(t *testing.T) {
	n, err := Purgeable{}.Purgeable("/")
	if err != nil {
		t.Fatal(err)
	}
	if n < 0 {
		t.Fatalf("purgeable = %d", n)
	}
}
