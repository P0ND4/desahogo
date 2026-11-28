package filehash_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/filehash"
)

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSampleIgnoresTheMiddleButFullDoesNot(t *testing.T) {
	dir := t.TempDir()
	a := make([]byte, 1<<20)
	b := make([]byte, 1<<20)
	b[len(b)/2] = 1
	write(t, filepath.Join(dir, "a"), a)
	write(t, filepath.Join(dir, "b"), b)
	h := filehash.Hasher{}
	sa, err1 := h.Sample(filepath.Join(dir, "a"), int64(len(a)), 64<<10)
	sb, err2 := h.Sample(filepath.Join(dir, "b"), int64(len(b)), 64<<10)
	if err1 != nil || err2 != nil || sa != sb {
		t.Fatalf("samples differ: %v %v", err1, err2)
	}
	var read int64
	fa, _ := h.Full(context.Background(), filepath.Join(dir, "a"), func(n int64) { read += n })
	fb, _ := h.Full(context.Background(), filepath.Join(dir, "b"), nil)
	if fa == fb {
		t.Fatal("full hashes of different content are equal")
	}
	if read != int64(len(a)) {
		t.Fatalf("progress reported %d bytes, want %d", read, len(a))
	}
}

func TestSampleDiffersWhenTheEndDiffers(t *testing.T) {
	dir := t.TempDir()
	a := make([]byte, 1<<20)
	b := make([]byte, 1<<20)
	b[len(b)-1] = 1
	write(t, filepath.Join(dir, "a"), a)
	write(t, filepath.Join(dir, "b"), b)
	h := filehash.Hasher{}
	sa, _ := h.Sample(filepath.Join(dir, "a"), int64(len(a)), 64<<10)
	sb, _ := h.Sample(filepath.Join(dir, "b"), int64(len(b)), 64<<10)
	if sa == sb {
		t.Fatal("samples with different endings are equal")
	}
}

func TestHasherRefusesSymlinksAndFolders(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a"), []byte("x"))
	if err := os.Symlink(filepath.Join(dir, "a"), filepath.Join(dir, "link")); err != nil {
		t.Fatal(err)
	}
	h := filehash.Hasher{}
	if _, err := h.Full(context.Background(), filepath.Join(dir, "link"), nil); err == nil {
		t.Fatal("followed a symlink")
	}
	if _, err := h.Sample(dir, 1, 1); !errors.Is(err, filehash.ErrNotRegular) {
		t.Fatalf("folder: %v", err)
	}
}

func TestFullStopsWhenCancelled(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a"), make([]byte, 4<<20))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (filehash.Hasher{}).Full(ctx, filepath.Join(dir, "a"), nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
}
