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

// sfDataless is SF_DATALESS from <sys/stat.h>: an evicted iCloud or File
// Provider file whose content is not on disk. Reading it would download it.
const sfDataless = 0x40000000

// Lister implements application.FileLister with a bounded pool of goroutines.
// It never follows symlinks, never leaves the volume of each root, skips files
// whose content lives in the cloud and emits each hardlinked inode once.
type Lister struct {
	workers int
}

// NewLister creates a Lister with the given number of workers.
func NewLister(workers int) *Lister {
	if workers < 1 {
		workers = 1
	}
	return &Lister{workers: workers}
}

type entryBatch struct {
	files []application.FileEntry
	errs  []walkErr
}

// List implements application.FileLister. emit and onError run on the caller's goroutine.
func (l *Lister) List(ctx context.Context, roots []string, minSize int64, skipDir func(string) bool,
	emit func(application.FileEntry), onError func(string, error)) error {
	if skipDir == nil {
		skipDir = func(string) bool { return false }
	}
	var seen sync.Map // hardlinked inodes already emitted
	var devs sync.Map // queued dir -> device of its root, to stay on one volume
	q := newQueue()
	out := make(chan entryBatch, 256)

	for _, r := range roots {
		r = filepath.Clean(r)
		info, err := os.Lstat(r)
		if err != nil {
			onError(r, err)
			continue
		}
		if !info.IsDir() {
			continue
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			continue
		}
		devs.Store(r, st.Dev)
		q.push(r)
	}

	var wg sync.WaitGroup
	for i := 0; i < l.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				dir, ok := q.pop(ctx)
				if !ok {
					return
				}
				dv, _ := devs.LoadAndDelete(dir)
				dev, _ := dv.(int32)
				b, subdirs := l.readDir(dir, dev, minSize, skipDir, &seen)
				for _, s := range subdirs {
					devs.Store(s, dev)
				}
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

func (l *Lister) readDir(dir string, dev int32, minSize int64, skipDir func(string) bool, seen *sync.Map) (entryBatch, []string) {
	var b entryBatch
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
		t := e.Type()
		switch {
		case t&fs.ModeSymlink != 0:
			continue
		case t.IsDir():
			if skipDir(p) {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			if st, ok := info.Sys().(*syscall.Stat_t); ok && st.Dev != dev {
				continue // another volume mounted inside the tree
			}
			subdirs = append(subdirs, p)
		case t.IsRegular():
			info, err := e.Info()
			if err != nil || info.Size() < minSize {
				continue
			}
			entry := application.FileEntry{Path: p, Size: info.Size(), Allocated: info.Size(), Modified: info.ModTime()}
			if st, ok := info.Sys().(*syscall.Stat_t); ok {
				if st.Flags&sfDataless != 0 {
					continue
				}
				entry.Allocated = st.Blocks * 512
				if st.Nlink > 1 {
					if _, dup := seen.LoadOrStore(inodeKey{st.Dev, st.Ino}, struct{}{}); dup {
						continue
					}
				}
			}
			b.files = append(b.files, entry)
		}
	}
	return b, subdirs
}
