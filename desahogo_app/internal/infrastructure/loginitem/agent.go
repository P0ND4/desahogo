// Package loginitem opens Desahogo at login with a per-user LaunchAgent.
package loginitem

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
)

// Label identifies Desahogo's LaunchAgent; the plist is named after it.
const Label = "io.github.p0nd4.desahogo"

// BackgroundArg is passed to the app at login so it starts hidden in the menu bar.
const BackgroundArg = "--background"

// DefaultDir is the per-user LaunchAgents folder of a home folder.
func DefaultDir(home string) string { return filepath.Join(home, "Library", "LaunchAgents") }

// Agent implements application.LoginItem. It only ever writes or removes
// the one file Path names, never other LaunchAgents. The agent is not loaded
// now: launchd reads it at the next login.
type Agent struct {
	Dir string
	// Program returns the absolute path of the executable to start.
	Program func() (string, error)
}

var _ ports.LoginItem = Agent{}

// Path is the plist file of the agent.
func (a Agent) Path() string { return filepath.Join(a.Dir, Label+".plist") }

// Enabled reports whether the agent file exists.
func (a Agent) Enabled() bool {
	_, err := os.Lstat(a.Path())
	return err == nil
}

// SetEnabled writes the agent (pointing at the current program, so a moved
// app is followed) or removes it. Both are idempotent.
func (a Agent) SetEnabled(enabled bool) error {
	if !enabled {
		if err := os.Remove(a.Path()); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		return nil
	}
	program, err := a.Program()
	if err != nil {
		return err
	}
	if !filepath.IsAbs(program) {
		return fmt.Errorf("login item program %q is not an absolute path", program)
	}
	data := Plist(program)
	if current, err := os.ReadFile(a.Path()); err == nil && bytes.Equal(current, data) {
		return nil
	}
	return writeAtomic(a.Dir, a.Path(), data)
}

// Plist is the LaunchAgent that starts program hidden at login. It has no
// KeepAlive: quitting Desahogo keeps it quit.
func Plist(program string) []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>`)
	_ = xml.EscapeText(&b, []byte(Label))
	b.WriteString(`</string>
	<key>ProgramArguments</key>
	<array>
		<string>`)
	_ = xml.EscapeText(&b, []byte(program))
	b.WriteString(`</string>
		<string>` + BackgroundArg + `</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>LimitLoadToSessionType</key>
	<string>Aqua</string>
	<key>ProcessType</key>
	<string>Interactive</string>
</dict>
</plist>
`)
	return b.Bytes()
}

// ExecutablePath is the running program with symlinks resolved, inside the
// app bundle when Desahogo runs as an app.
func ExecutablePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// writeAtomic renames a 0644 temporary file in the same folder over path.
func writeAtomic(dir, path string, data []byte) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "."+Label+"-*.plist")
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmp.Name())
		}
	}()
	if err := tmp.Chmod(0o644); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	committed = true
	return nil
}
