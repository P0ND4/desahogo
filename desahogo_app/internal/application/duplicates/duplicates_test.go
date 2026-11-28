package duplicates_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/duplicates"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/filehash"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/fswalk"
)

// These tests run the duplicate finder with the real lister and hasher on
// temporary folders. The Trash is a fake that moves files to another temp folder.

const mb = 1 << 20

type dupFS struct{}

func (dupFS) ReadDir(string) ([]ports.DirEntry, error) { return nil, errors.New("unused") }

func (dupFS) Stat(path string) (ports.FileMeta, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return ports.FileMeta{}, err
	}
	return ports.FileMeta{IsDir: info.IsDir(), Size: info.Size(), Length: info.Size(), Modified: info.ModTime()}, nil
}

type dupBin struct {
	mu    sync.Mutex
	dir   string
	moved []string
	fail  map[string]bool
}

func (b *dupBin) Trash(path string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.fail[path] {
		return errors.New("in use")
	}
	b.moved = append(b.moved, path)
	return os.Rename(path, filepath.Join(b.dir, filepath.Base(path)+"-"+time.Now().Format("150405.000000000")))
}

func (b *dupBin) Empty() error { return errors.New("never empty in tests") }

type dupClones map[string]int64

func (c dupClones) PrivateSize(path string) (int64, bool) {
	v, ok := c[path]
	return v, ok
}

type dupFixture struct {
	home string
	bin  *dupBin
	svc  *duplicates.DuplicatesService
}

func newDupFixture(t *testing.T, mutate ...func(*duplicates.DuplicatesDeps)) *dupFixture {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	bin := &dupBin{dir: t.TempDir(), fail: map[string]bool{}}
	deps := duplicates.DuplicatesDeps{
		Home:    home,
		Lister:  fswalk.NewLister(4),
		Hasher:  filehash.Hasher{},
		FS:      dupFS{},
		Bin:     bin,
		MinSize: mb,
		Workers: 3,
	}
	for _, m := range mutate {
		m(&deps)
	}
	return &dupFixture{home: home, bin: bin, svc: duplicates.NewDuplicatesService(deps)}
}

// content returns size bytes derived from seed, so equal seeds mean equal content.
func content(seed byte, size int) []byte {
	b := make([]byte, size)
	for i := range b {
		b[i] = seed + byte(i%251)
	}
	return b
}

