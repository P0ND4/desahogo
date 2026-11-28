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

func TestListerEmitsLargeFilesOnceSkippingDirsAndSymlinks(t *testing.T) {
	root, _ := filepath.EvalSymlinks(t.TempDir())
	write(t, filepath.Join(root, "big.bin"), 5000)
	write(t, filepath.Join(root, "small.bin"), 10)
	write(t, filepath.Join(root, "sub/deep/big2.bin"), 6000)
	write(t, filepath.Join(root, "skipped/big3.bin"), 7000)
	if err := os.Link(filepath.Join(root, "big.bin"), filepath.Join(root, "sub/hard.bin")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "big.bin"), filepath.Join(root, "link.bin")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "sub"), filepath.Join(root, "linkdir")); err != nil {
		t.Fatal(err)
	}

	var got []string
	sizes := map[string]int64{}
	err := fswalk.NewLister(3).List(context.Background(), []string{root}, 1000,
		func(p string) bool { return filepath.Base(p) == "skipped" },
		func(f application.FileEntry) {
			rel, _ := filepath.Rel(root, f.Path)
			got = append(got, rel)
			sizes[rel] = f.Size
			if f.Modified.IsZero() || f.Allocated <= 0 {
				t.Errorf("%s lacks date or allocated size", rel)
			}
		}, func(string, error) {})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(got)
	// big.bin and sub/hard.bin are the same inode: only one of them is listed.
	if len(got) != 2 || got[1] != "sub/deep/big2.bin" || (got[0] != "big.bin" && got[0] != "sub/hard.bin") {
		t.Fatalf("listed %v", got)
	}
	if sizes["sub/deep/big2.bin"] != 6000 {
		t.Fatalf("size = %d, want the logical size", sizes["sub/deep/big2.bin"])
	}
}

func TestListerStopsWhenCancelled(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "a/b.bin"), 10)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := fswalk.NewLister(2).List(ctx, []string{root}, 0, nil, func(application.FileEntry) {}, func(string, error) {})
	if err == nil {
		t.Fatal("cancelled list returned no error")
	}
}
