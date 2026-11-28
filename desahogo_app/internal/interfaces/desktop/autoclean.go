package desktop

import (
	"errors"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

// ErrAutoCleanDisabled is returned when the app was built without the automatic cleanup.
var ErrAutoCleanDisabled = errors.New("the automatic cleanup is not available")

// GetAutoCleanStatus returns the next scheduled run, the recorded runs and the
// sources the automatic cleanup may clean.
func (a *App) GetAutoCleanStatus() (application.AutoCleanStatus, error) {
	if a.deps.AutoClean == nil {
		return application.AutoCleanStatus{}, ErrAutoCleanDisabled
	}
	return a.deps.AutoClean.Status()
}

// RunAutoCleanNow runs the automatic cleanup right away with the selected
// sources. It is the same Trash-only pipeline as a scheduled run.
func (a *App) RunAutoCleanNow() (domain.AutoCleanRun, error) {
	if a.deps.AutoClean == nil {
		return domain.AutoCleanRun{}, ErrAutoCleanDisabled
	}
	return a.deps.AutoClean.RunNow(a.context())
}
