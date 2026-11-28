package desktop

import (
	"context"
	"errors"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

// Move to external drive events emitted to the frontend.
const (
	EventMoveProgress  = "move:progress"
	EventMoveDone      = "move:done"
	EventMoveError     = "move:error"
	EventMoveCancelled = "move:cancelled"
)

var (
	// ErrMoveDisabled is returned when the app was built without the service.
	ErrMoveDisabled = errors.New("moving to an external drive is not available")
	// ErrMoveRunning is returned when a move is already running.
	ErrMoveRunning = application.ErrMoveRunning
)

// ListExternalVolumes returns the connected drives files can be moved to. Read-only.
func (a *App) ListExternalVolumes() ([]domain.Volume, error) {
	if a.deps.Move == nil {
		return nil, ErrMoveDisabled
	}
	return a.deps.Move.ListVolumes(a.context())
}

// StartMoveToVolume copies the selected items to the drive mounted at
// volumeMount in the background, verifies every copy and only then moves each
// original to the Trash. Progress and the result arrive as events.
func (a *App) StartMoveToVolume(paths []string, volumeMount string) error {
	if a.deps.Move == nil {
		return ErrMoveDisabled
	}
	a.moveMu.Lock()
	if a.moveCancel != nil {
		a.moveMu.Unlock()
		return ErrMoveRunning
	}
	end, err := a.deps.Guard.BeginDestructive()
	if err != nil {
		a.moveMu.Unlock()
		return err
	}
	ctx, cancel := context.WithCancel(a.context())
	a.moveCancel = cancel
	a.moveMu.Unlock()

	go func() {
		defer end()
		res, err := a.deps.Move.Move(ctx, paths, volumeMount, func(p application.MoveProgress) {
			a.emit(EventMoveProgress, p)
		})
		cancelled := ctx.Err() != nil
		a.finishMove()
		for _, m := range res.Moved {
			a.forgetInSpaceMap(m.Source)
		}
		if len(res.Moved) > 0 {
			a.refreshStatus()
		}
		switch {
		case cancelled:
			a.emit(EventMoveCancelled, res)
		case err != nil:
			a.emit(EventMoveError, err.Error())
		default:
			a.emit(EventMoveDone, res)
		}
	}()
	return nil
}

// CancelMove stops the running move. The item being copied is removed from
// the drive and its original stays; items already moved stay moved.
func (a *App) CancelMove() {
	a.moveMu.Lock()
	defer a.moveMu.Unlock()
	if a.moveCancel != nil {
		a.moveCancel()
	}
}

func (a *App) finishMove() {
	a.moveMu.Lock()
	defer a.moveMu.Unlock()
	if a.moveCancel != nil {
		a.moveCancel()
		a.moveCancel = nil
	}
}
