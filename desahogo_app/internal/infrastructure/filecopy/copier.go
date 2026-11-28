// Package filecopy copies file and folder trees to another volume and proves
// every copied file matches its original, data and metadata (extended
// attributes, ACLs). It never modifies or removes the source, never follows
// symlinks and never overwrites anything.
package filecopy

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"sort"
	"syscall"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/filehash"
)

// ErrVerification is returned when a copied file does not match its original.
var ErrVerification = errors.New("the copy does not match the original")

// ErrSourceChanged is returned when a file changed while it was being copied.
var ErrSourceChanged = errors.New("the original changed while it was being copied")

const bufferSize = 1 << 20

// Copier implements application.TreeCopier.
type Copier struct {
	// Hasher re-reads copies to verify them. Defaults to filehash.Hasher.
	Hasher application.ContentHasher
	// wrap lets tests alter the stream written for a source file.
	wrap func(w io.Writer, srcPath string) io.Writer
	// afterMeta lets tests alter a copy's metadata before it is verified.
	afterMeta func(dst string)
	// fsType lets tests pretend the destination has another file system.
	fsType func(dir string) string
}

var _ application.TreeCopier = Copier{}

// Plan measures the regular files of src without modifying anything.
func (Copier) Plan(ctx context.Context, src string) (application.CopyPlan, error) {
	var plan application.CopyPlan
	root := filepath.Clean(src)
	fp := newFingerprint()
	var walk func(p string) error
	walk = func(p string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		var target string
		if info.Mode()&os.ModeSymlink != 0 {
			if target, err = os.Readlink(p); err != nil {
				return err
			}
		}
		fp.add(root, p, info, target)
		switch {
		case info.Mode().IsRegular():
			plan.Files++
			plan.Bytes += info.Size()
			plan.LargestFile = max(plan.LargestFile, info.Size())
		case info.IsDir():
			entries, err := sortedEntries(p)
			if err != nil {
				return err
			}
			for _, e := range entries {
				if err := walk(filepath.Join(p, e.Name())); err != nil {
					return err
				}
			}
		}
		return nil
	}
	if err := walk(root); err != nil {
		return plan, err
	}
	plan.Fingerprint = fp.sum()
	return plan, nil
}

func sortedEntries(dir string) ([]os.DirEntry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	sort.Slice(entries, func(a, b int) bool { return entries[a].Name() < entries[b].Name() })
	return entries, nil
}

// fingerprint hashes a tree's entries in walk order: relative path, type,
// and for files their size and modification time, for symlinks their target.
type fingerprint struct{ h hash.Hash }

func newFingerprint() *fingerprint { return &fingerprint{h: sha256.New()} }

func (f *fingerprint) add(root, path string, info os.FileInfo, target string) {
	rel, _ := filepath.Rel(root, path)
	fmt.Fprintf(f.h, "%q %o", rel, info.Mode().Type())
	switch {
	case info.Mode().IsRegular():
		fmt.Fprintf(f.h, " %d %d", info.Size(), info.ModTime().UnixNano())
	case info.Mode()&os.ModeSymlink != 0:
		fmt.Fprintf(f.h, " %q", target)
	}
	f.h.Write([]byte{'\n'})
}

func (f *fingerprint) sum() application.Digest {
	var d application.Digest
	f.h.Sum(d[:0])
	return d
}

// dirMeta is restored on a copied folder once its contents are in place.
type dirMeta struct {
	src   string
	path  string
	mode  os.FileMode
	atime time.Time
	mtime time.Time
	flags uint32
}

type job struct {
	ctx       context.Context
	hasher    application.ContentHasher
	wrap      func(io.Writer, string) io.Writer
	afterMeta func(string)
	// fsType is the destination's file system; strictMeta is set when it
	// stores extended attributes natively, so losing one fails the copy.
	fsType     string
	strictMeta bool
	progress   func(application.CopyProgress)
	created    []string
	dirs       []dirMeta
	root       string
	fp         *fingerprint
	rep        application.CopyReport
	p          application.CopyProgress
}

// Copy copies src to dst, which must not exist, and verifies every regular
// file. On any error or cancellation it removes, newest first, only the paths
// it created; a folder that someone else added files to is left in place.
func (c Copier) Copy(ctx context.Context, src, dst string, progress func(application.CopyProgress)) (application.CopyReport, error) {
	j := &job{ctx: ctx, hasher: c.Hasher, wrap: c.wrap, afterMeta: c.afterMeta, progress: progress,
		rep: application.CopyReport{Warnings: []application.CleanFailure{}}}
	fsType := c.fsType
	if fsType == nil {
		fsType = fsTypeOf
	}
	j.fsType = fsType(filepath.Dir(filepath.Clean(dst)))
	j.strictMeta = nativeMetadata(j.fsType)
	if j.hasher == nil {
		j.hasher = filehash.Hasher{}
	}
	if j.progress == nil {
		j.progress = func(application.CopyProgress) {}
	}
	j.root, j.fp = filepath.Clean(src), newFingerprint()
	if err := j.copy(filepath.Clean(src), filepath.Clean(dst)); err != nil {
		j.cleanup()
		return application.CopyReport{}, err
	}
	j.restoreDirs()
	j.rep.Fingerprint = j.fp.sum()
	return j.rep, nil
}

func (j *job) warn(path, reason string) {
	j.rep.Warnings = append(j.rep.Warnings, application.CleanFailure{Path: path, Reason: reason})
}

