package desktop

import (
	"context"
	"errors"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/duplicates"
)

// Duplicate finder events emitted to the frontend.
const (
	EventDuplicatesProgress  = "duplicates:progress"
	EventDuplicatesDone      = "duplicates:done"
	EventDuplicatesError     = "duplicates:error"
	EventDuplicatesCancelled = "duplicates:cancelled"
)

var (
	// ErrDuplicatesDisabled is returned when the app was built without the service.
	ErrDuplicatesDisabled = errors.New("the duplicate finder is not available")
	// ErrDuplicateScanRunning is returned when a duplicate scan is already running.
	ErrDuplicateScanRunning = duplicates.ErrDuplicateScanRunning
)

func (a *App) emit(name string, data ...interface{}) {
	if a.deps.Emit != nil {
		a.deps.Emit(name, data...)
		return
	}
	runtime.EventsEmit(a.ctx, name, data...)
}

// StartDuplicateScan looks for duplicate files in the home folder in the
// background, emitting progress events. It only reads files.
func (a *App) StartDuplicateScan() error {
	if a.deps.Duplicates == nil {
		return ErrDuplicatesDisabled
	}
	a.dupMu.Lock()
	if a.dupCancel != nil {
		a.dupMu.Unlock()
		return ErrDuplicateScanRunning
	}
	ctx, cancel := context.WithCancel(a.context())
	a.dupCancel = cancel
	a.dupMu.Unlock()

	go func() {
		res, err := a.deps.Duplicates.Scan(ctx, func(p duplicates.DuplicateProgress) {
			a.emit(EventDuplicatesProgress, p)
		})
		cancelled := ctx.Err() != nil
		a.finishDuplicateScan()
		switch {
		case cancelled:
			a.emit(EventDuplicatesCancelled)
		case err != nil:
			a.emit(EventDuplicatesError, err.Error())
		default:
			a.emit(EventDuplicatesDone, res)
		}
	}()
	return nil
}

// CancelDuplicateScan stops the running duplicate scan, if any.
func (a *App) CancelDuplicateScan() {
	a.dupMu.Lock()
	defer a.dupMu.Unlock()
	if a.dupCancel != nil {
		a.dupCancel()
	}
}

func (a *App) finishDuplicateScan() {
	a.dupMu.Lock()
	defer a.dupMu.Unlock()
	if a.dupCancel != nil {
		a.dupCancel()
		a.dupCancel = nil
	}
}

// TrashDuplicates moves the selected copies found by the last duplicate scan
// to the Trash. The backend keeps at least one copy of every file.
func (a *App) TrashDuplicates(paths []string) (duplicates.DuplicatesTrashResult, error) {
	if a.deps.Duplicates == nil {
		return duplicates.DuplicatesTrashResult{}, ErrDuplicatesDisabled
	}
	end, err := a.deps.Guard.BeginDestructive()
	if err != nil {
		return duplicates.DuplicatesTrashResult{}, err
	}
	defer end()
	defer a.refreshStatus()
	return a.deps.Duplicates.Trash(a.context(), paths)
}
