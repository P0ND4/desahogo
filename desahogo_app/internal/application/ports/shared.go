package ports

import "errors"

var (
	// ErrUnsafePath is returned when a path is protected from being trashed.
	ErrUnsafePath = errors.New("path is protected and cannot be moved to the Trash")
	// ErrNothingSelected is returned when an action receives no items.
	ErrNothingSelected = errors.New("no items selected")
)

// CleanFailure is an item that could not be moved to the Trash.
type CleanFailure struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}
