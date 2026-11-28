package scan

import (
	"sync"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/settings"
)

// Copies of the monitor test fakes the history tests also use.

const gB = settings.BytesPerGB

type fakeDisk struct {
	mu          sync.Mutex
	total, free int64
	err         error
}

func (d *fakeDisk) Usage(string) (int64, int64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.total, d.free, d.err
}

func (d *fakeDisk) set(free int64) {
	d.mu.Lock()
	d.free = free
	d.mu.Unlock()
}
