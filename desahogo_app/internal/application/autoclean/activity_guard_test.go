package autoclean

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/clean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/autoclean"
)

// fakeProcessLock stands for the lock shared with other Desahogo processes.
type fakeProcessLock struct {
	mu       sync.Mutex
	held     bool
	other    bool // another process holds it
	acquired int
}

func (l *fakeProcessLock) TryLock() (func(), error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.other || l.held {
		return nil, ErrOperationBusy
	}
	l.held = true
	l.acquired++
	return func() {
		l.mu.Lock()
		l.held = false
		l.mu.Unlock()
	}, nil
}

func (l *fakeProcessLock) isHeld() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.held
}

func TestDestructiveOperationsHoldTheProcessLock(t *testing.T) {
	lock := &fakeProcessLock{}
	g := &ActivityGuard{Process: lock}
	end1, err := g.BeginDestructive()
	if err != nil {
		t.Fatal(err)
	}
	// A second operation of the same app shares the lock it already holds.
	end2, err := g.BeginDestructive()
	if err != nil {
		t.Fatal(err)
	}
	if !lock.isHeld() || lock.acquired != 1 {
		t.Fatalf("held=%v acquired=%d", lock.isHeld(), lock.acquired)
	}
	end1()
	end1() // ending twice is harmless
	if !lock.isHeld() {
		t.Fatal("released while an operation still runs")
	}
	end2()
	if lock.isHeld() {
		t.Fatal("not released after the last operation")
	}
	// A scan is not destructive: it never takes the lock.
	endScan, err := g.BeginManual()
	if err != nil || lock.isHeld() {
		t.Fatalf("BeginManual = %v, held=%v", err, lock.isHeld())
	}
	endScan()
}

func TestDestructiveOperationsAreRefusedWhileAnotherProcessCleans(t *testing.T) {
	lock := &fakeProcessLock{other: true}
	g := &ActivityGuard{Process: lock}
	if _, err := g.BeginDestructive(); !errors.Is(err, ErrOperationBusy) {
		t.Fatalf("BeginDestructive = %v, want ErrOperationBusy", err)
	}
	if ErrOperationBusy.Error() != "Desahogo is busy with another cleanup" {
		t.Fatalf("message = %q", ErrOperationBusy.Error())
	}
	// The refused operation does not count as running: the automatic cleanup
	// runs once the other process is done, holding the lock while it cleans.
	lock.mu.Lock()
	lock.other = false
	lock.mu.Unlock()
	q := &lockCheckingQuick{lock: lock}
	svc := NewAutoCleanService(AutoCleanDeps{Settings: autoclean.DefaultAutoCleanSettings, Store: &memAutoCleanStore{},
		Quick: q, Recs: &fakeRecs{}, Guard: g})
	if _, err := svc.RunNow(context.Background()); err != nil {
		t.Fatalf("RunNow after a refused operation = %v", err)
	}
	if q.calls == 0 || !q.alwaysHeld {
		t.Fatalf("calls=%d, lock held while cleaning=%v", q.calls, q.alwaysHeld)
	}
	if lock.isHeld() {
		t.Fatal("the automatic cleanup kept the lock")
	}
}

func TestAutomaticCleanupWaitsForAnotherProcess(t *testing.T) {
	lock := &fakeProcessLock{other: true}
	q := &lockCheckingQuick{lock: lock}
	svc := NewAutoCleanService(AutoCleanDeps{Settings: autoclean.DefaultAutoCleanSettings, Store: &memAutoCleanStore{},
		Quick: q, Recs: &fakeRecs{}, Guard: &ActivityGuard{Process: lock}})
	if _, err := svc.RunNow(context.Background()); !errors.Is(err, ErrAutoCleanBusy) {
		t.Fatalf("RunNow = %v, want ErrAutoCleanBusy", err)
	}
	if q.calls != 0 {
		t.Fatal("cleaned while another process holds the lock")
	}
}

// lockCheckingQuick records whether the process lock was held while it ran.
type lockCheckingQuick struct {
	lock       *fakeProcessLock
	calls      int
	alwaysHeld bool
}

func (q *lockCheckingQuick) Run(context.Context, []string) (clean.CleanResult, error) {
	if q.calls == 0 {
		q.alwaysHeld = true
	}
	q.calls++
	q.alwaysHeld = q.alwaysHeld && q.lock.isHeld()
	return clean.CleanResult{}, nil
}
