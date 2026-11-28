//go:build darwin

package macos

import (
	"os"
	"syscall"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
)

// LocalFS implements application.FileSystem on the local disk. It never follows symlinks.
type LocalFS struct{}

// ReadDir lists the children of a folder.
func (LocalFS) ReadDir(path string) ([]application.DirEntry, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	out := make([]application.DirEntry, 0, len(entries))
	for _, e := range entries {
		t := e.Type()
		out = append(out, application.DirEntry{Name: e.Name(), IsDir: t.IsDir(), IsSymlink: t&os.ModeSymlink != 0})
	}
	return out, nil
}

// Stat returns allocated size, logical length, modification and access times.
func (LocalFS) Stat(path string) (application.FileMeta, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return application.FileMeta{}, err
	}
	meta := application.FileMeta{IsDir: info.IsDir(), Modified: info.ModTime(), Accessed: info.ModTime()}
	if !meta.IsDir {
		meta.Size = info.Size()
		meta.Length = info.Size()
	}
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		meta.Accessed = time.Unix(st.Atimespec.Sec, st.Atimespec.Nsec)
		if !meta.IsDir {
			meta.Size = st.Blocks * 512
		}
	}
	return meta, nil
}
