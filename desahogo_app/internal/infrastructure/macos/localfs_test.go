//go:build darwin

package macos

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLocalFSStatReportsLogicalLength(t *testing.T) {
	p := filepath.Join(t.TempDir(), "f.bin")
	if err := os.WriteFile(p, make([]byte, 1234), 0o644); err != nil {
		t.Fatal(err)
	}
	meta, err := LocalFS{}.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if meta.Length != 1234 {
		t.Fatalf("Length = %d, want 1234", meta.Length)
	}
	if meta.IsDir || meta.Size <= 0 {
		t.Fatalf("unexpected meta %+v", meta)
	}
	dir, err := LocalFS{}.Stat(filepath.Dir(p))
	if err != nil || !dir.IsDir || dir.Length != 0 {
		t.Fatalf("folder meta = %+v, %v", dir, err)
	}
}
