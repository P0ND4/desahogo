//go:build darwin

package system

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/macos/syscmd"
)

// safeScript accepts only the exact script domain.AdminDeleteSnapshotsScript
// builds: one or more snapshot deletions with validated dates joined by "; ".
// Chaining any other command is refused.
var safeScript = regexp.MustCompile(
	`^/usr/bin/tmutil deletelocalsnapshots \d{4}-\d{2}-\d{2}-\d{6}(; /usr/bin/tmutil deletelocalsnapshots \d{4}-\d{2}-\d{2}-\d{6})*$`)

// adminAppleScript wraps a shell script in an administrator prompt. The script
// must not contain quotes, backslashes or shell expansions.
func adminAppleScript(script string) (string, error) {
	if !safeScript.MatchString(script) {
		return "", fmt.Errorf("refusing to elevate script %q", script)
	}
	return `do shell script "` + script + `" with administrator privileges`, nil
}

// AdminRunner implements application.AdminRunner with osascript; macOS shows
// its own password prompt.
type AdminRunner struct{}

// RunScriptAsAdmin runs the script as root after the user authenticates.
func (AdminRunner) RunScriptAsAdmin(ctx context.Context, script string) error {
	as, err := adminAppleScript(script)
	if err != nil {
		return err
	}
	out, err := syscmd.Command(ctx, "osascript", "-e", as).CombinedOutput()
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("administrator script stopped: %w", ctxErr)
	}
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return errors.New(msg)
	}
	return nil
}
