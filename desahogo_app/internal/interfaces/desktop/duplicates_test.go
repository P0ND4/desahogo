package desktop

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/duplicates"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
)

func TestDuplicateBindingsWithoutServiceFailSafely(t *testing.T) {
	a := New(Deps{})
	if err := a.StartDuplicateScan(); !errors.Is(err, ErrDuplicatesDisabled) {
		t.Fatalf("err = %v", err)
	}
	if _, err := a.TrashDuplicates([]string{"/x"}); !errors.Is(err, ErrDuplicatesDisabled) {
		t.Fatalf("err = %v", err)
	}
	a.CancelDuplicateScan() // no scan: nothing happens
}

// blockingLister lists nothing until its context ends.
type blockingLister struct{}

func (blockingLister) List(ctx context.Context, _ []string, _ int64, _ func(string) bool,
	_ func(ports.FileEntry), _ func(string, error)) error {
	<-ctx.Done()
	return ctx.Err()
}

type recorder struct {
	mu     sync.Mutex
	events []string
	done   chan struct{}
}

func (r *recorder) emit(name string, _ ...interface{}) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, name)
	if name == EventDuplicatesCancelled || name == EventDuplicatesDone || name == EventDuplicatesError {
		close(r.done)
	}
}

func TestDuplicateScanRejectsASecondScanAndCanBeCancelled(t *testing.T) {
	rec := &recorder{done: make(chan struct{})}
	a := New(Deps{
		Duplicates: duplicates.NewDuplicatesService(duplicates.DuplicatesDeps{Home: "/nonexistent", Lister: blockingLister{}}),
		Emit:       rec.emit,
	})
	if err := a.StartDuplicateScan(); err != nil {
		t.Fatal(err)
	}
	if err := a.StartDuplicateScan(); !errors.Is(err, ErrDuplicateScanRunning) {
		t.Fatalf("second scan: %v", err)
	}
	a.CancelDuplicateScan()
	select {
	case <-rec.done:
	case <-time.After(5 * time.Second):
		t.Fatal("scan did not stop")
	}
	rec.mu.Lock()
	last := rec.events[len(rec.events)-1]
	rec.mu.Unlock()
	if last != EventDuplicatesCancelled {
		t.Fatalf("last event = %s, want %s", last, EventDuplicatesCancelled)
	}
}
