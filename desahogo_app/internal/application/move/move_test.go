package move

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/volume"
)

// fakeInspector reports fixed facts per mount.
type fakeInspector map[string]volume.VolumeInfo

func (f fakeInspector) Inspect(_ context.Context, mount string) (volume.VolumeInfo, error) {
	v, ok := f[mount]
	if !ok {
		return volume.VolumeInfo{}, errors.New("not a volume")
	}
	return v, nil
}

// fakeCopier records calls and copies nothing; failOn makes Copy fail for a source.
type fakeCopier struct {
	mu     sync.Mutex
	plans  map[string]ports.CopyPlan
	failOn map[string]error
	copies [][2]string
	log    *[]string
	// beforeCopy runs at the start of every Copy; afterCopy once it succeeded.
	beforeCopy func()
	afterCopy  func(src string)
}

func (c *fakeCopier) Plan(_ context.Context, src string) (ports.CopyPlan, error) {
	p, ok := c.plans[src]
	if !ok {
		return ports.CopyPlan{}, os.ErrNotExist
	}
	return p, nil
}

func (c *fakeCopier) Copy(ctx context.Context, src, dst string, progress func(ports.CopyProgress)) (ports.CopyReport, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	*c.log = append(*c.log, "copy "+src)
	if c.beforeCopy != nil {
		c.beforeCopy()
	}
	if err := c.failOn[src]; err != nil {
		return ports.CopyReport{}, err
	}
	if err := ctx.Err(); err != nil {
		return ports.CopyReport{}, err
	}
	p := c.plans[src]
	progress(ports.CopyProgress{BytesCopied: p.Bytes, BytesVerified: p.Bytes, CurrentPath: src})
	c.copies = append(c.copies, [2]string{src, dst})
	if c.afterCopy != nil {
		c.afterCopy(src)
	}
	return ports.CopyReport{Files: p.Files, Bytes: p.Bytes, Fingerprint: p.Fingerprint, Warnings: []ports.CleanFailure{}}, nil
}

// orderedBin records trashed paths in the shared log.
type orderedBin struct {
	log  *[]string
	fail map[string]error
}

func (b orderedBin) Trash(p string) error {
	*b.log = append(*b.log, "trash "+p)
	return b.fail[p]
}
func (orderedBin) Empty() error { return errors.New("never empties") }

type moveFixture struct {
	svc    *MoveService
	copier *fakeCopier
	log    *[]string
	home   string
	vols   string
	t7     string
	bin    *orderedBin
}

func newMoveFixture(t *testing.T) *moveFixture {
	t.Helper()
	home := t.TempDir()
	vols := t.TempDir()
	t7 := filepath.Join(vols, "T7")
	for _, d := range []string{t7, filepath.Join(vols, "Backup"), filepath.Join(vols, "Startup"), filepath.Join(vols, "RO"),
		filepath.Join(home, "Movies")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("/", filepath.Join(vols, "Macintosh HD")); err != nil {
		t.Fatal(err)
	}
	log := &[]string{}
	insp := fakeInspector{
		t7:                             {Name: "T7", Mount: t7, FSType: "exfat", Writable: true, Removable: true, Total: 100 << 30, Free: 50 << 30},
		filepath.Join(vols, "Backup"):  {Name: "Backup", Mount: filepath.Join(vols, "Backup"), FSType: "apfs", Writable: true, External: true, TimeMachine: true},
		filepath.Join(vols, "Startup"): {Name: "Startup", Mount: filepath.Join(vols, "Startup"), FSType: "apfs", Writable: true, StartupDisk: true},
		filepath.Join(vols, "RO"):      {Name: "RO", Mount: filepath.Join(vols, "RO"), FSType: "hfs", External: true},
	}
	movie := filepath.Join(home, "Movies", "film.mp4")
	copier := &fakeCopier{
		plans: map[string]ports.CopyPlan{
			movie:                                 {Bytes: 2 << 30, Files: 1, LargestFile: 2 << 30},
			filepath.Join(home, "Movies", "Trip"): {Bytes: 1 << 30, Files: 3, LargestFile: 512 << 20},
		},
		failOn: map[string]error{},
		log:    log,
	}
	bin := &orderedBin{log: log, fail: map[string]error{}}
	svc := NewMoveService(MoveDeps{
		Home: home, VolumesRoot: vols, FS: osFS{}, Inspector: insp, Copier: copier, Bin: bin,
	})
	return &moveFixture{svc: svc, copier: copier, log: log, home: home, vols: vols, t7: t7, bin: bin}
}

// osFS is a minimal FileSystem over the real (temporary) disk.
type osFS struct{}

func (osFS) ReadDir(path string) ([]ports.DirEntry, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	out := []ports.DirEntry{}
	for _, e := range entries {
		out = append(out, ports.DirEntry{Name: e.Name(), IsDir: e.IsDir(), IsSymlink: e.Type()&os.ModeSymlink != 0})
	}
	return out, nil
}

func (osFS) Stat(path string) (ports.FileMeta, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return ports.FileMeta{}, err
	}
	return ports.FileMeta{IsDir: info.IsDir(), Length: info.Size(), Modified: info.ModTime()}, nil
}

