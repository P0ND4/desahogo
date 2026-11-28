package main

import (
	"embed"
	"log"
	"os"
	"runtime"
	"time"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/fswalk"
	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/macos"
	"github.com/P0ND4/desahogo/desahogo_app/internal/interfaces/desktop"
)

//go:embed all:frontend/dist
var assets embed.FS

// topItems is how many items each category and the largest-files list keep.
const topItems = 25

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}

	walker := fswalk.New(runtime.NumCPU()*4, fswalk.DefaultSkips)
	bin := macos.TrashBin{}
	app := desktop.New(desktop.Deps{
		Home:             home,
		Roots:            []string{"/"},
		Scan:             application.NewScanService(walker, domain.NewClassifier(home), topItems, time.Now),
		Clean:            application.NewQuickCleanService(home, bin, fswalk.Meter{Walker: walker}),
		Disk:             macos.DiskStats{},
		Permissions:      macos.Permissions{Home: home},
		Reveal:           macos.RevealInFinder,
		EnableFullScreen: macos.EnableNativeFullScreen,
	})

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
		OnStartup:        app.Startup,
		OnDomReady:       app.DomReady,
		Menu:             desktop.ApplicationMenu(app),
		Bind:             []interface{}{app},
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
