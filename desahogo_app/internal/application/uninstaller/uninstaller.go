package uninstaller

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	domapps "github.com/P0ND4/desahogo/desahogo_app/internal/domain/apps"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/cleanup"
)

var (
	// ErrAppsNotListed is returned when apps are measured before being listed.
	ErrAppsNotListed = errors.New("list the installed apps first")
	// ErrUnknownApp is returned for an app path that is not in the last list.
	ErrUnknownApp = errors.New("app not found in the list of installed apps")
	// ErrUnknownLeftover is returned for a path that is not a leftover of the app.
	ErrUnknownLeftover = errors.New("path is not a leftover of this app")
	// ErrAppRunning is returned when the app to remove is open.
	ErrAppRunning = errors.New("the app is running: quit it first")
)

// AppRoot is a folder where apps are installed.
type AppRoot struct {
	Path string
	// Nested also lists apps one folder deeper (e.g. /Applications/Utilities).
	Nested bool
}

// InstalledApp is an app the user can uninstall.
type InstalledApp struct {
	Path     string `json:"path"`
	Name     string `json:"name"`
	BundleID string `json:"bundleId"`
	Version  string `json:"version"`
	// Bytes is the bundle size on disk, or -1 until measured.
	Bytes int64 `json:"bytes"`
	// LastUsedMs is when the app was last opened (Unix ms), or 0 when unknown.
	LastUsedMs int64 `json:"lastUsedMs"`
	Running    bool  `json:"running"`
	// Removable is false when the safety guard does not allow trashing the bundle.
	Removable bool `json:"removable"`
}

// AppLeftover is data an app keeps in the user's Library.
type AppLeftover struct {
	Path  string               `json:"path"`
	Kind  domapps.LeftoverKind `json:"kind"`
	Bytes int64                `json:"bytes"`
	// MatchedBy is MatchName for possible leftovers found only by the app's
	// name, which the UI leaves unselected by default.
	MatchedBy domapps.LeftoverMatch `json:"matchedBy"`
}

// AppDetail is an app with everything uninstalling it can remove.
type AppDetail struct {
	App       InstalledApp  `json:"app"`
	Leftovers []AppLeftover `json:"leftovers"`
	// TotalBytes is the bundle plus every leftover.
	TotalBytes int64 `json:"totalBytes"`
}

// UninstallResult summarizes moving an app and its leftovers to the Trash.
type UninstallResult struct {
	AppMoved   bool                 `json:"appMoved"`
	MovedBytes int64                `json:"movedBytes"`
	MovedItems int                  `json:"movedItems"`
	Failures   []ports.CleanFailure `json:"failures"`
}

// UninstallerDeps groups the collaborators of UninstallerService.
type UninstallerDeps struct {
	Home      string
	Roots     []AppRoot
	FS        ports.FileSystem
	Bundles   ports.BundleReader
	Meter     ports.SizeMeter
	Processes ports.ProcessLister
	// Usage is optional.
	Usage ports.AppUsage
	Bin   ports.TrashBin
	// Finder is optional: it moves apps the user may not move (root-owned)
	// after macOS asks for the administrator password.
	Finder  ports.FinderTrash
	Workers int
}

// UninstallerService lists installed apps, finds their leftovers in the
// user's Library and moves both to the Trash. It never deletes anything.
type UninstallerService struct {
	deps UninstallerDeps

	mu    sync.Mutex
	apps  map[string]listedApp
	order []string
}

type listedApp struct {
	app   InstalledApp
	names []string
}

// NewUninstallerService wires the uninstaller use case.
func NewUninstallerService(d UninstallerDeps) *UninstallerService {
	if d.Workers <= 0 {
		d.Workers = 4
	}
	return &UninstallerService{deps: d}
}