func TestListVolumesKeepsOnlyEligibleDestinationsWithWarnings(t *testing.T) {
	f := newMoveFixture(t)
	vols, err := f.svc.ListVolumes(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(vols) != 1 || vols[0].Mount != f.t7 {
		t.Fatalf("volumes = %+v, want only T7", vols)
	}
	if !reflect.DeepEqual(vols[0].Warnings, []string{volume.VolumeWarningNoMacMetadata}) {
		t.Fatalf("warnings = %v", vols[0].Warnings)
	}
	if vols[0].FreeBytes != 50<<30 || vols[0].TotalBytes != 100<<30 || vols[0].FSType != "exfat" {
		t.Fatalf("volume = %+v", vols[0])
	}
}

func TestMoveCopiesVerifiesThenTrashesOriginal(t *testing.T) {
	f := newMoveFixture(t)
	movie := filepath.Join(f.home, "Movies", "film.mp4")
	var last MoveProgress
	res, err := f.svc.Move(context.Background(), []string{movie}, f.t7, func(p MoveProgress) { last = p })
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"copy " + movie, "trash " + movie}
	if !reflect.DeepEqual(*f.log, want) {
		t.Fatalf("order = %v, want %v", *f.log, want)
	}
	if len(res.Moved) != 1 || res.Moved[0].Destination != filepath.Join(f.t7, "film.mp4") || res.MovedBytes != 2<<30 {
		t.Fatalf("result = %+v", res)
	}
	if last.Phase != MovePhaseDone || last.BytesTotal != 2<<30 || last.BytesVerified != 2<<30 {
		t.Fatalf("last progress = %+v", last)
	}
}

