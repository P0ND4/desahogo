package main

import (
	"context"
	"embed"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/appinfo"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/autocleanlog"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/execrun"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/filecopy"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/filehash"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/fswalk"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/historyfile"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/loginitem"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/macos"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/oplock"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/settingsfile"
	"github.com/P0ND4/desahogo/desahogo_app/internal/interfaces/desktop"
)

//go:embed all:frontend/dist
var assets embed.FS

// topItems is how many items each category and the largest-files list keep.
const topItems = 25

// spaceMapChildren is how many tiles the space map shows per folder at most.
const spaceMapChildren = 80

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}

	walker := fswalk.New(runtime.NumCPU()*4, fswalk.DefaultSkips)
	bin := macos.TrashBin{}
	meter := fswalk.Meter{Walker: walker}
	// Large old files never look inside ~/Library or the Trash.
	homeWalker := fswalk.New(runtime.NumCPU()*2, append(append([]string{}, fswalk.DefaultSkips...),
		filepath.Join(home, "Library"), filepath.Join(home, ".Trash")))
	runner := execrun.Runner{Dirs: execrun.SearchPath(home)}
	recommendations := application.NewRecommendationsService(application.RecommendationsDeps{
		Home:       home,
		Runner:     runner,
		Admin:      macos.AdminRunner{},
		FS:         macos.LocalFS{},
		Files:      macos.LocalFS{},
		Meter:      meter,
		LargeFiles: homeWalker,
		Purgeable:  macos.Purgeable{},
		Bin:        bin,
		Processes:  appinfo.Processes{Runner: runner},
		Now:        time.Now,
	})
	duplicates := application.NewDuplicatesService(application.DuplicatesDeps{
		Home:    home,
		Lister:  fswalk.NewLister(runtime.NumCPU() * 2),
		Hasher:  filehash.Hasher{},
		Clones:  macos.Clones{},
		FS:      macos.LocalFS{},
		Bin:     bin,
		Workers: 4,
	})
	classifier := domain.NewClassifier(home)
	spaceMap := application.NewSpaceMapService(classifier, spaceMapChildren)
	uninstaller := application.NewUninstallerService(application.UninstallerDeps{
		Home: home,
		Roots: []application.AppRoot{
			{Path: "/Applications", Nested: true},
			{Path: filepath.Join(home, "Applications")},
		},
		FS:        macos.LocalFS{},
		Bundles:   appinfo.BundleReader{Runner: runner},
		Meter:     meter,
		Processes: appinfo.Processes{Runner: runner},
		Usage:     appinfo.Spotlight{Runner: runner},
		Bin:       bin,
		Workers:   4,
	})
	history := application.NewHistoryService(application.HistoryDeps{
		Store:    historyfile.Store{Dir: historyfile.DefaultDir(home)},
		Disk:     macos.DiskStats{},
		DiskPath: "/",
		Home:     home,
		Now:      time.Now,
	})
	move := application.NewMoveService(application.MoveDeps{
		Home:      home,
		FS:        macos.LocalFS{},
		Inspector: macos.Volumes{Runner: runner},
		Copier:    filecopy.Copier{Hasher: filehash.Hasher{}},
		Bin:       bin,
	})
	clean := application.NewQuickCleanService(home, bin, meter)
	// Notifications are posted by Desahogo itself; osascript (attributed to
	// Script Editor, often not allowed to notify) is only a fallback.
	notifier := desktop.NewNativeNotifier(desktop.WailsNotifications{}, macos.Notifier{Runner: runner})
	// The same lock as the command line: the two never clean at once.
	guard := &application.ActivityGuard{Process: oplock.Lock{Path: oplock.DefaultPath(home)}}
	// The automatic cleanup reads its settings and language from the monitor,
	// which ticks it; it only ever moves allowed sources to the Trash.
	var monitor *application.MonitorService
	autoClean := application.NewAutoCleanService(application.AutoCleanDeps{
		Settings: func() domain.AutoCleanSettings { return monitor.Settings().AutoClean },
		Store:    autocleanlog.Store{Path: autocleanlog.DefaultPath(home)},
		Quick:    clean,
		Recs:     recommendations,
		Guard:    guard,
		Notifier: notifier,
		Language: func() string { return monitor.Language() },
		Refresh:  func() { monitor.Refresh() },
		Now:      time.Now,
	})
	monitor = application.NewMonitorService(application.MonitorDeps{
		Disk:         macos.DiskStats{},
		Path:         "/",
		Notifier:     notifier,
		Presenter:    macos.StatusItem{},
		Store:        settingsfile.Store{Path: settingsfile.DefaultPath(home)},
		RefreshEvery: time.Minute,
		CheckEvery:   5 * time.Minute,
		Sampler:      history,
		AutoClean:    autoClean,
	})
	// Launched at login, Desahogo starts hidden in the menu bar.
	background := desktop.StartsInBackground(os.Args[1:], monitor.Settings())
	app := desktop.New(desktop.Deps{
		Home:             home,
		Roots:            []string{"/"},
		Scan:             application.NewScanService(walker, classifier, topItems, time.Now).WithSpaceMap(spaceMap).WithHistory(history),
		SpaceMap:         spaceMap,
		History:          history,
		Clean:            clean,
		AutoClean:        autoClean,
		Guard:            guard,
		Recommendations:  recommendations,
		Duplicates:       duplicates,
		Uninstaller:      uninstaller,
		Move:             move,
		Disk:             macos.DiskStats{},
		Permissions:      macos.Permissions{Home: home},
		Reveal:           macos.RevealInFinder,
		OpenURL:          macos.OpenURL,
		EnableFullScreen: macos.EnableNativeFullScreen,
		Monitor:          monitor,
		SetHideOnClose:   macos.SetHideOnClose,
		LoginItem: loginitem.Agent{
			Dir:     loginitem.DefaultDir(home),
			Program: loginitem.ExecutablePath,
		},
		Foreground:        macos.MoveToForeground,
		Background:        macos.MoveToBackground,
		StartInBackground: background,
	})
	macos.SetStatusActionHandler(desktop.StatusActionHandler(app))

	err = wails.Run(&options.App{
		Title:     "Desahogo",
		Width:     1180,
		Height:    780,
		MinWidth:  960,
		MinHeight: 640,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 19, G: 19, B: 20, A: 255},
		OnStartup: func(ctx context.Context) {
			app.Startup(ctx)
			notifier.SetContext(ctx)
		},
		OnDomReady: app.DomReady,
		// Closing the window hides the app while it is kept in the menu bar;
		// SaveSettings changes this at runtime.
		HideWindowOnClose: monitor.Settings().KeepInMenuBar,
		StartHidden:       background,
		Menu:              desktop.ApplicationMenu(app),
		Bind:              []interface{}{app},
		Mac: &mac.Options{
			TitleBar:             mac.TitleBarHiddenInset(),
			Appearance:           mac.NSAppearanceNameDarkAqua,
			WebviewIsTransparent: true,
			WindowIsTranslucent:  true,
			About: &mac.AboutInfo{
				Title:   "Desahogo",
				Message: "Free up space on your Mac. Open source.",
			},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
