// Package desktop exposes Desahogo's use cases to the Wails frontend.
package desktop

import (
	"context"
	"errors"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/autoclean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/clean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/duplicates"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/monitor"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/move"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/recommendations"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/scan"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/uninstaller"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/category"
)

// Event names emitted to the frontend.
const (
	EventScanProgress = "scan:progress"
	EventScanDone     = "scan:done"
	EventScanError    = "scan:error"
)

// ErrScanRunning is returned when a scan is requested while one is running.
var ErrScanRunning = errors.New("a scan is already running")

// Overview is the data the dashboard needs before scanning.
type Overview struct {
	DiskTotal         int64               `json:"diskTotal"`
	DiskFree          int64               `json:"diskFree"`
	HasFullDiskAccess bool                `json:"hasFullDiskAccess"`
	Home              string              `json:"home"`
	Categories        []category.Category `json:"categories"`
}

// Deps groups the collaborators of App.
type Deps struct {
	Home            string
	Roots           []string
	Scan            *scan.ScanService
	Clean           *clean.QuickCleanService
	Recommendations *recommendations.RecommendationsService
	Duplicates      *duplicates.DuplicatesService
	Uninstaller     *uninstaller.UninstallerService
	// SpaceMap holds the folder size index of the last full scan. Optional.
	SpaceMap *scan.SpaceMapService
	// History records scan snapshots and free space over time. Optional.
	History     *scan.HistoryService
	Disk        ports.DiskStats
	Permissions ports.Permissions
	Reveal      func(path string) error
	// EnableFullScreen makes the window full-screen capable once it exists. Optional.
	EnableFullScreen func()
	// Emit sends an event to the frontend. Optional: defaults to the Wails runtime.
	Emit func(name string, data ...interface{})
	// Monitor drives the menu bar item, low-space alerts and settings. Optional.
	Monitor *monitor.MonitorService
	// SetHideOnClose makes closing the window hide the app instead of quitting. Optional.
	SetHideOnClose func(hide bool)
	// AutoClean runs the scheduled Trash-only cleanup. Optional.
	AutoClean *autoclean.AutoCleanService
	// Move copies large items to an external drive, verified. Optional.
	Move *move.MoveService
	// Guard keeps manual scans and cleanups apart from the automatic cleanup,
	// and cleanups apart from other Desahogo processes. Optional.
	Guard *autoclean.ActivityGuard
	// LoginItem opens Desahogo hidden in the menu bar at login. Optional.
	LoginItem ports.LoginItem
	// Foreground restores the Dock icon before the window is shown, and
	// Background hides the app to the menu bar without a Dock icon. Optional.
	Foreground func()
	Background func()
	// StartInBackground hides the app to the menu bar once the UI is ready
	// (launched at login, see StartsInBackground).
	StartInBackground bool
	// ShowWindow and Quit default to the Wails runtime; tests replace them.
	ShowWindow func()
	Quit       func()
	// OpenURL opens a system URL (System Settings panes). Optional.
	OpenURL func(url string) error
}

// App is bound to the frontend; each exported method becomes a JS function.
type App struct {
	ctx  context.Context
	deps Deps

	mu       sync.Mutex
	cancel   context.CancelFunc
	scanDone func()

	dupMu     sync.Mutex
	dupCancel context.CancelFunc

	moveMu     sync.Mutex
	moveCancel context.CancelFunc
}

// New creates the bound application.
func New(d Deps) *App { return &App{deps: d} }

// Startup stores the Wails context and starts the free space monitor.
// Wired to options.App.OnStartup.
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	if a.deps.Monitor != nil {
		s := a.deps.Monitor.Settings()
		a.applyWindowSettings(s)
		a.syncLoginItem(s.OpenAtLogin)
		go a.deps.Monitor.Run(ctx)
	}
}

// DomReady runs once the window and UI exist. Wired to options.App.OnDomReady.
func (a *App) DomReady(context.Context) {
	if a.deps.EnableFullScreen != nil {
		a.deps.EnableFullScreen()
	}
	if a.deps.StartInBackground && a.deps.Background != nil {
		a.deps.Background()
	}
}

// GetOverview returns disk capacity and permission status.
func (a *App) GetOverview() (Overview, error) {
	total, free, err := a.deps.Disk.Usage("/")
	if err != nil {
		return Overview{}, err
	}
	return Overview{
		DiskTotal:         total,
		DiskFree:          free,
		HasFullDiskAccess: a.deps.Permissions.HasFullDiskAccess(),
		Home:              a.deps.Home,
		Categories:        category.AllCategories(),
	}, nil
}

// StartScan scans the whole disk in the background, emitting progress events.
func (a *App) StartScan() error {
	a.mu.Lock()
	if a.cancel != nil {
		a.mu.Unlock()
		return ErrScanRunning
	}
	end, err := a.deps.Guard.BeginManual()
	if err != nil {
		a.mu.Unlock()
		return err
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.cancel, a.scanDone = cancel, end
	a.mu.Unlock()

	go func() {
		defer a.finishScan()
		res, err := a.deps.Scan.Scan(ctx, a.deps.Roots, func(p scan.ScanProgress) {
			runtime.EventsEmit(a.ctx, EventScanProgress, p)
		})
		if err != nil {
			runtime.EventsEmit(a.ctx, EventScanError, err.Error())
			return
		}
		runtime.EventsEmit(a.ctx, EventScanDone, res)
	}()
	return nil
}

// CancelScan stops the running scan, if any.
func (a *App) CancelScan() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
	}
}

func (a *App) finishScan() {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	if a.scanDone != nil {
		a.scanDone()
		a.scanDone = nil
	}
}

// PreviewQuickClean measures what quick clean would move to the Trash.
func (a *App) PreviewQuickClean() (clean.CleanPreview, error) {
	return a.deps.Clean.Preview(a.ctx)
}

// RunQuickClean moves the selected targets' contents to the Trash.
func (a *App) RunQuickClean(targetIDs []string) (clean.CleanResult, error) {
	end, err := a.deps.Guard.BeginDestructive()
	if err != nil {
		return clean.CleanResult{}, err
	}
	defer end()
	defer a.refreshStatus()
	return a.deps.Clean.Run(a.ctx, targetIDs)
}

// MoveToTrash moves one item chosen by the user to the Trash.
func (a *App) MoveToTrash(path string) error {
	end, err := a.deps.Guard.BeginDestructive()
	if err != nil {
		return err
	}
	defer end()
	if err := a.deps.Clean.MoveToTrash(path); err != nil {
		return err
	}
	a.forgetInSpaceMap(path)
	a.refreshStatus()
	return nil
}

// EmptyTrash permanently deletes the Trash contents. Like every cleanup it is
// refused while the automatic cleanup runs.
func (a *App) EmptyTrash() error {
	end, err := a.deps.Guard.BeginDestructive()
	if err != nil {
		return err
	}
	defer end()
	defer a.refreshStatus()
	return a.deps.Clean.EmptyTrash()
}

// RevealInFinder shows a path in Finder.
func (a *App) RevealInFinder(path string) error { return a.deps.Reveal(path) }

// OpenFullDiskAccessSettings opens the macOS privacy pane.
func (a *App) OpenFullDiskAccessSettings() error {
	return a.deps.Permissions.OpenFullDiskAccessSettings()
}
