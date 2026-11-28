package clean_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/clean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
)

type fakeBin struct {
	trashed []string
	fail    map[string]bool
	emptied bool
}

func (b *fakeBin) Trash(path string) error {
	if b.fail[path] {
		return errors.New("operation not permitted")
	}
	b.trashed = append(b.trashed, path)
	return os.RemoveAll(path) // simulate the move out of the folder
}

func (b *fakeBin) Empty() error { b.emptied = true; return nil }

type sizeByWalk struct{}

func (sizeByWalk) Size(_ context.Context, path string) (int64, error) {
	var total int64
	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			total += info.Size()
		}
		return nil
	})
	return total, err
}

func writeFile(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}

func setupHome(t *testing.T) string {
	home := t.TempDir()
	writeFile(t, filepath.Join(home, "Library/Caches/com.a/blob"), 400)
	writeFile(t, filepath.Join(home, "Library/Caches/com.b/blob"), 100)
	writeFile(t, filepath.Join(home, "Library/Logs/app.log"), 50)
	writeFile(t, filepath.Join(home, "Documents/keep.pdf"), 999)
	return home
}

func TestQuickCleanPreviewMeasuresEachTarget(t *testing.T) {
	home := setupHome(t)
	svc := clean.NewQuickCleanService(home, &fakeBin{}, sizeByWalk{})

	p, err := svc.Preview(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if p.TotalBytes != 550 {
		t.Fatalf("total = %d, want 550", p.TotalBytes)
	}
	got := map[string]clean.TargetPreview{}
	for _, tp := range p.Targets {
		got[tp.ID] = tp
	}
	if got["user_caches"].Bytes != 500 || got["user_caches"].Items != 2 {
		t.Fatalf("caches preview = %+v", got["user_caches"])
	}
	if got["xcode_derived"].Bytes != 0 || got["xcode_derived"].Items != 0 {
		t.Fatalf("missing folder must be reported empty: %+v", got["xcode_derived"])
	}
}

func TestQuickCleanMovesChildrenToTrashAndKeepsTheFolders(t *testing.T) {
	home := setupHome(t)
	bin := &fakeBin{fail: map[string]bool{filepath.Join(home, "Library/Caches/com.b"): true}}
	svc := clean.NewQuickCleanService(home, bin, sizeByWalk{})

	res, err := svc.Run(context.Background(), []string{"user_caches", "user_logs"})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(bin.trashed)
	want := []string{filepath.Join(home, "Library/Caches/com.a"), filepath.Join(home, "Library/Logs/app.log")}
	if len(bin.trashed) != 2 || bin.trashed[0] != want[0] || bin.trashed[1] != want[1] {
		t.Fatalf("trashed = %v, want %v", bin.trashed, want)
	}
	if res.MovedBytes != 450 || res.MovedItems != 2 {
		t.Fatalf("result = %+v", res)
	}
	if len(res.Failures) != 1 || res.Failures[0].Path != filepath.Join(home, "Library/Caches/com.b") || res.Failures[0].Reason == "" {
		t.Fatalf("failures = %+v", res.Failures)
	}
	if _, err := os.Stat(filepath.Join(home, "Library/Caches")); err != nil {
		t.Fatalf("the Caches folder itself must remain: %v", err)
	}
	if _, err := os.Stat(filepath.Join(home, "Documents/keep.pdf")); err != nil {
		t.Fatalf("documents must never be touched: %v", err)
	}
}

func TestQuickCleanRejectsUnknownTargets(t *testing.T) {
	svc := clean.NewQuickCleanService(setupHome(t), &fakeBin{}, sizeByWalk{})
	if _, err := svc.Run(context.Background(), []string{"documents"}); !errors.Is(err, clean.ErrUnknownTarget) {
		t.Fatalf("err = %v, want ErrUnknownTarget", err)
	}
}

func TestMoveToTrashEnforcesTheSafetyGuard(t *testing.T) {
	home := setupHome(t)
	bin := &fakeBin{}
	svc := clean.NewQuickCleanService(home, bin, sizeByWalk{})

	if err := svc.MoveToTrash(filepath.Join(home, "Documents")); !errors.Is(err, ports.ErrUnsafePath) {
		t.Fatalf("err = %v, want ErrUnsafePath", err)
	}
	target := filepath.Join(home, "Documents/keep.pdf")
	if err := svc.MoveToTrash(target); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(bin.trashed) != 1 || bin.trashed[0] != target {
		t.Fatalf("trashed = %v", bin.trashed)
	}
}

func TestEmptyTrashDelegatesToTheBin(t *testing.T) {
	bin := &fakeBin{}
	if err := clean.NewQuickCleanService(t.TempDir(), bin, sizeByWalk{}).EmptyTrash(); err != nil || !bin.emptied {
		t.Fatalf("emptied = %v, err = %v", bin.emptied, err)
	}
}