// List finds the apps in the configured roots, without measuring them.
// Apple apps, Desahogo itself, symlinks and bundles without an ID are left out.
func (s *UninstallerService) List(ctx context.Context) ([]InstalledApp, error) {
	paths := s.bundlePaths()
	found := make([]*listedApp, len(paths))
	s.parallel(ctx, len(paths), func(i int) {
		info, err := s.deps.Bundles.ReadBundle(ctx, paths[i])
		if err != nil || !domapps.IsUninstallableBundle(info.ID) {
			return
		}
		stem := strings.TrimSuffix(filepath.Base(paths[i]), filepath.Ext(paths[i]))
		name := firstNonEmpty(stem, info.DisplayName, info.Name) // Finder shows the bundle name
		found[i] = &listedApp{
			app: InstalledApp{
				Path: paths[i], Name: name, BundleID: info.ID, Version: info.Version, Bytes: -1,
				Removable: cleanup.IsSafeToTrash(s.deps.Home, paths[i]),
			},
			names: domapps.AppNames(stem, info.Name),
		}
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	var listed []*listedApp
	for _, a := range found {
		if a != nil {
			listed = append(listed, a)
		}
	}
	execs, _ := s.deps.Processes.Executables(ctx) // unknown: shown as not running; Uninstall re-checks strictly
	var usage map[string]time.Time
	if s.deps.Usage != nil {
		usage = s.deps.Usage.LastUsed(ctx, appPaths(listed))
	}
	s.mu.Lock()
	prev := s.apps
	s.apps = map[string]listedApp{}
	s.order = s.order[:0]
	for _, a := range listed {
		a.app.Running = isRunning(a.app.Path, execs)
		if t, ok := usage[a.app.Path]; ok && !t.IsZero() {
			a.app.LastUsedMs = t.UnixMilli()
		}
		if old, ok := prev[a.app.Path]; ok {
			a.app.Bytes = old.app.Bytes // keep sizes measured before
		}
		s.apps[a.app.Path] = *a
		s.order = append(s.order, a.app.Path)
	}
	out := s.snapshotLocked()
	s.mu.Unlock()
	return out, nil
}

// Measure computes the size of every app from the last List, concurrently.
func (s *UninstallerService) Measure(ctx context.Context) (map[string]int64, error) {
	s.mu.Lock()
	if s.apps == nil {
		s.mu.Unlock()
		return nil, ErrAppsNotListed
	}
	paths := append([]string{}, s.order...)
	s.mu.Unlock()

	sizes := make([]int64, len(paths))
	s.parallel(ctx, len(paths), func(i int) {
		sizes[i], _ = s.deps.Meter.Size(ctx, paths[i]) // unreadable bundles count as 0
	})
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := make(map[string]int64, len(paths))
	s.mu.Lock()
	for i, p := range paths {
		out[p] = sizes[i]
		if a, ok := s.apps[p]; ok {
			a.app.Bytes = sizes[i]
			s.apps[p] = a
		}
	}
	s.mu.Unlock()
	return out, nil
}

// Leftovers lists what the app keeps in ~/Library, with sizes.
func (s *UninstallerService) Leftovers(ctx context.Context, appPath string) (AppDetail, error) {
	a, err := s.lookup(appPath)
	if err != nil {
		return AppDetail{}, err
	}
	if a.app.Bytes < 0 {
		a.app.Bytes, _ = s.deps.Meter.Size(ctx, a.app.Path)
		s.mu.Lock()
		if cur, ok := s.apps[a.app.Path]; ok {
			cur.app.Bytes = a.app.Bytes
			s.apps[a.app.Path] = cur
		}
		s.mu.Unlock()
	}
	if execs, err := s.deps.Processes.Executables(ctx); err == nil {
		a.app.Running = isRunning(a.app.Path, execs)
	}
	leftovers := s.findLeftovers(a)
	d := AppDetail{App: a.app, Leftovers: make([]AppLeftover, 0, len(leftovers)), TotalBytes: max(a.app.Bytes, 0)}
	for _, l := range leftovers {
		if err := ctx.Err(); err != nil {
			return AppDetail{}, err
		}
		l.Bytes, _ = s.deps.Meter.Size(ctx, l.Path)
		d.Leftovers = append(d.Leftovers, l)
		d.TotalBytes += l.Bytes
	}
	sort.SliceStable(d.Leftovers, func(i, j int) bool { return d.Leftovers[i].Bytes > d.Leftovers[j].Bytes })
	return d, nil
}

// Uninstall moves the app bundle and the selected leftovers to the Trash. The
// app must be in the last list and not running, and every leftover must be one
// the service finds for that app right now. When the bundle cannot be moved,
// no leftover is touched.
func (s *UninstallerService) Uninstall(ctx context.Context, appPath string, leftovers []string) (UninstallResult, error) {
	a, err := s.lookup(appPath)
	if err != nil {
		return UninstallResult{}, err
	}
	if !a.app.Removable || !cleanup.IsSafeToTrash(s.deps.Home, a.app.Path) {
		return UninstallResult{}, fmt.Errorf("%w: %s", ports.ErrUnsafePath, a.app.Path)
	}
	allowed := map[string]bool{}
	for _, l := range s.findLeftovers(a) {
		allowed[l.Path] = true
	}
	var chosen []string
	seen := map[string]bool{}
	for _, p := range leftovers {
		if !allowed[p] || !cleanup.IsSafeToTrash(s.deps.Home, p) {
			return UninstallResult{}, fmt.Errorf("%w: %s", ErrUnknownLeftover, p)
		}
		if !seen[p] {
			seen[p] = true
			chosen = append(chosen, p)
		}
	}
	execs, err := s.deps.Processes.Executables(ctx)
	if err != nil {
		return UninstallResult{}, fmt.Errorf("cannot tell whether %s is running: %w", a.app.Name, err)
	}
	if isRunning(a.app.Path, execs) {
		return UninstallResult{}, fmt.Errorf("%w: %s", ErrAppRunning, a.app.Name)
	}

	res := UninstallResult{Failures: []ports.CleanFailure{}}
	appBytes, _ := s.deps.Meter.Size(ctx, a.app.Path)
	if err := s.trashApp(ctx, a.app.Path); err != nil {
		res.Failures = append(res.Failures, ports.CleanFailure{Path: a.app.Path, Reason: err.Error()})
		return res, nil
	}
	res.AppMoved = true
	res.MovedBytes += appBytes
	res.MovedItems++
	s.mu.Lock()
	delete(s.apps, a.app.Path)
	s.mu.Unlock()

	for _, p := range chosen {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		size, _ := s.deps.Meter.Size(ctx, p)
		if err := s.deps.Bin.Trash(p); err != nil {
			res.Failures = append(res.Failures, ports.CleanFailure{Path: p, Reason: err.Error()})
			continue
		}
		res.MovedBytes += size
		res.MovedItems++
	}
	return res, nil
}

// bundlePaths lists the .app folders in the roots (never symlinks), deduplicated.
func (s *UninstallerService) bundlePaths() []string {
	var out []string
	seen := map[string]bool{}
	add := func(p string) {
		if !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	for _, root := range s.deps.Roots {
		entries, err := s.deps.FS.ReadDir(root.Path)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir || e.IsSymlink || strings.HasPrefix(e.Name, ".") {
				continue
			}
			p := filepath.Join(root.Path, e.Name)
			if isAppBundle(e.Name) {
				add(p)
				continue
			}
			if !root.Nested {
				continue
			}
			sub, err := s.deps.FS.ReadDir(p)
			if err != nil {
				continue
			}
			for _, se := range sub {
				if se.IsDir && !se.IsSymlink && isAppBundle(se.Name) {
					add(filepath.Join(p, se.Name))
				}
			}
		}
	}
	return out
}

// findLeftovers matches the direct children of the Library folders against the
// app's bundle ID and names. Only paths inside ~/Library are ever returned.
func (s *UninstallerService) findLeftovers(a listedApp) []AppLeftover {
	lib := filepath.Join(filepath.Clean(s.deps.Home), "Library")
	var out []AppLeftover
	seen := map[string]bool{}
	for _, rule := range domapps.LeftoverRules() {
		dir := filepath.Join(lib, rule.Dir)
		entries, err := s.deps.FS.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsSymlink {
				continue
			}
			how, ok := rule.Match(e.Name, a.app.BundleID, a.names)
			if !ok {
				continue
			}
			p := filepath.Join(dir, e.Name)
			if seen[p] || !strings.HasPrefix(p, lib+"/") || !cleanup.IsSafeToTrash(s.deps.Home, p) {
				continue
			}
			seen[p] = true
			out = append(out, AppLeftover{Path: p, Kind: rule.Kind, MatchedBy: how})
		}
	}
	return out
}

func (s *UninstallerService) lookup(appPath string) (listedApp, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, ok := s.apps[appPath]
	if !ok {
		return listedApp{}, fmt.Errorf("%w: %s", ErrUnknownApp, appPath)
	}
	return a, nil
}

func (s *UninstallerService) snapshotLocked() []InstalledApp {
	out := make([]InstalledApp, 0, len(s.order))
	for _, p := range s.order {
		out = append(out, s.apps[p].app)
	}
	sort.SliceStable(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// parallel runs fn(0..n-1) on the configured number of workers.
func (s *UninstallerService) parallel(ctx context.Context, n int, fn func(i int)) {
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < min(s.deps.Workers, max(n, 1)); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if ctx.Err() == nil {
					fn(i)
				}
			}
		}()
	}
	for i := 0; i < n; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
}

