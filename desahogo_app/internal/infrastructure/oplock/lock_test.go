package oplock

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/autoclean"
)

var _ autoclean.ProcessLock = Lock{}

func TestOnlyOneLockerHoldsTheLock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Application Support", "Desahogo", "operation.lock")
	app, cli := Lock{Path: path}, Lock{Path: path}

	release, err := app.TryLock()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cli.TryLock(); !errors.Is(err, autoclean.ErrOperationBusy) {
		t.Fatalf("second TryLock = %v, want ErrOperationBusy", err)
	}
	release()
	release() // releasing twice is harmless
	again, err := cli.TryLock()
	if err != nil {
		t.Fatalf("TryLock after release = %v", err)
	}
	defer again()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("lock file mode = %v, want 0600", info.Mode().Perm())
	}
	dir, err := os.Stat(filepath.Dir(path))
	if err != nil || dir.Mode().Perm() != 0o700 {
		t.Fatalf("folder = %v, %v", dir.Mode(), err)
	}
}

func TestLockNeverFollowsASymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "elsewhere")
	if err := os.WriteFile(target, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "operation.lock")
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}
	if _, err := (Lock{Path: path}).TryLock(); err == nil {
		t.Fatal("locked through a symlink")
	}
	if b, _ := os.ReadFile(target); string(b) != "keep" {
		t.Fatalf("target changed: %q", b)
	}
}

func TestDefaultPath(t *testing.T) {
	if got := DefaultPath("/Users/me"); got != "/Users/me/Library/Application Support/Desahogo/operation.lock" {
		t.Fatalf("DefaultPath = %q", got)
	}
}
