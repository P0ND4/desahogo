//go:build darwin

package system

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

func TestLocalFSReadFileReadsOnlySmallRegularFiles(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "package.json")
	if err := os.WriteFile(p, []byte(`{"dependencies":{"next":"14"}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := LocalFS{}.ReadFile(p, 1024)
	if err != nil || string(b) != `{"dependencies":{"next":"14"}}` {
		t.Fatalf("ReadFile = %q, %v", b, err)
	}
	if _, err := (LocalFS{}).ReadFile(p, 10); err == nil {
		t.Fatal("read a file over the limit")
	}
	link := filepath.Join(dir, "link.json")
	if err := os.Symlink(p, link); err != nil {
		t.Fatal(err)
	}
	if _, err := (LocalFS{}).ReadFile(link, 1024); err == nil {
		t.Fatal("followed a symlink")
	}
	if _, err := (LocalFS{}).ReadFile(dir, 1024); err == nil {
		t.Fatal("read a folder")
	}
}
