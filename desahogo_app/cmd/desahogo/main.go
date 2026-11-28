// Command desahogo is the command-line interface of Desahogo. It reuses the
// same core as the desktop app (no Wails, no frontend): scan, quick clean,
// recommendations, duplicates and free space.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/appinfo"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/execrun"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/filehash"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/fswalk"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/macos"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/oplock"
	"github.com/P0ND4/desahogo/desahogo_app/internal/interfaces/cli"
)

// version is set at build time with -ldflags "-X main.version=1.2.3".
var version = "dev"

// topItems is how many items each category and the largest-files list keep.
const topItems = 25

func main() {
	os.Exit(run())
}

func run() int {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "desahogo:", err)
		return cli.ExitError
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Same wiring as the desktop app (main.go), minus the window and monitor.
	walker := fswalk.New(runtime.NumCPU()*4, fswalk.DefaultSkips)
	bin := macos.TrashBin{}
	meter := fswalk.Meter{Walker: walker}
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
	duplicates := func(minSize int64) cli.DuplicateFinder {
		return application.NewDuplicatesService(application.DuplicatesDeps{
			Home:    home,
			Lister:  fswalk.NewLister(runtime.NumCPU() * 2),
			Hasher:  filehash.Hasher{},
			Clones:  macos.Clones{},
			FS:      macos.LocalFS{},
			Bin:     bin,
			MinSize: minSize,
			Workers: 4,
		})
	}

	return cli.Run(ctx, cli.Deps{
		Version:         version,
		Home:            home,
		Roots:           []string{"/"},
		DiskPath:        "/",
		Stdout:          os.Stdout,
		Stderr:          os.Stderr,
		IsTerminal:      isTerminal(os.Stdout),
		Scan:            application.NewScanService(walker, domain.NewClassifier(home), topItems, time.Now),
		Clean:           application.NewQuickCleanService(home, bin, meter),
		Recommendations: recommendations,
		Duplicates:      duplicates,
		Disk:            macos.DiskStats{},
		Lock:            oplock.Lock{Path: oplock.DefaultPath(home)},
	}, os.Args[1:])
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
