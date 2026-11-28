// Package oplock is the advisory lock that keeps the Desahogo app and the
// command line from cleaning at the same time.
package oplock

import (
	"errors"
	"os"
	"path/filepath"
	"sync"
	"syscall"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/autoclean"
)

// DefaultPath is the lock file shared by every Desahogo process of a user.
func DefaultPath(home string) string {
	return filepath.Join(home, "Library", "Application Support", "Desahogo", "operation.lock")
}

// Lock implements application.ProcessLock with flock(2) on a file. The lock
// is released when the holder releases it or its process ends.
type Lock struct {
	Path string
}

var _ autoclean.ProcessLock = Lock{}

// TryLock takes the lock without waiting. It never follows a symlink.
func (l Lock) TryLock() (func(), error) {
	if err := os.MkdirAll(filepath.Dir(l.Path), 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(l.Path, os.O_RDWR|os.O_CREATE|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, autoclean.ErrOperationBusy
		}
		return nil, err
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
			_ = f.Close()
		})
	}, nil
}
