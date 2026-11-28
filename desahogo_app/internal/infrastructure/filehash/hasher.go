// Package filehash reads file contents to tell whether files are identical.
// It only reads: files are opened read-only, without following symlinks.
package filehash

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"sync"
	"syscall"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
)

// ErrNotRegular is returned for anything that is not a regular file.
var ErrNotRegular = errors.New("not a regular file")

const bufferSize = 1 << 20

var buffers = sync.Pool{New: func() any { b := make([]byte, bufferSize); return &b }}

// Hasher implements application.ContentHasher. It is safe for concurrent use.
type Hasher struct{}

// open opens a regular file read-only, refusing symlinks and special files,
// and asks macOS not to keep its pages in the cache (we read each file once).
func open(path string) (*os.File, error) {
	fd, err := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	f := os.NewFile(uintptr(fd), path)
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		_ = f.Close()
		return nil, &os.PathError{Op: "open", Path: path, Err: ErrNotRegular}
	}
	noCache(fd)
	return f, nil
}

// Sample hashes the size and the first and last n bytes of the file.
func (Hasher) Sample(path string, size, n int64) (application.Digest, error) {
	f, err := open(path)
	if err != nil {
		return application.Digest{}, err
	}
	defer f.Close()
	h := sha256.New()
	var sz [8]byte
	binary.LittleEndian.PutUint64(sz[:], uint64(size))
	h.Write(sz[:])
	if _, err := io.Copy(h, io.NewSectionReader(f, 0, min(n, size))); err != nil {
		return application.Digest{}, err
	}
	if tail := size - n; tail > n {
		if _, err := io.Copy(h, io.NewSectionReader(f, tail, n)); err != nil {
			return application.Digest{}, err
		}
	}
	var d application.Digest
	h.Sum(d[:0])
	return d, nil
}

// Full hashes the whole content, checking ctx between reads.
func (Hasher) Full(ctx context.Context, path string, progress func(int64)) (application.Digest, error) {
	f, err := open(path)
	if err != nil {
		return application.Digest{}, err
	}
	defer f.Close()
	bp := buffers.Get().(*[]byte)
	defer buffers.Put(bp)
	buf := *bp
	h := sha256.New()
	for {
		if err := ctx.Err(); err != nil {
			return application.Digest{}, err
		}
		n, err := f.Read(buf)
		if n > 0 {
			h.Write(buf[:n])
			if progress != nil {
				progress(int64(n))
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return application.Digest{}, err
		}
	}
	var d application.Digest
	h.Sum(d[:0])
	return d, nil
}