func (j *job) copy(src, dst string) error {
	if err := j.ctx.Err(); err != nil {
		return err
	}
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	switch mode := info.Mode(); {
	case mode&os.ModeSymlink != 0:
		target, err := os.Readlink(src)
		if err != nil {
			return err
		}
		j.fp.add(j.root, src, info, target)
		if err := os.Symlink(target, dst); err != nil {
			return err
		}
		j.created = append(j.created, dst)
		return nil
	case mode.IsDir():
		j.fp.add(j.root, src, info, "")
		return j.copyDir(src, dst, info)
	case mode.IsRegular():
		// The file is checked against info after its copy: the fingerprint
		// holds what was copied and verified.
		j.fp.add(j.root, src, info, "")
		return j.copyFile(src, dst, info)
	default:
		j.fp.add(j.root, src, info, "")
		j.warn(src, "skipped: not a regular file, folder or symlink")
		return nil
	}
}

func (j *job) copyDir(src, dst string, info os.FileInfo) error {
	if err := os.Mkdir(dst, 0o700); err != nil {
		return err
	}
	j.created = append(j.created, dst)
	entries, err := sortedEntries(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := j.copy(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
			return err
		}
	}
	if err := j.copyMeta(src, dst); err != nil {
		return err
	}
	// Children first, so restoring a parent's time is not undone by a child.
	j.dirs = append(j.dirs, dirMeta{src: src, path: dst, mode: info.Mode().Perm(), atime: accessTime(info),
		mtime: info.ModTime(), flags: flagsOf(info)})
	return nil
}

func (j *job) copyFile(src, dst string, info os.FileInfo) error {
	fd, err := syscall.Open(src, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return &os.PathError{Op: "open", Path: src, Err: err}
	}
	in := os.NewFile(uintptr(fd), src)
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	j.created = append(j.created, dst)
	noCache(out.Fd())
	sum, written, err := j.stream(in, out, src)
	if err == nil {
		err = out.Sync() // F_FULLFSYNC on macOS: the data is on the drive
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}

	now, err := in.Stat()
	if err != nil {
		return err
	}
	if written != info.Size() || now.Size() != info.Size() || !now.ModTime().Equal(info.ModTime()) {
		return fmt.Errorf("%w: %s", ErrSourceChanged, src)
	}
	if err := j.verify(dst, written, sum); err != nil {
		return err
	}
	copyXattrs(src, dst)
	if err := os.Chmod(dst, info.Mode().Perm()); err != nil {
		j.warn(src, "permissions not kept: "+err.Error())
	}
	if err := os.Chtimes(dst, accessTime(info), info.ModTime()); err != nil {
		j.warn(src, "dates not kept: "+err.Error())
	}
	_ = copyACL(src, dst)
	if j.afterMeta != nil {
		j.afterMeta(dst)
	}
	if err := j.verifyMeta(src, dst); err != nil {
		return err
	}
	j.restoreFlags(src, dst, flagsOf(info))
	j.rep.Files++
	j.rep.Bytes += written
	return nil
}

// stream copies in to out while hashing what it read from the source.
func (j *job) stream(in io.Reader, out io.Writer, src string) ([32]byte, int64, error) {
	var sum [32]byte
	w := out
	if j.wrap != nil {
		w = j.wrap(out, src)
	}
	h := sha256.New()
	buf := make([]byte, bufferSize)
	var written int64
	j.p.CurrentPath = src
	for {
		if err := j.ctx.Err(); err != nil {
			return sum, written, err
		}
		n, rerr := in.Read(buf)
		if n > 0 {
			h.Write(buf[:n])
			if _, err := w.Write(buf[:n]); err != nil {
				return sum, written, err
			}
			written += int64(n)
			j.p.BytesCopied += int64(n)
			j.progress(j.p)
		}
		if errors.Is(rerr, io.EOF) {
			break
		}
		if rerr != nil {
			return sum, written, rerr
		}
	}
	h.Sum(sum[:0])
	return sum, written, nil
}

// verify re-reads the copy from the drive and compares size and SHA-256.
func (j *job) verify(dst string, size int64, want [32]byte) error {
	info, err := os.Lstat(dst)
	if err != nil {
		return err
	}
	if info.Size() != size {
		return fmt.Errorf("%w: %s has %d bytes, expected %d", ErrVerification, dst, info.Size(), size)
	}
	got, err := j.hasher.Full(j.ctx, dst, func(n int64) {
		j.p.BytesVerified += n
		j.progress(j.p)
	})
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("%w: %s", ErrVerification, dst)
	}
	return nil
}

// restoreDirs gives copied folders their original permissions and dates.
func (j *job) restoreDirs() {
	for _, d := range j.dirs {
		if err := os.Chmod(d.path, d.mode); err != nil {
			j.warn(d.path, "permissions not kept: "+err.Error())
		}
		if err := os.Chtimes(d.path, d.atime, d.mtime); err != nil {
			j.warn(d.path, "dates not kept: "+err.Error())
		}
		j.restoreFlags(d.src, d.path, d.flags)
	}
}

// cleanup removes what this copy created, newest first. os.Remove never
// removes a folder that is not empty, so files added by anyone else stay.
func (j *job) cleanup() {
	for i := len(j.created) - 1; i >= 0; i-- {
		_ = os.Remove(j.created[i])
	}
	j.created = nil
}