func TestMoveAddsSuffixWhenTheNameIsTaken(t *testing.T) {
	f := newMoveFixture(t)
	if err := os.WriteFile(filepath.Join(f.t7, "film.mp4"), []byte("other"), 0o644); err != nil {
		t.Fatal(err)
	}
	movie := filepath.Join(f.home, "Movies", "film.mp4")
	res, err := f.svc.Move(context.Background(), []string{movie}, f.t7, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := res.Moved[0].Destination; got != filepath.Join(f.t7, "film (2).mp4") {
		t.Fatalf("destination = %s", got)
	}
}

func TestMoveFailedCopyNeverTrashesTheOriginal(t *testing.T) {
	f := newMoveFixture(t)
	movie := filepath.Join(f.home, "Movies", "film.mp4")
	trip := filepath.Join(f.home, "Movies", "Trip")
	f.copier.failOn[movie] = errors.New("verification failed: checksum mismatch")
	res, err := f.svc.Move(context.Background(), []string{movie, trip}, f.t7, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range *f.log {
		if e == "trash "+movie {
			t.Fatal("original trashed after a failed copy")
		}
	}
	if len(res.Failures) != 1 || res.Failures[0].Path != movie || len(res.Moved) != 1 || res.Moved[0].Source != trip {
		t.Fatalf("result = %+v", res)
	}
}

func TestMoveKeepsTheOriginalWhenItChangedDuringTheMove(t *testing.T) {
	f := newMoveFixture(t)
	trip := filepath.Join(f.home, "Movies", "Trip")
	movie := filepath.Join(f.home, "Movies", "film.mp4")
	// A file was added to the folder after it was copied and verified.
	f.copier.afterCopy = func(src string) {
		if src == trip {
			p := f.copier.plans[trip]
			p.Fingerprint[0] ^= 1
			f.copier.plans[trip] = p
		}
	}
	res, err := f.svc.Move(context.Background(), []string{trip, movie}, f.t7, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"copy " + trip, "copy " + movie, "trash " + movie}; !reflect.DeepEqual(*f.log, want) {
		t.Fatalf("order = %v, want %v", *f.log, want)
	}
	if len(res.Failures) != 1 || res.Failures[0].Path != trip || res.Failures[0].Destination != filepath.Join(f.t7, "Trip") ||
		!strings.Contains(res.Failures[0].Reason, "changed during the move") {
		t.Fatalf("failures = %+v", res.Failures)
	}
	if len(res.Moved) != 1 || res.Moved[0].Source != movie {
		t.Fatalf("moved = %+v", res.Moved)
	}
}

func TestMoveKeepsVerifiedCopyWhenTrashFails(t *testing.T) {
	f := newMoveFixture(t)
	movie := filepath.Join(f.home, "Movies", "film.mp4")
	f.bin.fail[movie] = errors.New("in use")
	res, err := f.svc.Move(context.Background(), []string{movie}, f.t7, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Moved) != 0 || len(res.Failures) != 1 || res.Failures[0].Destination != filepath.Join(f.t7, "film.mp4") {
		t.Fatalf("result = %+v", res)
	}
}

func TestMoveRejectsUnsafeNestedAndUnknownDestinations(t *testing.T) {
	f := newMoveFixture(t)
	movie := filepath.Join(f.home, "Movies", "film.mp4")
	cases := []struct {
		name  string
		paths []string
		mount string
		want  error
	}{
		{"protected folder", []string{filepath.Join(f.home, "Movies")}, f.t7, ports.ErrUnsafePath},
		{"outside home", []string{"/etc/hosts"}, f.t7, ports.ErrUnsafePath},
		{"relative", []string{"film.mp4"}, f.t7, ports.ErrUnsafePath},
		{"source inside destination", []string{filepath.Join(f.t7, "x")}, f.t7, ports.ErrUnsafePath},
		{"nested sources", []string{filepath.Join(f.home, "Movies", "Trip"), filepath.Join(f.home, "Movies", "Trip", "a.jpg")}, f.t7, ErrMoveOverlap},
		{"time machine", []string{movie}, filepath.Join(f.vols, "Backup"), ErrVolumeUnavailable},
		{"startup disk", []string{movie}, filepath.Join(f.vols, "Startup"), ErrVolumeUnavailable},
		{"read-only", []string{movie}, filepath.Join(f.vols, "RO"), ErrVolumeUnavailable},
		{"not mounted", []string{movie}, filepath.Join(f.vols, "Gone"), ErrVolumeUnavailable},
		{"nothing selected", nil, f.t7, ErrNothingToMove},
	}
	for _, c := range cases {
		if _, err := f.svc.Move(context.Background(), c.paths, c.mount, nil); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", c.name, err, c.want)
		}
	}
	if len(*f.log) != 0 {
		t.Fatalf("rejected moves must not copy or trash: %v", *f.log)
	}
}

func TestMoveRejectsDestinationInsideSource(t *testing.T) {
	f := newMoveFixture(t)
	// A "volume" that lives inside the folder being moved.
	src := filepath.Join(f.home, "Stuff")
	inner := filepath.Join(src, "Vols")
	if err := os.MkdirAll(filepath.Join(inner, "X"), 0o755); err != nil {
		t.Fatal(err)
	}
	svc := NewMoveService(MoveDeps{
		Home: f.home, VolumesRoot: inner, FS: osFS{}, Copier: f.copier, Bin: f.bin,
		Inspector: fakeInspector{filepath.Join(inner, "X"): {Mount: filepath.Join(inner, "X"), Writable: true, External: true, Free: 1 << 40}},
	})
	f.copier.plans[src] = ports.CopyPlan{Bytes: 10, Files: 1}
	if _, err := svc.Move(context.Background(), []string{src}, filepath.Join(inner, "X"), nil); !errors.Is(err, ErrMoveOverlap) {
		t.Fatalf("err = %v", err)
	}
}

func TestMovePreChecksSpaceAndFileSizeLimit(t *testing.T) {
	f := newMoveFixture(t)
	movie := filepath.Join(f.home, "Movies", "film.mp4")
	f.copier.plans[movie] = ports.CopyPlan{Bytes: 50 << 30, Files: 1, LargestFile: 50 << 30}
	if _, err := f.svc.Move(context.Background(), []string{movie}, f.t7, nil); !errors.Is(err, ErrNotEnoughSpace) {
		t.Fatalf("err = %v, want not enough space (margin)", err)
	}

	fat := filepath.Join(f.vols, "FAT")
	if err := os.Mkdir(fat, 0o755); err != nil {
		t.Fatal(err)
	}
	f.svc.deps.Inspector.(fakeInspector)[fat] = volume.VolumeInfo{Mount: fat, FSType: "msdos", Writable: true, Removable: true, Free: 1 << 40}
	f.copier.plans[movie] = ports.CopyPlan{Bytes: 5 << 30, Files: 1, LargestFile: 5 << 30}
	if _, err := f.svc.Move(context.Background(), []string{movie}, fat, nil); !errors.Is(err, ErrFileTooLarge) {
		t.Fatalf("err = %v, want file too large", err)
	}
	if len(*f.log) != 0 {
		t.Fatalf("pre-check failures must not copy: %v", *f.log)
	}
}

func TestMoveCancelledStopsBeforeTrashing(t *testing.T) {
	f := newMoveFixture(t)
	movie := filepath.Join(f.home, "Movies", "film.mp4")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	f.copier.beforeCopy = cancel
	trip := filepath.Join(f.home, "Movies", "Trip")
	_, err := f.svc.Move(ctx, []string{movie, trip}, f.t7, func(p MoveProgress) {})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
	if !reflect.DeepEqual(*f.log, []string{"copy " + movie}) {
		t.Fatalf("log = %v", *f.log)
	}
}

func TestMoveRejectsASecondMoveWhileOneRuns(t *testing.T) {
	f := newMoveFixture(t)
	f.svc.runMu.Lock()
	defer f.svc.runMu.Unlock()
	if _, err := f.svc.Move(context.Background(), []string{filepath.Join(f.home, "Movies", "film.mp4")}, f.t7, nil); !errors.Is(err, ErrMoveRunning) {
		t.Fatalf("err = %v", err)
	}
}
