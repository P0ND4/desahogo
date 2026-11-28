package desktop

import (
	"errors"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/settings"
)

// Events emitted when the user picks an action in the menu bar item.
const (
	EventTrayQuickClean = "tray:quick-clean"
	EventTrayScan       = "tray:scan"
)

// Actions of the menu bar item, as the status item adapter reports them.
const (
	StatusActionOpen       = "open"
	StatusActionQuickClean = "quickClean"
	StatusActionScan       = "scan"
	StatusActionQuit       = "quit"
)

// ErrSettingsDisabled is returned when the app was built without the monitor.
var ErrSettingsDisabled = errors.New("settings are not available")

// GetSettings returns the menu bar and alert settings.
func (a *App) GetSettings() (settings.Settings, error) {
	if a.deps.Monitor == nil {
		return settings.Settings{}, ErrSettingsDisabled
	}
	return a.deps.Monitor.Settings(), nil
}

// SaveSettings clamps, saves and applies the settings right away. When the
// login item cannot be changed nothing is saved.
func (a *App) SaveSettings(s settings.Settings) (settings.Settings, error) {
	if a.deps.Monitor == nil {
		return settings.Settings{}, ErrSettingsDisabled
	}
	current := a.deps.Monitor.Settings()
	if s.OpenAtLogin != current.OpenAtLogin && a.deps.LoginItem != nil {
		if err := a.deps.LoginItem.SetEnabled(s.OpenAtLogin); err != nil {
			return current, err
		}
	}
	saved, err := a.deps.Monitor.SaveSettings(a.context(), s)
	if err != nil {
		return saved, err
	}
	a.applyWindowSettings(saved)
	return saved, nil
}

// TestAlert sends a sample low-space notification.
func (a *App) TestAlert() error {
	if a.deps.Monitor == nil {
		return ErrSettingsDisabled
	}
	return a.deps.Monitor.TestAlert(a.context())
}

// StatusActionHandler returns the handler for menu bar item clicks. It is a
// function, not a method, so Wails does not expose it to the frontend.
func StatusActionHandler(a *App) func(action string) { return a.handleStatusAction }

func (a *App) handleStatusAction(action string) {
	switch action {
	case StatusActionOpen:
		a.showWindow()
	case StatusActionQuickClean:
		a.showWindow()
		a.emit(EventTrayQuickClean)
	case StatusActionScan:
		a.showWindow()
		a.emit(EventTrayScan)
	case StatusActionQuit:
		if a.deps.Quit != nil {
			a.deps.Quit()
		} else if a.ctx != nil {
			runtime.Quit(a.ctx)
		}
	}
}

func (a *App) showWindow() {
	if a.deps.Foreground != nil {
		a.deps.Foreground()
	}
	if a.deps.ShowWindow != nil {
		a.deps.ShowWindow()
		return
	}
	if a.ctx == nil {
		return
	}
	runtime.Show(a.ctx)
	runtime.WindowUnminimise(a.ctx)
	runtime.WindowShow(a.ctx)
}

// applyWindowSettings makes closing the window hide the app while it is kept
// in the menu bar.
func (a *App) applyWindowSettings(s settings.Settings) {
	if a.deps.SetHideOnClose != nil {
		a.deps.SetHideOnClose(s.KeepInMenuBar)
	}
}

// refreshStatus updates the menu bar item after an action freed space.
func (a *App) refreshStatus() {
	if a.deps.Monitor != nil {
		a.deps.Monitor.Refresh()
	}
}
