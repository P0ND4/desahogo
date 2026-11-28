//go:build darwin

package macos

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/execrun"
)

// systemCommand builds a command for a macOS system tool at its fixed absolute
// location, so the PATH the app inherits can never substitute another binary.
// Unknown tools produce a command whose Err is set and that never starts.
func systemCommand(ctx context.Context, name string, args ...string) *exec.Cmd {
	p, ok := execrun.SystemToolPath(name)
	if !ok {
		c := exec.CommandContext(ctx, "/nonexistent/"+name)
		c.Err = fmt.Errorf("%s is not an allowlisted system tool", name)
		return c
	}
	return exec.CommandContext(ctx, p, args...)
}
