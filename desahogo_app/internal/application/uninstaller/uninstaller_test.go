package uninstaller_test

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

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/uninstaller"
	domapps "github.com/P0ND4/desahogo/desahogo_app/internal/domain/apps"
)

// Every uninstaller test runs against a temporary fake home whose
// Applications folder stands in for /Applications. Nothing real is touched.

type uninstFS struct{}

func (uninstFS) ReadDir(path string) ([]ports.DirEntry, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	out := make([]ports.DirEntry, 0, len(entries))
	for _, e := range entries {
		out = append(out, ports.DirEntry{Name: e.Name(), IsDir: e.IsDir(), IsSymlink: e.Type()&os.ModeSymlink != 0})
	}
	return out, nil
}

func (uninstFS) Stat(path string) (ports.FileMeta, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return ports.FileMeta{}, err
	}
	return ports.FileMeta{IsDir: info.IsDir(), Size: info.Size(), Modified: info.ModTime()}, nil
}

// fakeBundles reads the bundle ID, name and version from a tiny "id|name|version" Info file.
type fakeBundles struct{}

func (fakeBundles) ReadBundle(_ context.Context, appPath string) (ports.BundleInfo, error) {
	b, err := os.ReadFile(filepath.Join(appPath, "Contents", "Info"))
	if err != nil {
		return ports.BundleInfo{}, err
	}
	parts := strings.Split(string(b), "|")
	return ports.BundleInfo{ID: parts[0], Name: parts[1], Version: parts[2]}, nil
}

type fakeProcesses struct {
	mu    sync.Mutex
	execs []string
	err   error
}

func (p *fakeProcesses) Executables(context.Context) ([]string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]string{}, p.execs...), p.err
}

type fakeUsage map[string]time.Time

func (u fakeUsage) LastUsed(_ context.Context, paths []string) map[string]time.Time {
	out := map[string]time.Time{}
	for _, p := range paths {
		if t, ok := u[p]; ok {
			out[p] = t
		}
	}
	return out
}

type uninstBin struct {
	mu    sync.Mutex
	moved []string
	fail  map[string]error
}

func (b *uninstBin) Trash(path string) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.fail[path]; err != nil {
		return err
	}
	b.moved = append(b.moved, path)
	return os.RemoveAll(path) // the fake Trash lives in a temp dir
}

func (b *uninstBin) Empty() error { return errors.New("must never be called") }

type uninstFixture struct {
	home, apps string
	procs      *fakeProcesses
	bin        *uninstBin
	finder     *fakeFinder
	svc        *uninstaller.UninstallerService
}

