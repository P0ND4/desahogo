package desktop

import (
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// menuText holds the labels of the custom native menu items.
type menuText struct {
	Window     string
	Minimize   string
	Zoom       string
	FullScreen string
}

var menuTranslations = map[string]menuText{
	"en": {Window: "Window", Minimize: "Minimize", Zoom: "Zoom", FullScreen: "Toggle Full Screen"},
	"es": {Window: "Ventana", Minimize: "Minimizar", Zoom: "Zoom", FullScreen: "Pantalla completa"},
}

func menuTexts(lang string) menuText {
	if t, ok := menuTranslations[lang]; ok {
		return t
	}
	return menuTranslations["en"]
}

// ApplicationMenu is the menu used at startup, before the UI reports its language.
// It is a function, not a method, so Wails does not expose it to the frontend.
func ApplicationMenu(a *App) *menu.Menu { return a.buildMenu("en") }

func (a *App) buildMenu(lang string) *menu.Menu {
	txt := menuTexts(lang)
	m := menu.NewMenu()
	m.Append(menu.AppMenu())
	m.Append(menu.EditMenu())

	window := m.AddSubmenu(txt.Window)
	window.AddText(txt.Minimize, keys.CmdOrCtrl("m"), func(*menu.CallbackData) { runtime.WindowMinimise(a.ctx) })
	window.AddText(txt.Zoom, nil, func(*menu.CallbackData) { runtime.WindowToggleMaximise(a.ctx) })
	window.AddSeparator()
	window.AddText(txt.FullScreen, keys.Combo("f", keys.CmdOrCtrlKey, keys.ControlKey), func(*menu.CallbackData) {
		a.ToggleFullScreen()
	})
	return m
}

// SetLanguage localizes the native menu, the menu bar item and alerts. Called by
// the UI whenever its language changes.
func (a *App) SetLanguage(lang string) {
	if a.deps.Monitor != nil {
		a.deps.Monitor.SetLanguage(lang)
	}
	if a.ctx == nil {
		return
	}
	runtime.MenuSetApplicationMenu(a.ctx, a.buildMenu(lang))
	runtime.MenuUpdateApplicationMenu(a.ctx)
}

// ToggleFullScreen enters or leaves native full screen.
func (a *App) ToggleFullScreen() {
	if runtime.WindowIsFullscreen(a.ctx) {
		runtime.WindowUnfullscreen(a.ctx)
		return
	}
	runtime.WindowFullscreen(a.ctx)
}
