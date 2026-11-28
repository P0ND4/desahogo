package filecopy

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
)

var stamp = time.Date(2024, 3, 4, 5, 6, 7, 0, time.UTC)

func write(t *testing.T, path string, data []byte, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, stamp, stamp); err != nil {
		t.Fatal(err)
	}
}

// tree builds a source folder with nested files, an executable and a symlink.
func tree(t *testing.T) string {
	t.Helper()
	src := filepath.Join(t.TempDir(), "Trip")
	write(t, filepath.Join(src, "a.jpg"), bytes.Repeat([]byte("a"), 3<<20+17), 0o644)
	write(t, filepath.Join(src, "sub", "b.mov"), bytes.Repeat([]byte("b"), 1000), 0o600)
	write(t, filepath.Join(src, "sub", "run.sh"), []byte("#!/bin/sh\n"), 0o755)
	write(t, filepath.Join(src, "empty.txt"), nil, 0o644)
	if err := os.Symlink("/etc/hosts", filepath.Join(src, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(filepath.Join(src, "sub"), stamp, stamp); err != nil {
		t.Fatal(err)
	}
	return src
}

func TestPlanMeasuresRegularFiles(t *testing.T) {
	src := tree(t)
	plan, err := Copier{}.Plan(context.Background(), src)
	if err != nil {
		t.Fatal(err)
	}
	want := application.CopyPlan{Bytes: 3<<20 + 17 + 1000 + 10, Files: 4, LargestFile: 3<<20 + 17,
		Fingerprint: plan.Fingerprint}
	if plan != want || plan.Fingerprint == (application.Digest{}) {
		t.Fatalf("plan = %+v, want %+v", plan, want)
	}
}

func TestCopyFolderPreservesContentModesTimesAndSymlinks(t *testing.T) {
	src := tree(t)
	dst := filepath.Join(t.TempDir(), "Trip")
	var last application.CopyProgress
	rep, err := Copier{}.Copy(context.Background(), src, dst, func(p application.CopyProgress) { last = p })
	if err != nil {
		t.Fatal(err)
	}
	if rep.Files != 4 || rep.Bytes != 3<<20+17+1010 {
		t.Fatalf("report = %+v", rep)
	}
	if last.BytesCopied != rep.Bytes || last.BytesVerified != rep.Bytes {
		t.Fatalf("progress = %+v", last)
	}
	for _, rel := range []string{"a.jpg", "sub/b.mov", "sub/run.sh", "empty.txt"} {
		want, _ := os.ReadFile(filepath.Join(src, rel))
		got, err := os.ReadFile(filepath.Join(dst, rel))
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("%s: content differs (%v)", rel, err)
		}
		si, _ := os.Stat(filepath.Join(src, rel))
		di, _ := os.Stat(filepath.Join(dst, rel))
		if si.Mode() != di.Mode() {
			t.Errorf("%s: mode %v, want %v", rel, di.Mode(), si.Mode())
		}
		if !di.ModTime().Equal(stamp) {
			t.Errorf("%s: mtime %v, want %v", rel, di.ModTime(), stamp)
		}
	}
	if di, _ := os.Stat(filepath.Join(dst, "sub")); !di.ModTime().Equal(stamp) {
		t.Errorf("folder mtime %v, want %v", di.ModTime(), stamp)
	}
	li, err := os.Lstat(filepath.Join(dst, "link"))
	if err != nil || li.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("link was not copied as a symlink: %v %v", li, err)
	}
	if target, _ := os.Readlink(filepath.Join(dst, "link")); target != "/etc/hosts" {
		t.Fatalf("link target = %q", target)
	}
}

func TestFingerprintChangesWhenTheTreeChanges(t *testing.T) {
	src := tree(t)
	ctx := context.Background()
	rep, err := Copier{}.Copy(ctx, src, filepath.Join(t.TempDir(), "Trip"), nil)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := Copier{}.Plan(ctx, src)
	if err != nil {
		t.Fatal(err)
	}
	// What was copied and verified is exactly what is there now.
	if rep.Fingerprint != plan.Fingerprint {
		t.Fatal("the copy's fingerprint differs from the unchanged original's")
	}
	changes := []func(){
		func() { write(t, filepath.Join(src, "sub", "new.txt"), []byte("n"), 0o644) },
		func() { _ = os.Chtimes(filepath.Join(src, "a.jpg"), stamp, stamp.Add(time.Second)) },
		func() { write(t, filepath.Join(src, "empty.txt"), []byte("now with data"), 0o644) },
		func() { _ = os.Remove(filepath.Join(src, "link")) },
	}
	seen := map[application.Digest]bool{plan.Fingerprint: true}
	for i, change := range changes {
		change()
		p, err := Copier{}.Plan(ctx, src)
		if err != nil {
			t.Fatal(err)
		}
		if seen[p.Fingerprint] {
			t.Fatalf("change %d did not change the fingerprint", i)
		}
		seen[p.Fingerprint] = true
	}
}

func TestCopySingleFile(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "movie.mp4")
	write(t, src, bytes.Repeat([]byte("m"), 2<<20), 0o640)
	dst := filepath.Join(t.TempDir(), "movie.mp4")
	rep, err := Copier{}.Copy(context.Background(), src, dst, func(application.CopyProgress) {})
	if err != nil || rep.Files != 1 || rep.Bytes != 2<<20 {
		t.Fatalf("rep = %+v, err = %v", rep, err)
	}
	di, _ := os.Stat(dst)
	if di.Mode() != 0o640 || !di.ModTime().Equal(stamp) {
		t.Fatalf("mode %v mtime %v", di.Mode(), di.ModTime())
	}
}