func makeApp(t *testing.T, root, file, id, name, version string, size int) string {
	t.Helper()
	p := filepath.Join(root, file)
	writeFile(t, filepath.Join(p, "Contents", "MacOS", "bin"), size)
	if err := os.WriteFile(filepath.Join(p, "Contents", "Info"), []byte(id+"|"+name+"|"+version), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func newUninstFixture(t *testing.T) *uninstFixture {
	t.Helper()
	home := t.TempDir()
	apps := filepath.Join(home, "Applications")
	f := &uninstFixture{home: home, apps: apps, procs: &fakeProcesses{}, bin: &uninstBin{fail: map[string]error{}}, finder: &fakeFinder{}}
	f.svc = uninstaller.NewUninstallerService(uninstaller.UninstallerDeps{
		Home:      home,
		Roots:     []uninstaller.AppRoot{{Path: apps, Nested: true}, {Path: filepath.Join(home, "Missing")}},
		FS:        uninstFS{},
		Bundles:   fakeBundles{},
		Meter:     sizeByWalk{},
		Processes: f.procs,
		Usage:     fakeUsage{filepath.Join(apps, "Bar.app"): time.UnixMilli(1_700_000_000_000)},
		Bin:       f.bin,
		Finder:    f.finder,
		Workers:   2,
	})
	return f
}

func names(apps []uninstaller.InstalledApp) []string {
	out := []string{}
	for _, a := range apps {
		out = append(out, a.Name)
	}
	return out
}

func TestListAppsExcludesAppleSelfSymlinksAndNonApps(t *testing.T) {
	f := newUninstFixture(t)
	bar := makeApp(t, f.apps, "Bar.app", "com.foo.Bar", "Bar", "2.1", 10)
	makeApp(t, f.apps, "Safari.app", "com.apple.Safari", "Safari", "18", 10)
	makeApp(t, f.apps, "Desahogo.app", domapps.SelfBundleID, "Desahogo", "0.3", 10)
	makeApp(t, f.apps, "NoID.app", "", "NoID", "1", 10)
	makeApp(t, filepath.Join(f.apps, "Tools"), "Zed Tool.app", "dev.zed.Tool", "Zed Tool", "1.0", 10)
	makeApp(t, filepath.Join(f.apps, "Utilities"), "Console.app", "com.apple.Console", "Console", "1", 10)
	makeApp(t, filepath.Join(f.apps, "Tools", "Deeper"), "Deep.app", "dev.deep.App", "Deep", "1", 10)
	if err := os.Symlink(bar, filepath.Join(f.apps, "Linked.app")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(f.apps, "readme.txt"), 1)

	apps, err := f.svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(names(apps), ","); got != "Bar,Zed Tool" {
		t.Fatalf("apps = %s", got)
	}
	a := apps[0]
	if a.BundleID != "com.foo.Bar" || a.Version != "2.1" || a.Path != bar || a.Bytes != -1 {
		t.Fatalf("app = %+v", a)
	}
	if a.LastUsedMs != 1_700_000_000_000 || !a.Removable {
		t.Fatalf("app = %+v", a)
	}
	if apps[1].LastUsedMs != 0 {
		t.Fatalf("unknown last use must be 0: %+v", apps[1])
	}
}

func TestListAppsFlagsRunningApps(t *testing.T) {
	f := newUninstFixture(t)
	bar := makeApp(t, f.apps, "Bar.app", "com.foo.Bar", "Bar", "1", 1)
	makeApp(t, f.apps, "Bar Pro.app", "com.foo.BarPro", "Bar Pro", "1", 1)
	f.procs.execs = []string{bar + "/Contents/MacOS/Bar"}
	apps, err := f.svc.List(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range apps {
		if a.Running != (a.Path == bar) {
			t.Fatalf("%s running = %v", a.Name, a.Running)
		}
	}
}

func TestMeasureAppsReportsSizesOfTheLastList(t *testing.T) {
	f := newUninstFixture(t)
	bar := makeApp(t, f.apps, "Bar.app", "com.foo.Bar", "Bar", "1", 4000)
	if _, err := f.svc.Measure(context.Background()); !errors.Is(err, uninstaller.ErrAppsNotListed) {
		t.Fatalf("measure before list: %v", err)
	}
	if _, err := f.svc.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	sizes, err := f.svc.Measure(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if sizes[bar] < 4000 {
		t.Fatalf("sizes = %v", sizes)
	}
}

// leftoverHome creates leftovers of com.foo.Bar plus look-alikes that must never match.
// It returns the leftover paths the uninstaller must find, sorted.
func leftoverHome(t *testing.T, home string) (want []string) {
	t.Helper()
	lib := filepath.Join(home, "Library")
	// leftover -> a file inside it (or "" when the leftover is a file).
	mine := map[string]string{
		"Application Support/Bar":                        "data.db",
		"Application Support/com.foo.Bar":                "state",
		"Caches/com.foo.Bar":                             "blob",
		"Preferences/com.foo.Bar.plist":                  "",
		"Preferences/ByHost/com.foo.Bar.0A1B2C3D.plist":  "",
		"Containers/com.foo.Bar":                         "Data/x",
		"Group Containers/ABCDE12345.com.foo.Bar":        "y",
		"Saved Application State/com.foo.Bar.savedState": "window",
		"HTTPStorages/com.foo.Bar":                       "z",
		"WebKit/com.foo.Bar":                             "w",
		"Cookies/com.foo.Bar.binarycookies":              "",
		"Logs/Bar":                                       "log.txt",
		"LaunchAgents/com.foo.Bar.updater.plist":         "",
	}
	others := []string{
		"Application Support/Bar Helper/x",
		"Application Support/com.foo.BarBaz/x",
		"Caches/com.foo.BarBaz/x",
		"Preferences/com.foo.BarBaz.plist",
		"Containers/com.foo.BarBaz/x",
		"Group Containers/ABCDE12345.com.foo.BarBaz/x",
		"LaunchAgents/com.foo.BarBaz.plist",
		"Keychains/com.foo.Bar/secret",
	}
	for leftover, inner := range mine {
		writeFile(t, filepath.Join(lib, leftover, inner), 100)
		want = append(want, filepath.Join(lib, leftover))
	}
	for _, p := range others {
		writeFile(t, filepath.Join(lib, p), 100)
	}
	sort.Strings(want)
	return want
}

func leftoverPaths(d uninstaller.AppDetail) []string {
	out := []string{}
	for _, l := range d.Leftovers {
		out = append(out, l.Path)
	}
	sort.Strings(out)
	return out
}

func TestLeftoversMatchExactlyAndStayInsideHomeLibrary(t *testing.T) {
	f := newUninstFixture(t)
	bar := makeApp(t, f.apps, "Bar.app", "com.foo.Bar", "Bar", "1", 500)
	want := leftoverHome(t, f.home)
	if _, err := f.svc.Leftovers(context.Background(), bar); !errors.Is(err, uninstaller.ErrUnknownApp) {
		t.Fatalf("leftovers before list: %v", err)
	}
	if _, err := f.svc.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	d, err := f.svc.Leftovers(context.Background(), bar)
	if err != nil {
		t.Fatal(err)
	}
	got := leftoverPaths(d)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("leftovers:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	lib := filepath.Join(f.home, "Library") + "/"
	var sum int64
	for _, l := range d.Leftovers {
		if !strings.HasPrefix(l.Path, lib) || l.Bytes <= 0 || l.Kind == "" {
			t.Fatalf("bad leftover %+v", l)
		}
		sum += l.Bytes
	}
	if d.App.Bytes < 500 || d.TotalBytes != sum+d.App.Bytes {
		t.Fatalf("app bytes %d, total %d, leftovers %d", d.App.Bytes, d.TotalBytes, sum)
	}
}

func TestLeftoversByNameNeverMatchLongerNames(t *testing.T) {
	f := newUninstFixture(t)
	notes := makeApp(t, f.apps, "Notes.app", "com.acme.Notes", "Notes", "1", 1)
	writeFile(t, filepath.Join(f.home, "Library", "Application Support", "Notes Helper", "x"), 10)
	writeFile(t, filepath.Join(f.home, "Library", "Logs", "MyNotes", "x"), 10)
	if _, err := f.svc.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	d, err := f.svc.Leftovers(context.Background(), notes)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Leftovers) != 0 {
		t.Fatalf("leftovers = %v", leftoverPaths(d))
	}
}

func TestUninstallMovesTheAppAndSelectedLeftoversToTheTrash(t *testing.T) {
	f := newUninstFixture(t)
	bar := makeApp(t, f.apps, "Bar.app", "com.foo.Bar", "Bar", "1", 500)
	want := leftoverHome(t, f.home)
	if _, err := f.svc.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	chosen := want[:3]
	res, err := f.svc.Uninstall(context.Background(), bar, chosen)
	if err != nil {
		t.Fatal(err)
	}
	if !res.AppMoved || res.MovedItems != 4 || len(res.Failures) != 0 || res.MovedBytes < 500 {
		t.Fatalf("result = %+v", res)
	}
	moved := strings.Join(f.bin.moved, "\n")
	if moved != strings.Join(append([]string{bar}, chosen...), "\n") {
		t.Fatalf("moved:\n%s", moved)
	}
	for _, p := range want[3:] {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("unselected leftover was touched: %s", p)
		}
	}
	apps, _ := f.svc.List(context.Background())
	if len(apps) != 0 {
		t.Fatalf("app still listed: %v", names(apps))
	}
}

func TestUninstallRefusesUnknownPathsAndRunningApps(t *testing.T) {
	f := newUninstFixture(t)
	bar := makeApp(t, f.apps, "Bar.app", "com.foo.Bar", "Bar", "1", 5)
	leftoverHome(t, f.home)
	other := filepath.Join(f.home, "Library", "Application Support", "com.foo.BarBaz")
	ctx := context.Background()
	if _, err := f.svc.Uninstall(ctx, bar, nil); !errors.Is(err, uninstaller.ErrUnknownApp) {
		t.Fatalf("before list: %v", err)
	}
	if _, err := f.svc.List(ctx); err != nil {
		t.Fatal(err)
	}
	cases := map[string]struct {
		app       string
		leftovers []string
		want      error
	}{
		"unknown app":         {filepath.Join(f.apps, "Other.app"), nil, uninstaller.ErrUnknownApp},
		"unclean app path":    {bar + "/", nil, uninstaller.ErrUnknownApp},
		"foreign leftover":    {bar, []string{other}, uninstaller.ErrUnknownLeftover},
		"leftover outside":    {bar, []string{"/Library/Caches/com.foo.Bar"}, uninstaller.ErrUnknownLeftover},
		"protected leftover":  {bar, []string{filepath.Join(f.home, "Library", "Caches")}, uninstaller.ErrUnknownLeftover},
		"relative leftover":   {bar, []string{"Library/Caches/com.foo.Bar"}, uninstaller.ErrUnknownLeftover},
		"app as its leftover": {bar, []string{bar}, uninstaller.ErrUnknownLeftover},
	}
	for name, c := range cases {
		if _, err := f.svc.Uninstall(ctx, c.app, c.leftovers); !errors.Is(err, c.want) {
			t.Errorf("%s: err = %v, want %v", name, err, c.want)
		}
	}
	f.procs.execs = []string{bar + "/Contents/MacOS/Bar"}
	if _, err := f.svc.Uninstall(ctx, bar, nil); !errors.Is(err, uninstaller.ErrAppRunning) {
		t.Fatalf("running: %v", err)
	}
	f.procs.execs = nil
	f.procs.err = errors.New("ps failed")
	if _, err := f.svc.Uninstall(ctx, bar, nil); err == nil {
		t.Fatal("an unknown running state must refuse")
	}
	if len(f.bin.moved) != 0 {
		t.Fatalf("nothing may move: %v", f.bin.moved)
	}
}

func TestUninstallEnforcesTheTrashGuard(t *testing.T) {
	// The app root is outside the home and is not /Applications, so the guard refuses it.
	home := t.TempDir()
	root := t.TempDir()
	app := makeApp(t, root, "Bar.app", "com.foo.Bar", "Bar", "1", 5)
	bin := &uninstBin{}
	svc := uninstaller.NewUninstallerService(uninstaller.UninstallerDeps{
		Home: home, Roots: []uninstaller.AppRoot{{Path: root}}, FS: uninstFS{}, Bundles: fakeBundles{},
		Meter: sizeByWalk{}, Processes: &fakeProcesses{}, Bin: bin,
	})
	apps, err := svc.List(context.Background())
	if err != nil || len(apps) != 1 || apps[0].Removable {
		t.Fatalf("apps = %+v, %v", apps, err)
	}
	if _, err := svc.Uninstall(context.Background(), app, nil); !errors.Is(err, ports.ErrUnsafePath) {
		t.Fatalf("err = %v", err)
	}
	if len(bin.moved) != 0 {
		t.Fatalf("moved %v", bin.moved)
	}
}

func TestUninstallReportsPartialFailures(t *testing.T) {
	f := newUninstFixture(t)
	bar := makeApp(t, f.apps, "Bar.app", "com.foo.Bar", "Bar", "1", 5)
	want := leftoverHome(t, f.home)
	if _, err := f.svc.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.bin.fail[want[0]] = errors.New("in use")
	res, err := f.svc.Uninstall(context.Background(), bar, want[:2])
	if err != nil {
		t.Fatal(err)
	}
	if !res.AppMoved || res.MovedItems != 2 || len(res.Failures) != 1 || res.Failures[0].Path != want[0] {
		t.Fatalf("result = %+v", res)
	}
}

func TestUninstallKeepsLeftoversWhenTheAppCannotMove(t *testing.T) {
	f := newUninstFixture(t)
	bar := makeApp(t, f.apps, "Bar.app", "com.foo.Bar", "Bar", "1", 5)
	want := leftoverHome(t, f.home)
	if _, err := f.svc.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	f.bin.fail[bar] = errors.New("permission denied")
	f.finder.err = errors.New("permission denied") // Finder could not move it either
	res, err := f.svc.Uninstall(context.Background(), bar, want)
	if err != nil {
		t.Fatal(err)
	}
	if res.AppMoved || res.MovedItems != 0 || len(res.Failures) != 1 || res.Failures[0].Reason != "permission denied" {
		t.Fatalf("result = %+v", res)
	}
	if len(f.bin.moved) != 0 {
		t.Fatalf("leftovers moved without the app: %v", f.bin.moved)
	}
}

func TestLeftoversSayWhetherTheyMatchedByBundleIDOrName(t *testing.T) {
	f := newUninstFixture(t)
	code := makeApp(t, f.apps, "Visual Studio Code.app", "com.microsoft.VSCode", "Code", "1", 1)
	lib := filepath.Join(f.home, "Library")
	writeFile(t, filepath.Join(lib, "Application Support", "Code", "x"), 10)
	writeFile(t, filepath.Join(lib, "Caches", "com.microsoft.VSCode", "x"), 10)
	writeFile(t, filepath.Join(lib, "Preferences", "com.microsoft.VSCode.plist"), 10)
	writeFile(t, filepath.Join(lib, "Logs", "Visual Studio Code", "x"), 10)
	if _, err := f.svc.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	d, err := f.svc.Leftovers(context.Background(), code)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]domapps.LeftoverMatch{}
	for _, l := range d.Leftovers {
		got[strings.TrimPrefix(l.Path, lib+"/")] = l.MatchedBy
	}
	want := map[string]domapps.LeftoverMatch{
		"Application Support/Code":               domapps.MatchName,
		"Caches/com.microsoft.VSCode":            domapps.MatchBundleID,
		"Preferences/com.microsoft.VSCode.plist": domapps.MatchBundleID,
		"Logs/Visual Studio Code":                domapps.MatchName,
	}
	if len(got) != len(want) {
		t.Fatalf("leftovers = %v", got)
	}
	for p, m := range want {
		if got[p] != m {
			t.Errorf("%s matchedBy = %q, want %q", p, got[p], m)
		}
	}
	// Name matches stay removable when the user picks them.
	res, err := f.svc.Uninstall(context.Background(), code, []string{filepath.Join(lib, "Application Support", "Code")})
	if err != nil || !res.AppMoved || res.MovedItems != 2 {
		t.Fatalf("uninstall = %+v, %v", res, err)
	}
}

// fakeFinder records the apps it was asked to move with Finder's password prompt.
type fakeFinder struct {
	asked []string
	err   error
}

func (f *fakeFinder) TrashWithFinder(_ context.Context, path string) error {
	f.asked = append(f.asked, path)
	return f.err
}

// Apps installed by a .pkg belong to root: the plain Trash API is refused, so
// Finder (which asks for the administrator password) moves them instead.
func TestUninstallAsksFinderForAppsTheUserMayNotMove(t *testing.T) {
	f := newUninstFixture(t)
	bar := makeApp(t, f.apps, "Bar.app", "com.foo.Bar", "Bar", "1", 500)
	want := leftoverHome(t, f.home)
	f.bin.fail[bar] = errors.New("\u201cBar\u201d couldn\u2019t be moved to the trash because you don\u2019t have permission to access it.")
	if _, err := f.svc.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	res, err := f.svc.Uninstall(context.Background(), bar, want[:1])
	if err != nil {
		t.Fatal(err)
	}
	if len(f.finder.asked) != 1 || f.finder.asked[0] != bar {
		t.Fatalf("finder asked = %v, want exactly the app", f.finder.asked)
	}
	if !res.AppMoved || len(res.Failures) != 0 || res.MovedItems != 2 {
		t.Fatalf("result = %+v", res)
	}
}

func TestUninstallDoesNotAskFinderForOtherErrors(t *testing.T) {
	f := newUninstFixture(t)
	bar := makeApp(t, f.apps, "Bar.app", "com.foo.Bar", "Bar", "1", 500)
	f.bin.fail[bar] = errors.New("the volume is read-only")
	if _, err := f.svc.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	res, _ := f.svc.Uninstall(context.Background(), bar, nil)
	if len(f.finder.asked) != 0 || res.AppMoved || len(res.Failures) != 1 {
		t.Fatalf("asked=%v result=%+v", f.finder.asked, res)
	}
}

func TestUninstallKeepsLeftoversWhenTheUserCancelsFinder(t *testing.T) {
	f := newUninstFixture(t)
	bar := makeApp(t, f.apps, "Bar.app", "com.foo.Bar", "Bar", "1", 500)
	want := leftoverHome(t, f.home)
	f.bin.fail[bar] = errors.New("you don't have permission to access it")
	f.finder.err = errors.New("User canceled.")
	if _, err := f.svc.List(context.Background()); err != nil {
		t.Fatal(err)
	}
	res, _ := f.svc.Uninstall(context.Background(), bar, want[:2])
	if res.AppMoved || len(res.Failures) != 1 || res.Failures[0].Reason != "User canceled." {
		t.Fatalf("result = %+v", res)
	}
	if len(f.bin.moved) != 0 {
		t.Fatalf("leftovers must stay when the app was not moved: %v", f.bin.moved)
	}
}
