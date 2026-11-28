package desktop

import (
	"errors"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/uninstaller"
)

// ErrUninstallerDisabled is returned when the app was built without the service.
var ErrUninstallerDisabled = errors.New("the uninstaller is not available")

// ListApps lists the installed apps the user can remove, without their sizes.
func (a *App) ListApps() ([]uninstaller.InstalledApp, error) {
	if a.deps.Uninstaller == nil {
		return nil, ErrUninstallerDisabled
	}
	return a.deps.Uninstaller.List(a.context())
}

// MeasureApps returns the size of every app from the last ListApps, by path.
func (a *App) MeasureApps() (map[string]int64, error) {
	if a.deps.Uninstaller == nil {
		return nil, ErrUninstallerDisabled
	}
	return a.deps.Uninstaller.Measure(a.context())
}

// GetAppLeftovers lists what an app keeps in the user's Library. It only reads.
func (a *App) GetAppLeftovers(appPath string) (uninstaller.AppDetail, error) {
	if a.deps.Uninstaller == nil {
		return uninstaller.AppDetail{}, ErrUninstallerDisabled
	}
	return a.deps.Uninstaller.Leftovers(a.context(), appPath)
}

// UninstallApp moves an app and the selected leftovers to the Trash. The
// backend only accepts the app and leftover paths it found itself.
func (a *App) UninstallApp(appPath string, leftovers []string) (uninstaller.UninstallResult, error) {
	if a.deps.Uninstaller == nil {
		return uninstaller.UninstallResult{}, ErrUninstallerDisabled
	}
	end, err := a.deps.Guard.BeginDestructive()
	if err != nil {
		return uninstaller.UninstallResult{}, err
	}
	defer end()
	defer a.refreshStatus()
	return a.deps.Uninstaller.Uninstall(a.context(), appPath, leftovers)
}