func appPaths(apps []*listedApp) []string {
	out := make([]string, 0, len(apps))
	for _, a := range apps {
		out = append(out, a.app.Path)
	}
	return out
}

// isRunning reports whether any executable lives inside the app bundle.
func isRunning(appPath string, execs []string) bool {
	prefix := strings.TrimSuffix(appPath, "/") + "/"
	for _, e := range execs {
		if strings.HasPrefix(e, prefix) {
			return true
		}
	}
	return false
}

func isAppBundle(name string) bool { return strings.EqualFold(filepath.Ext(name), ".app") }

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v = strings.TrimSpace(v); v != "" {
			return v
		}
	}
	return ""
}

// trashApp moves the app bundle to the Trash. Apps the user may not move
// (installed by a .pkg, owned by root) are refused by the Trash API; those
// are handed to Finder, which asks for the administrator password like it
// does when you drag the app to the Trash. Only permission errors fall back.
func (s *UninstallerService) trashApp(ctx context.Context, path string) error {
	err := s.deps.Bin.Trash(path)
	if err == nil || s.deps.Finder == nil || !isPermissionError(err) {
		return err
	}
	return s.deps.Finder.TrashWithFinder(ctx, path)
}

func isPermissionError(err error) bool {
	if errors.Is(err, os.ErrPermission) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "permission") || strings.Contains(msg, "not permitted")
}
