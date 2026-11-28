// Package fswalk is a concurrent, symlink-safe file tree walker for macOS.
package fswalk

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"syscall"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
)

// DefaultSkips are paths that would double count data or leave the startup
// disk when scanning "/" on APFS: firmlinked data volume, other volumes and
// virtual file systems.
var DefaultSkips = []string{
	"/System/Volumes",
	"/Volumes",
	"/dev",
	"/net",
	"/home",
	"/private/var/vm/sleepimage",
}

// Walker walks directories with a bounded pool of goroutines.
type Walker struct {
	workers int
	skip    map[string]struct{}
}

// New creates a Walker with the given number of workers and skipped paths.
func New(workers int, skip []string) *Walker {
	if workers < 1 {
		workers = 1
	}
	s := make(map[string]struct{}, len(skip))
	for _, p := range skip {
		s[filepath.Clean(p)] = struct{}{}
	}
	return &Walker{workers: workers, skip: s}
}

type walkErr struct {
	path string
	err  error
}

type batch struct {
	files []application.FileRecord
	errs  []walkErr
}

type inodeKey struct {
	dev int32
	ino uint64
}

// Walk implements application.Walker. emit and onError run on the caller's goroutine.
func (w *Walker) Walk(ctx context.Context, roots []string, emit func(application.FileRecord), onError func(string, error)) error {
	q := newQueue()
	out := make(chan batch, 256)
	var seen sync.Map // hardlinked inodes already counted

	for _, r := range roots {
		r = filepath.Clean(r)
		if _, skipped := w.skip[r]; skipped {
			continue
		}
		info, err := os.Lstat(r)
		if err != nil {
			onError(r, err)
			continue
		}
		switch {
		case info.IsDir():
			q.push(r)
		case info.Mode().IsRegular():
			if rec, ok := record(r, info, &seen); ok {
				emit(rec)
			}
		}
	}

	var wg sync.WaitGroup
	for i := 0; i < w.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				dir, ok := q.pop(ctx)
				if !ok {
					return
				}
				b, subdirs := w.readDir(dir, &seen)
				q.push(subdirs...)
				q.done()
				if len(b.files) > 0 || len(b.errs) > 0 {
					select {
					case out <- b:
					case <-ctx.Done():
					}
				}
			}
		}()
	}
	go func() { wg.Wait(); close(out) }()

	for b := range out {
		for _, f := range b.files {
			emit(f)
		}
		for _, e := range b.errs {
			onError(e.path, e.err)
		}
	}
	return ctx.Err()
}

func (w *Walker) readDir(dir string, seen *sync.Map) (batch, []string) {
	var b batch
	f, err := os.Open(dir)
	if err != nil {
		b.errs = append(b.errs, walkErr{dir, err})
		return b, nil
	}
	entries, err := f.ReadDir(-1)
	_ = f.Close()
	if err != nil && len(entries) == 0 {
		b.errs = append(b.errs, walkErr{dir, err})
		return b, nil
	}

	var subdirs []string
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		if _, skipped := w.skip[p]; skipped {
			continue
		}
		t := e.Type()
		switch {
		case t&fs.ModeSymlink != 0:
			continue
		case t.IsDir():
			subdirs = append(subdirs, p)
		case t.IsRegular():
			info, err := e.Info()
			if err != nil {
				continue // vanished while scanning
			}
			if rec, ok := record(p, info, seen); ok {
				b.files = append(b.files, rec)
			}
		}
	}
	return b, subdirs
}

// record converts a file into a FileRecord using its allocated size, and
// returns false for an extra name of an already counted hardlinked inode.
func record(path string, info fs.FileInfo, seen *sync.Map) (application.FileRecord, bool) {
	size := info.Size()
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		size = st.Blocks * 512
		if st.Nlink > 1 {
			if _, dup := seen.LoadOrStore(inodeKey{st.Dev, st.Ino}, struct{}{}); dup {
				return application.FileRecord{}, false
			}
		}
	}
	return application.FileRecord{Path: path, Size: size}, true
}

// Meter implements application.SizeMeter on top of a Walker.
type Meter struct {
	Walker *Walker
}

// Size returns the allocated size of a file or folder tree.
func (m Meter) Size(ctx context.Context, path string) (int64, error) {
	var total int64
	err := m.Walker.Walk(ctx, []string{path}, func(r application.FileRecord) { total += r.Size }, func(string, error) {})
	return total, err
}

// queue is a LIFO work queue that knows when all work is finished.
type queue struct {
	mu      sync.Mutex
	cond    *sync.Cond
	items   []string
	pending int
}

func newQueue() *queue {
	q := &queue{}
	q.cond = sync.NewCond(&q.mu)
	return q
}

func (q *queue) push(dirs ...string) {
	if len(dirs) == 0 {
		return
	}
	q.mu.Lock()
	q.items = append(q.items, dirs...)
	q.pending += len(dirs)
	q.mu.Unlock()
	q.cond.Broadcast()
}

// pop blocks until a directory is available, all work is done, or ctx ends.
func (q *queue) pop(ctx context.Context) (string, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == 0 && q.pending > 0 && ctx.Err() == nil {
		q.cond.Wait()
	}
	if ctx.Err() != nil || len(q.items) == 0 {
		q.cond.Broadcast()
		return "", false
	}
	last := len(q.items) - 1
	d := q.items[last]
	q.items = q.items[:last]
	return d, true
}

func (q *queue) done() {
	q.mu.Lock()
	q.pending--
	finished := q.pending == 0
	q.mu.Unlock()
	if finished {
		q.cond.Broadcast()
	}
}
