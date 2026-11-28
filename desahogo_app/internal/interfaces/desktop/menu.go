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
	"en":      {Window: "Window", Minimize: "Minimize", Zoom: "Zoom", FullScreen: "Toggle Full Screen"},
	"es":      {Window: "Ventana", Minimize: "Minimizar", Zoom: "Zoom", FullScreen: "Pantalla completa"},
	"pt-BR":   {Window: "Janela", Minimize: "Minimizar", Zoom: "Zoom", FullScreen: "Ativar/Desativar Tela Cheia"},
	"fr":      {Window: "Fenêtre", Minimize: "Placer dans le Dock", Zoom: "Réduire/agrandir", FullScreen: "Activer/désactiver le plein écran"},
	"de":      {Window: "Fenster", Minimize: "Im Dock ablegen", Zoom: "Zoomen", FullScreen: "Vollbildmodus ein/aus"},
	"it":      {Window: "Finestra", Minimize: "Contrai", Zoom: "Zoom", FullScreen: "Attiva/disattiva modalità a tutto schermo"},
	"nl":      {Window: "Venster", Minimize: "Minimaliseer", Zoom: "Zoom", FullScreen: "Schermvullende weergave aan/uit"},
	"ja":      {Window: "ウインドウ", Minimize: "しまう", Zoom: "拡大/縮小", FullScreen: "フルスクリーンにする/解除"},
	"zh-Hans": {Window: "窗口", Minimize: "最小化", Zoom: "缩放", FullScreen: "切换全屏幕"},
	"ko":      {Window: "윈도우", Minimize: "최소화", Zoom: "확대/축소", FullScreen: "전체 화면 전환"},
	"ru":      {Window: "Окно", Minimize: "Свернуть", Zoom: "Изменить масштаб", FullScreen: "Включить/выключить полноэкранный режим"},
	"tr":      {Window: "Pencere", Minimize: "Küçült", Zoom: "Büyüt/Küçült", FullScreen: "Tam Ekranı Aç/Kapat"},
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
