//go:build darwin

package trash

import (
	"context"
	"errors"
	"strings"

	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/macos/syscmd"
)

// finderScript is fixed; the path reaches it as a run handler argument.
var finderScript = []string{
	"-e", "on run argv",
	"-e", `tell application "Finder" to delete (POSIX file (item 1 of argv) as alias)`,
	"-e", "end run",
}

func finderTrashArgs(path string) []string {
	return append(append([]string{}, finderScript...), path)
}

// FinderTrash implements ports.FinderTrash. Finder moves the item to the
// Trash (so it can be put back) and shows the administrator password prompt
// when the item belongs to another user, as when you drag it there yourself.
type FinderTrash struct{}

// TrashWithFinder asks Finder to move path to the Trash.
func (FinderTrash) TrashWithFinder(ctx context.Context, path string) error {
	out, err := syscmd.Command(ctx, "osascript", finderTrashArgs(path)...).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return errors.New(msg)
	}
	return nil
}