func (f *dupFixture) write(t *testing.T, rel string, data []byte, modified time.Time) string {
	t.Helper()
	p := filepath.Join(f.home, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if !modified.IsZero() {
		if err := os.Chtimes(p, modified, modified); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

func (f *dupFixture) scan(t *testing.T) duplicates.DuplicatesReport {
	t.Helper()
	rep, err := f.svc.Scan(context.Background(), nil)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	return rep
}

func groupPaths(rep duplicates.DuplicatesReport) [][]string {
	out := make([][]string, 0, len(rep.Groups))
	for _, g := range rep.Groups {
		ps := make([]string, 0, len(g.Files))
		for _, fl := range g.Files {
			ps = append(ps, fl.Path)
		}
		sort.Strings(ps)
		out = append(out, ps)
	}
	return out
}

var day = time.Date(2025, 3, 1, 12, 0, 0, 0, time.UTC)

func TestDuplicatesGroupsIdenticalFilesBySizeThenHash(t *testing.T) {
	f := newDupFixture(t)
	a := f.write(t, "Pictures/a.jpg", content(1, 2*mb), day)
	b := f.write(t, "Downloads/a copy.jpg", content(1, 2*mb), day.Add(time.Hour))
	// Same size, different content in the middle: the sample hash matches, the full hash does not.
	middle := content(1, 2*mb)
	middle[mb] ^= 0xFF
	f.write(t, "Downloads/almost.jpg", middle, day)
	// Same size, different start.
	f.write(t, "Documents/other.bin", content(9, 2*mb), day)
	// Unique size.
	f.write(t, "Documents/unique.bin", content(1, 3*mb), day)
	// Below the minimum size.
	f.write(t, "Documents/small1.txt", content(5, mb/2), day)
	f.write(t, "Documents/small2.txt", content(5, mb/2), day)

	rep := f.scan(t)
	got := groupPaths(rep)
	want := []string{b, a}
	if len(got) != 1 || strings.Join(got[0], "|") != strings.Join(want, "|") {
		t.Fatalf("groups = %v, want [%v]", got, want)
	}
	g := rep.Groups[0]
	if g.Bytes != 2*mb || g.WastedBytes != 2*mb || rep.TotalWastedBytes != 2*mb {
		t.Fatalf("bytes = %d wasted = %d total = %d", g.Bytes, g.WastedBytes, rep.TotalWastedBytes)
	}
	if rep.FilesExamined != 5 {
		t.Fatalf("files examined = %d, want 5 (files of at least 1 MB)", rep.FilesExamined)
	}
	for _, fl := range g.Files {
		if fl.Bytes != 2*mb || fl.ModifiedMs == 0 {
			t.Fatalf("file %+v lacks size or date", fl)
		}
	}
}

func TestDuplicatesSortsGroupsByWastedBytesAndSuggestsTheOldestCopy(t *testing.T) {
	f := newDupFixture(t)
	f.write(t, "small/1.bin", content(2, mb), day)
	f.write(t, "small/2.bin", content(2, mb), day)
	f.write(t, "small/3.bin", content(2, mb), day)
	f.write(t, "big/copy.bin", content(3, 4*mb), day.Add(time.Hour))
	f.write(t, "big/original-with-a-long-name.bin", content(3, 4*mb), day)

	rep := f.scan(t)
	if len(rep.Groups) != 2 || rep.Groups[0].WastedBytes != 4*mb || rep.Groups[1].WastedBytes != 2*mb {
		t.Fatalf("groups not sorted by wasted bytes: %+v", rep.Groups)
	}
	keep := func(g duplicates.DuplicateGroup) []string {
		var ks []string
		for _, fl := range g.Files {
			if fl.Keep {
				ks = append(ks, filepath.Base(fl.Path))
			}
		}
		return ks
	}
	if k := keep(rep.Groups[0]); len(k) != 1 || k[0] != "original-with-a-long-name.bin" {
		t.Fatalf("keep big = %v, want the oldest", k)
	}
	if k := keep(rep.Groups[1]); len(k) != 1 || k[0] != "1.bin" {
		t.Fatalf("keep small = %v, want the shortest then alphabetical path", k)
	}
	if rep.Groups[0].ID == "" || rep.Groups[0].ID == rep.Groups[1].ID {
		t.Fatal("groups need distinct IDs")
	}
}

func TestDuplicatesIgnoresHardlinksOfTheSameFile(t *testing.T) {
	f := newDupFixture(t)
	a := f.write(t, "docs/a.bin", content(4, 2*mb), day)
	if err := os.Link(a, filepath.Join(f.home, "docs/a-link.bin")); err != nil {
		t.Fatal(err)
	}
	if rep := f.scan(t); len(rep.Groups) != 0 {
		t.Fatalf("hardlinks reported as duplicates: %v", groupPaths(rep))
	}

	// A real copy joins the group once, together with a single name of the hardlinked inode.
	f.write(t, "docs/copy.bin", content(4, 2*mb), day)
	rep := f.scan(t)
	if len(rep.Groups) != 1 || len(rep.Groups[0].Files) != 2 {
		t.Fatalf("groups = %v, want one group of 2", groupPaths(rep))
	}
}

func TestDuplicatesHonorsExclusions(t *testing.T) {
	f := newDupFixture(t)
	data := content(6, mb)
	f.write(t, "Documents/keep.bin", data, day)
	for _, rel := range []string{
		"Library/Caches/x.bin", ".Trash/x.bin", ".config/x.bin", "code/app/.git/objects/x.bin",
		"code/app/node_modules/pkg/x.bin", "Applications/Tool.app/Contents/x.bin",
		"Pictures/Photos Library.photoslibrary/originals/x.bin", "Movies/Edit.fcpbundle/x.bin",
		"Music/Song.logicx/x.bin",
	} {
		f.write(t, rel, data, day)
	}
	rep := f.scan(t)
	if len(rep.Groups) != 0 {
		t.Fatalf("excluded folders were compared: %v", groupPaths(rep))
	}
	if rep.FilesExamined != 1 {
		t.Fatalf("files examined = %d, want 1", rep.FilesExamined)
	}
}

func TestDuplicatesNeverFollowsSymlinks(t *testing.T) {
	f := newDupFixture(t)
	a := f.write(t, "Documents/a.bin", content(7, mb), day)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "same.bin"), content(7, mb), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(a, filepath.Join(f.home, "Documents/link.bin")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(f.home, "outside")); err != nil {
		t.Fatal(err)
	}
	if rep := f.scan(t); len(rep.Groups) != 0 || rep.FilesExamined != 1 {
		t.Fatalf("symlinks followed: %v (examined %d)", groupPaths(rep), rep.FilesExamined)
	}
}

func TestDuplicatesMarksAPFSClones(t *testing.T) {
	var clones dupClones = map[string]int64{}
	f := newDupFixture(t, func(d *duplicates.DuplicatesDeps) { d.Clones = clones })
	a := f.write(t, "a.bin", content(8, mb), day)
	b := f.write(t, "b.bin", content(8, mb), day)
	clones[a], clones[b] = 0, 0 // every block shared
	rep := f.scan(t)
	if len(rep.Groups) != 1 || !rep.Groups[0].Cloned || !rep.CloneAware {
		t.Fatalf("clone not detected: %+v", rep)
	}
	for _, fl := range rep.Groups[0].Files {
		if !fl.Cloned {
			t.Fatalf("file %s not marked as clone", fl.Path)
		}
	}
}

func TestDuplicatesReportsProgressPhases(t *testing.T) {
	f := newDupFixture(t)
	f.write(t, "a.bin", content(1, 2*mb), day)
	f.write(t, "b.bin", content(1, 2*mb), day)
	var phases []string
	var last duplicates.DuplicateProgress
	_, err := f.svc.Scan(context.Background(), func(p duplicates.DuplicateProgress) {
		if len(phases) == 0 || phases[len(phases)-1] != p.Phase {
			phases = append(phases, p.Phase)
		}
		last = p
	})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(phases, ",") != "listing,comparing,hashing,done" {
		t.Fatalf("phases = %v", phases)
	}
	if last.FilesExamined != 2 || last.BytesHashed != 4*mb || last.BytesToHash != 4*mb {
		t.Fatalf("final progress = %+v", last)
	}
}

func TestDuplicatesScanCanBeCancelled(t *testing.T) {
	f := newDupFixture(t)
	f.write(t, "a.bin", content(1, mb), day)
	f.write(t, "b.bin", content(1, mb), day)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := f.svc.Scan(ctx, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	// A cancelled scan leaves no result to act on.
	if _, err := f.svc.Trash(context.Background(), []string{filepath.Join(f.home, "a.bin")}); !errors.Is(err, duplicates.ErrDuplicatesNotScanned) {
		t.Fatalf("trash after cancelled scan: %v", err)
	}
}

func threeCopies(t *testing.T, f *dupFixture) (a, b, c string) {
	a = f.write(t, "Pictures/a.jpg", content(1, mb), day)
	b = f.write(t, "Downloads/b.jpg", content(1, mb), day.Add(time.Hour))
	c = f.write(t, "Desktop/c.jpg", content(1, mb), day.Add(2*time.Hour))
	f.scan(t)
	return a, b, c
}

func TestTrashDuplicatesMovesSelectedCopiesAndUpdatesTheResult(t *testing.T) {
	f := newDupFixture(t)
	a, b, c := threeCopies(t, f)
	res, err := f.svc.Trash(context.Background(), []string{b, c})
	if err != nil {
		t.Fatal(err)
	}
	if res.MovedItems != 2 || res.MovedBytes != 2*mb || len(res.Failures) != 0 {
		t.Fatalf("result = %+v", res)
	}
	if strings.Join(f.bin.moved, "|") != b+"|"+c {
		t.Fatalf("trashed %v", f.bin.moved)
	}
	if _, err := os.Stat(a); err != nil {
		t.Fatalf("kept copy is gone: %v", err)
	}
	if len(res.Report.Groups) != 0 {
		t.Fatalf("a group with one copy left must disappear: %+v", res.Report.Groups)
	}
	// The trashed paths no longer belong to the result.
	if _, err := f.svc.Trash(context.Background(), []string{b}); !errors.Is(err, duplicates.ErrPathNotInDuplicates) {
		t.Fatalf("second trash: %v", err)
	}
}

func TestTrashDuplicatesRefusesToTrashEveryCopy(t *testing.T) {
	f := newDupFixture(t)
	a, b, c := threeCopies(t, f)
	if _, err := f.svc.Trash(context.Background(), []string{a, b, c}); !errors.Is(err, duplicates.ErrWouldTrashAllCopies) {
		t.Fatalf("err = %v, want ErrWouldTrashAllCopies", err)
	}
	if len(f.bin.moved) != 0 {
		t.Fatalf("moved %v before refusing", f.bin.moved)
	}
}

func TestTrashDuplicatesRefusesWhenTheKeptCopyIsGone(t *testing.T) {
	f := newDupFixture(t)
	a, b, _ := threeCopies(t, f)
	c := filepath.Join(f.home, "Desktop/c.jpg")
	if err := os.Remove(c); err != nil {
		t.Fatal(err)
	}
	// Only a would remain on disk, so trashing a and b loses every copy.
	if _, err := f.svc.Trash(context.Background(), []string{a, b}); !errors.Is(err, duplicates.ErrWouldTrashAllCopies) {
		t.Fatalf("err = %v, want ErrWouldTrashAllCopies", err)
	}
}

func TestTrashDuplicatesRefusesUnknownPaths(t *testing.T) {
	f := newDupFixture(t)
	_, b, _ := threeCopies(t, f)
	stranger := f.write(t, "Documents/stranger.bin", content(3, mb), day)
	for _, paths := range [][]string{
		{stranger},
		{b, stranger},
		{f.home + "/Downloads/../Downloads/b.jpg"},
		{},
	} {
		if _, err := f.svc.Trash(context.Background(), paths); err == nil {
			t.Fatalf("Trash(%v) accepted", paths)
		}
	}
	if len(f.bin.moved) != 0 {
		t.Fatalf("moved %v", f.bin.moved)
	}
}

func TestTrashDuplicatesEnforcesTheSafetyGuard(t *testing.T) {
	f := newDupFixture(t)
	threeCopies(t, f)
	// The guard only allows paths inside the home it was given; a service with a
	// different home must refuse the very same result paths.
	g := newDupFixture(t)
	a, b, _ := threeCopies(t, g)
	g.svc = duplicates.NewDuplicatesService(duplicates.DuplicatesDeps{
		Home: f.home, Lister: fswalk.NewLister(2), Hasher: filehash.Hasher{}, FS: dupFS{}, Bin: g.bin, MinSize: mb,
		Roots: []string{g.home},
	})
	if _, err := g.svc.Scan(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if _, err := g.svc.Trash(context.Background(), []string{b}); !errors.Is(err, ports.ErrUnsafePath) {
		t.Fatalf("err = %v, want ErrUnsafePath", err)
	}
	_ = a
	if len(g.bin.moved) != 0 {
		t.Fatalf("moved %v", g.bin.moved)
	}
}

func TestTrashDuplicatesReportsFailuresAndKeepsThem(t *testing.T) {
	f := newDupFixture(t)
	a, b, c := threeCopies(t, f)
	f.bin.fail[c] = true
	res, err := f.svc.Trash(context.Background(), []string{b, c})
	if err != nil {
		t.Fatal(err)
	}
	if res.MovedItems != 1 || len(res.Failures) != 1 || res.Failures[0].Path != c {
		t.Fatalf("result = %+v", res)
	}
	if got := groupPaths(res.Report); len(got) != 1 || strings.Join(got[0], "|") != c+"|"+a {
		t.Fatalf("remaining groups = %v", got)
	}
}

func TestTrashDuplicatesRefusesFilesChangedSinceTheScan(t *testing.T) {
	f := newDupFixture(t)
	_, b, _ := threeCopies(t, f)
	if err := os.WriteFile(b, content(2, mb), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := f.svc.Trash(context.Background(), []string{b})
	if err != nil {
		t.Fatal(err)
	}
	if res.MovedItems != 0 || len(res.Failures) != 1 {
		t.Fatalf("changed file was trashed: %+v", res)
	}
}

func TestTrashDuplicatesRefusesFilesWhoseSizeChangedButNotTheirDate(t *testing.T) {
	f := newDupFixture(t)
	_, b, _ := threeCopies(t, f)
	// Same modification time as at scan time, different length.
	f.write(t, "Downloads/b.jpg", content(1, mb+10), day.Add(time.Hour))
	res, err := f.svc.Trash(context.Background(), []string{b})
	if err != nil {
		t.Fatal(err)
	}
	if res.MovedItems != 0 || len(res.Failures) != 1 || res.Failures[0].Path != b {
		t.Fatalf("resized file was trashed: %+v", res)
	}
	if len(f.bin.moved) != 0 {
		t.Fatalf("trash received %v", f.bin.moved)
	}
}

func TestTrashDuplicatesRefusesWhenTheKeptCopyChangedSize(t *testing.T) {
	f := newDupFixture(t)
	a, b, c := threeCopies(t, f)
	f.write(t, "Pictures/a.jpg", content(1, mb+10), day)
	f.write(t, "Desktop/c.jpg", content(1, mb+10), day.Add(2*time.Hour))
	_, err := f.svc.Trash(context.Background(), []string{b})
	if !errors.Is(err, duplicates.ErrWouldTrashAllCopies) {
		t.Fatalf("err = %v, want ErrWouldTrashAllCopies (a=%s c=%s)", err, a, c)
	}
	if len(f.bin.moved) != 0 {
		t.Fatalf("trash received %v", f.bin.moved)
	}
}
