package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/autoclean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/clean"
)

// recordingBin is a fake TrashBin: it records paths and never touches them.
// Paths whose base name is in fail are refused.
type recordingBin struct {
	trashed []string
	fail    map[string]bool
}

func (b *recordingBin) Trash(p string) error {
	if b.fail[filepath.Base(p)] {
		return errors.New("operation not permitted")
	}
	b.trashed = append(b.trashed, p)
	return nil
}
func (b *recordingBin) Empty() error { panic("the CLI must never empty the Trash") }

type fileSizeMeter struct{}

func (fileSizeMeter) Size(_ context.Context, p string) (int64, error) {
	var total int64
	err := filepath.Walk(p, func(_ string, fi os.FileInfo, err error) error {
		if err == nil && fi.Mode().IsRegular() {
			total += fi.Size()
		}
		return err
	})
	return total, err
}

// cleanHome builds a temporary home with quick clean content.
func cleanHome(t *testing.T) (string, *recordingBin, *clean.QuickCleanService) {
	t.Helper()
	home := t.TempDir()
	write := func(rel string, n int) {
		p := filepath.Join(home, rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, make([]byte, n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("Library/Caches/com.app/cache.db", 3000)
	write("Library/Caches/blob.bin", 2000)
	write("Library/Logs/app.log", 1000)
	write(".npm/_cacache/index", 500)
	bin := &recordingBin{}
	return home, bin, clean.NewQuickCleanService(home, bin, fileSizeMeter{})
}

func TestCleanDefaultsToDryRun(t *testing.T) {
	home, bin, svc := cleanHome(t)
	code, out, errOut := run(t, Deps{Home: home, Clean: svc}, "clean")
	if code != ExitOK {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	if len(bin.trashed) != 0 {
		t.Fatalf("dry run trashed %v", bin.trashed)
	}
	for _, want := range []string{"dry run", "App caches", "~/Library/Caches", "Logs", "npm cache", "6.5 KB", "--yes"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output misses %q:\n%s", want, out)
		}
	}
}

func TestCleanExplicitDryRunMovesNothing(t *testing.T) {
	home, bin, svc := cleanHome(t)
	code, _, _ := run(t, Deps{Home: home, Clean: svc}, "clean", "--dry-run", "--target", "user_caches")
	if code != ExitOK || len(bin.trashed) != 0 {
		t.Fatalf("code=%d trashed=%v", code, bin.trashed)
	}
}

func TestCleanYesMovesSelectedTargetsToTrash(t *testing.T) {
	home, bin, svc := cleanHome(t)
	code, out, errOut := run(t, Deps{Home: home, Clean: svc}, "clean", "--yes", "--target", "user_caches,user_logs")
	if code != ExitOK {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	if len(bin.trashed) != 3 {
		t.Fatalf("trashed %v, want the 3 cache and log items", bin.trashed)
	}
	for _, p := range bin.trashed {
		if strings.Contains(p, ".npm") {
			t.Fatalf("an unselected target was trashed: %s", p)
		}
	}
	if !strings.Contains(out, "Moved 3 items (6 KB) to the Trash") {
		t.Fatalf("out = %q", out)
	}
}

func TestCleanYesExits1WhenAnItemFails(t *testing.T) {
	for _, args := range [][]string{{"clean", "--yes", "--target", "user_caches"}, {"clean", "--yes", "--target", "user_caches", "--json"}} {
		home, bin, svc := cleanHome(t)
		bin.fail = map[string]bool{"blob.bin": true}
		code, out, errOut := run(t, Deps{Home: home, Clean: svc}, args...)
		if code != ExitError {
			t.Fatalf("%v: code = %d, want 1", args, code)
		}
		if len(bin.trashed) != 1 || !strings.HasSuffix(bin.trashed[0], "com.app") {
			t.Fatalf("%v: trashed %v", args, bin.trashed)
		}
		// What succeeded is still reported.
		if !strings.Contains(out, "Moved 1 item (3 KB) to the Trash") && !strings.Contains(out, `"movedItems": 1`) {
			t.Fatalf("%v: out = %q", args, out)
		}
		if len(args) == 4 && !strings.Contains(errOut, "blob.bin: operation not permitted") {
			t.Fatalf("%v: stderr = %q", args, errOut)
		}
	}
}

// busyLock is the lock held by the app while it cleans.
type busyLock struct{ tried int }

func (l *busyLock) TryLock() (func(), error) {
	l.tried++
	return nil, autoclean.ErrOperationBusy
}

// freeLock records whether the lock was held.
type freeLock struct{ held, released int }

func (l *freeLock) TryLock() (func(), error) {
	l.held++
	return func() { l.released++ }, nil
}

func TestCleanYesIsRefusedWhileTheAppCleans(t *testing.T) {
	home, bin, svc := cleanHome(t)
	lock := &busyLock{}
	code, _, errOut := run(t, Deps{Home: home, Clean: svc, Lock: lock}, "clean", "--yes")
	if code != ExitError || len(bin.trashed) != 0 || lock.tried != 1 {
		t.Fatalf("code=%d trashed=%v tried=%d", code, bin.trashed, lock.tried)
	}
	if !strings.Contains(errOut, "desahogo clean: Desahogo is busy with another cleanup") {
		t.Fatalf("stderr = %q", errOut)
	}
	// A dry run moves nothing, so it needs no lock.
	if code, _, _ := run(t, Deps{Home: home, Clean: svc, Lock: lock}, "clean"); code != ExitOK || lock.tried != 1 {
		t.Fatalf("dry run: code=%d tried=%d", code, lock.tried)
	}
}

func TestCleanYesHoldsTheLockWhileItMoves(t *testing.T) {
	home, bin, svc := cleanHome(t)
	lock := &freeLock{}
	code, _, _ := run(t, Deps{Home: home, Clean: svc, Lock: lock}, "clean", "--yes")
	if code != ExitOK || len(bin.trashed) == 0 || lock.held != 1 || lock.released != 1 {
		t.Fatalf("code=%d trashed=%v lock=%+v", code, bin.trashed, lock)
	}
}

func TestCleanDryRunAndYesTogetherIsUsageError(t *testing.T) {
	home, bin, svc := cleanHome(t)
	code, _, _ := run(t, Deps{Home: home, Clean: svc}, "clean", "--dry-run", "--yes")
	if code != ExitUsage || len(bin.trashed) != 0 {
		t.Fatalf("code=%d trashed=%v", code, bin.trashed)
	}
}

func TestCleanUnknownTargetIsUsageError(t *testing.T) {
	home, bin, svc := cleanHome(t)
	code, _, errOut := run(t, Deps{Home: home, Clean: svc}, "clean", "--yes", "--target", "user_caches,system")
	if code != ExitUsage || len(bin.trashed) != 0 || !strings.Contains(errOut, `unknown target "system"`) {
		t.Fatalf("code=%d trashed=%v stderr=%q", code, bin.trashed, errOut)
	}
}

func TestCleanJSON(t *testing.T) {
	home, bin, svc := cleanHome(t)
	code, out, _ := run(t, Deps{Home: home, Clean: svc}, "clean", "--json", "--target", "user_logs")
	if code != ExitOK || len(bin.trashed) != 0 {
		t.Fatalf("code=%d trashed=%v", code, bin.trashed)
	}
	var preview clean.CleanPreview
	if err := json.Unmarshal([]byte(out), &preview); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	if len(preview.Targets) != 1 || preview.Targets[0].ID != "user_logs" || preview.TotalBytes != 1000 {
		t.Fatalf("preview = %+v", preview)
	}

	code, out, _ = run(t, Deps{Home: home, Clean: svc}, "clean", "--json", "--yes", "--target", "user_logs")
	var res clean.CleanResult
	if err := json.Unmarshal([]byte(out), &res); err != nil || code != ExitOK {
		t.Fatalf("code=%d err=%v out=%s", code, err, out)
	}
	if res.MovedItems != 1 || res.MovedBytes != 1000 {
		t.Fatalf("result = %+v", res)
	}
}
