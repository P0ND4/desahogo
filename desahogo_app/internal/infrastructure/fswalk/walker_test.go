package fswalk_test

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/fswalk"
)

func write(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}

func collect(t *testing.T, w *fswalk.Walker, roots ...string) (map[string]int64, []string) {
	t.Helper()
	files := map[string]int64{}
	var errs []string
	err := w.Walk(context.Background(), roots,
		func(r application.FileRecord) { files[r.Path] = r.Size },
		func(p string, _ error) { errs = append(errs, p) })
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	return files, errs
}

func TestWalkEmitsEveryRegularFileOnceWithAllocatedSize(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	write(t, filepath.Join(root, "a.bin"), 10_000)
	for i := 0; i < 50; i++ {
		write(t, filepath.Join(root, "deep", "x", string(rune('a'+i%26)), "f"+string(rune('a'+i))), 100)
	}
	// hardlink: must be counted once
	if err := os.Link(filepath.Join(root, "a.bin"), filepath.Join(root, "a-link.bin")); err != nil {
		t.Fatal(err)
	}
	// symlink: must not be followed nor counted
	if err := os.Symlink("/usr", filepath.Join(root, "usr-link")); err != nil {
		t.Fatal(err)
	}

	files, errs := collect(t, fswalk.New(8, nil), root)
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(files) != 51 {
		t.Fatalf("got %d files, want 51 (50 + one of the hardlinked pair)", len(files))
	}
	var bin int64
	for p, s := range files {
		if filepath.Base(p) == "a.bin" || filepath.Base(p) == "a-link.bin" {
			bin = s
		}
	}
	if bin < 10_000 {
		t.Fatalf("allocated size %d must be >= logical size 10000", bin)
	}
}

func TestWalkSkipsConfiguredPaths(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	write(t, filepath.Join(root, "keep", "f"), 1)
	write(t, filepath.Join(root, "Volumes", "ext", "f"), 1)

	files, _ := collect(t, fswalk.New(4, []string{filepath.Join(root, "Volumes")}), root)
	keys := make([]string, 0, len(files))
	for k := range files {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	if len(keys) != 1 || keys[0] != filepath.Join(root, "keep", "f") {
		t.Fatalf("files = %v", keys)
	}
}

func TestWalkReportsUnreadableFoldersAndContinues(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read everything")
	}
	root, _ := filepath.EvalSymlinks(t.TempDir())
	write(t, filepath.Join(root, "ok", "f"), 1)
	locked := filepath.Join(root, "locked")
	write(t, filepath.Join(locked, "f"), 1)
	if err := os.Chmod(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o755) })

	files, errs := collect(t, fswalk.New(4, nil), root)
	if len(files) != 1 || len(errs) != 1 || errs[0] != locked {
		t.Fatalf("files = %v, errs = %v", files, errs)
	}
}

func TestWalkAcceptsAFileAsRoot(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	f := filepath.Join(root, "single")
	write(t, f, 5000)
	files, _ := collect(t, fswalk.New(2, nil), f)
	if files[f] < 5000 || len(files) != 1 {
		t.Fatalf("files = %v", files)
	}
}

func TestWalkStopsWhenCancelled(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	for i := 0; i < 200; i++ {
		write(t, filepath.Join(root, string(rune('a'+i%26)), "f"+string(rune('A'+i%26))+string(rune('0'+i%10))), 1)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := fswalk.New(4, nil).Walk(ctx, []string{root}, func(application.FileRecord) {}, func(string, error) {})
	if err != context.Canceled {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestMeterSumsATree(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	write(t, filepath.Join(root, "a"), 4096)
	write(t, filepath.Join(root, "b", "c"), 4096)
	size, err := fswalk.Meter{Walker: fswalk.New(2, nil)}.Size(context.Background(), root)
	if err != nil || size < 8192 {
		t.Fatalf("size = %d, err = %v", size, err)
	}
}
