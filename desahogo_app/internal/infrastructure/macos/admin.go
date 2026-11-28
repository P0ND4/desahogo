//go:build darwin

package macos

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

// safeScript allows only the characters of fixed commands and validated dates.
var safeScript = regexp.MustCompile(`^[A-Za-z0-9/ ._;-]+$`)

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
	out, err := exec.CommandContext(ctx, "/usr/bin/osascript", "-e", as).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return errors.New(msg)
	}
	return nil
}
