//go:build darwin

package macos

import (
	"errors"
	"io"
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

// ReadFile returns the content of a regular file of at most max bytes. It
// never follows a symlink.
func (LocalFS) ReadFile(path string, max int64) ([]byte, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	if info.Size() > max {
		return nil, errors.New("file too large")
	}
	b, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, errors.New("file too large")
	}
	return b, nil
}
