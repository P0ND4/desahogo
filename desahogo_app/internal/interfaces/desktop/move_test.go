package desktop

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/move"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/volume"
)

func TestMoveBindingsWithoutServiceFailSafely(t *testing.T) {
	a := New(Deps{})
	if _, err := a.ListExternalVolumes(); !errors.Is(err, ErrMoveDisabled) {
		t.Fatalf("err = %v", err)
	}
	if err := a.StartMoveToVolume([]string{"/x"}, "/Volumes/X"); !errors.Is(err, ErrMoveDisabled) {
		t.Fatalf("err = %v", err)
	}
	a.CancelMove() // nothing running
}

type dirFS struct{}

func (dirFS) ReadDir(path string) ([]ports.DirEntry, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	out := []ports.DirEntry{}
	for _, e := range entries {
		out = append(out, ports.DirEntry{Name: e.Name(), IsDir: e.IsDir()})
	}
	return out, nil
}

func (dirFS) Stat(path string) (ports.FileMeta, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return ports.FileMeta{}, err
	}
	return ports.FileMeta{IsDir: info.IsDir()}, nil
}

type oneVolume struct{ mount string }

func (o oneVolume) Inspect(_ context.Context, mount string) (volume.VolumeInfo, error) {
	return volume.VolumeInfo{Name: "T7", Mount: mount, FSType: "apfs", Writable: true, Removable: true, Free: 1 << 40}, nil
}

// blockingCopier copies nothing until its context ends.
type blockingCopier struct{}

func (blockingCopier) Plan(context.Context, string) (ports.CopyPlan, error) {
	return ports.CopyPlan{Bytes: 10, Files: 1}, nil
}
func (blockingCopier) Copy(ctx context.Context, _, _ string, _ func(ports.CopyProgress)) (ports.CopyReport, error) {
	<-ctx.Done()
	return ports.CopyReport{}, ctx.Err()
}

type neverTrash struct{ calls int }

func (b *neverTrash) Trash(string) error { b.calls++; return nil }
func (*neverTrash) Empty() error         { return nil }

type moveRecorder struct {
	mu     sync.Mutex
	events []string
	done   chan struct{}
}

func (r *moveRecorder) emit(name string, _ ...interface{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, name)
	if name == EventMoveCancelled || name == EventMoveDone || name == EventMoveError {
		close(r.done)
	}
}

func TestMoveListsVolumesRejectsASecondMoveAndCanBeCancelled(t *testing.T) {
	home, vols := t.TempDir(), t.TempDir()
	t7 := filepath.Join(vols, "T7")
	if err := os.Mkdir(t7, 0o755); err != nil {
		t.Fatal(err)
	}
	bin := &neverTrash{}
	rec := &moveRecorder{done: make(chan struct{})}
	a := New(Deps{
		Move: move.NewMoveService(move.MoveDeps{
			Home: home, VolumesRoot: vols, FS: dirFS{}, Inspector: oneVolume{}, Copier: blockingCopier{}, Bin: bin,
		}),
		Emit: rec.emit,
	})
	list, err := a.ListExternalVolumes()
	if err != nil || len(list) != 1 || list[0].Mount != t7 {
		t.Fatalf("volumes = %+v, %v", list, err)
	}
	src := filepath.Join(home, "film.mp4")
	if err := a.StartMoveToVolume([]string{src}, t7); err != nil {
		t.Fatal(err)
	}
	if err := a.StartMoveToVolume([]string{src}, t7); !errors.Is(err, ErrMoveRunning) {
		t.Fatalf("second move: %v", err)
	}
	a.CancelMove()
	select {
	case <-rec.done:
	case <-time.After(5 * time.Second):
		t.Fatal("move did not stop")
	}
	rec.mu.Lock()
	last := rec.events[len(rec.events)-1]
	rec.mu.Unlock()
	if last != EventMoveCancelled {
		t.Fatalf("last event = %s", last)
	}
	if bin.calls != 0 {
		t.Fatal("a cancelled move must not trash anything")
	}
}