func TestCopyRefusesAnExistingDestination(t *testing.T) {
	src := tree(t)
	dst := t.TempDir() // exists
	marker := filepath.Join(dst, "keep.txt")
	write(t, marker, []byte("x"), 0o644)
	if _, err := (Copier{}).Copy(context.Background(), src, dst, func(application.CopyProgress) {}); !errors.Is(err, os.ErrExist) {
		t.Fatalf("err = %v, want exists", err)
	}
	if _, err := os.Stat(marker); err != nil {
		t.Fatal("existing destination content must stay")
	}
}

// corruptWriter flips one byte of the stream it forwards.
type corruptWriter struct {
	w    io.Writer
	done bool
}

func (c *corruptWriter) Write(p []byte) (int, error) {
	if !c.done && len(p) > 0 {
		q := append([]byte{}, p...)
		q[0] ^= 0xff
		c.done = true
		return c.w.Write(q)
	}
	return c.w.Write(p)
}

func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	_ = filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		data := ""
		if info.Mode().IsRegular() {
			b, _ := os.ReadFile(p)
			data = string(b)
		}
		out[p] = info.Mode().String() + info.ModTime().String() + data
		return nil
	})
	return out
}

func TestVerificationFailureRemovesThePartialCopyAndKeepsTheSource(t *testing.T) {
	src := tree(t)
	before := snapshot(t, src)
	vol := t.TempDir()
	other := filepath.Join(vol, "other.txt")
	write(t, other, []byte("not ours"), 0o644)
	dst := filepath.Join(vol, "Trip")
	c := Copier{wrap: func(w io.Writer, path string) io.Writer {
		if strings.HasSuffix(path, "b.mov") {
			return &corruptWriter{w: w}
		}
		return w
	}}
	_, err := c.Copy(context.Background(), src, dst, func(application.CopyProgress) {})
	if !errors.Is(err, ErrVerification) {
		t.Fatalf("err = %v, want verification failure", err)
	}
	if _, err := os.Lstat(dst); !os.IsNotExist(err) {
		t.Fatalf("partial copy left at destination: %v", err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatal("unrelated file on the drive was removed")
	}
	after := snapshot(t, src)
	if len(after) != len(before) {
		t.Fatal("source changed")
	}
	for k, v := range before {
		if after[k] != v {
			t.Fatalf("source %s changed", k)
		}
	}
}

func TestCancelMidCopyRemovesOnlyCreatedPaths(t *testing.T) {
	src := tree(t)
	vol := t.TempDir()
	other := filepath.Join(vol, "other.txt")
	write(t, other, []byte("not ours"), 0o644)
	dst := filepath.Join(vol, "Trip")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, err := Copier{}.Copy(ctx, src, dst, func(p application.CopyProgress) {
		if p.BytesCopied > 1<<20 {
			cancel()
		}
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	if _, err := os.Lstat(dst); !os.IsNotExist(err) {
		t.Fatalf("partial copy left: %v", err)
	}
	if _, err := os.Stat(other); err != nil {
		t.Fatal("unrelated file removed")
	}
	if _, err := os.Stat(filepath.Join(src, "a.jpg")); err != nil {
		t.Fatal("source removed")
	}
}

func TestCleanupKeepsForeignFilesAddedInsideTheCopy(t *testing.T) {
	src := tree(t)
	dst := filepath.Join(t.TempDir(), "Trip")
	foreign := filepath.Join(dst, "sub", "foreign.txt")
	c := Copier{wrap: func(w io.Writer, path string) io.Writer {
		if strings.HasSuffix(path, "b.mov") {
			_ = os.WriteFile(foreign, []byte("someone else"), 0o644)
			return &corruptWriter{w: w}
		}
		return w
	}}
	if _, err := c.Copy(context.Background(), src, dst, func(application.CopyProgress) {}); err == nil {
		t.Fatal("expected failure")
	}
	if _, err := os.Stat(foreign); err != nil {
		t.Fatalf("a file this copy did not create was removed: %v", err)
	}
}

func TestSocketsAreSkippedWithAWarning(t *testing.T) {
	// Unix socket paths are limited to ~104 bytes; use a short temp folder.
	dir, err := os.MkdirTemp("/tmp", "dsg")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	src := filepath.Join(dir, "s")
	write(t, filepath.Join(src, "f.txt"), []byte("hi"), 0o644)
	l, err := net.Listen("unix", filepath.Join(src, "sock"))
	if err != nil {
		t.Skipf("unix sockets unavailable: %v", err)
	}
	defer l.Close()
	dst := filepath.Join(dir, "d")
	rep, err := Copier{}.Copy(context.Background(), src, dst, func(application.CopyProgress) {})
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Warnings) != 1 || rep.Warnings[0].Path != filepath.Join(src, "sock") {
		t.Fatalf("warnings = %+v", rep.Warnings)
	}
	if _, err := os.Lstat(filepath.Join(dst, "sock")); !os.IsNotExist(err) {
		t.Fatal("socket must not be copied")
	}
}

func TestSourceChangedDuringCopyFails(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "log.txt")
	write(t, src, bytes.Repeat([]byte("l"), 4096), 0o644)
	dst := filepath.Join(t.TempDir(), "log.txt")
	c := Copier{wrap: func(w io.Writer, _ string) io.Writer {
		f, _ := os.OpenFile(src, os.O_APPEND|os.O_WRONLY, 0)
		_, _ = f.WriteString("more")
		_ = f.Close()
		return w
	}}
	if _, err := c.Copy(context.Background(), src, dst, func(application.CopyProgress) {}); err == nil {
		t.Fatal("a source that changed while copying must fail")
	}
	if _, err := os.Lstat(dst); !os.IsNotExist(err) {
		t.Fatal("partial copy left")
	}
}
