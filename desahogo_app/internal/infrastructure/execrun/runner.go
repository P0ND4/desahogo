// Package execrun runs allowlisted commands without a shell, with the PATH a
// GUI app needs (apps launched from Finder get a minimal one).
package execrun

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

// maxOutput caps what is kept from each stream.
const maxOutput = 4 << 20

// truncatedMarker ends a stream that went over maxOutput, so callers and logs
// never mistake a cut output for a complete one.
const truncatedMarker = "\n[output truncated]"

// SearchPath lists where developer tools are installed on a Mac. Folders of
// tools that install outside the usual ones (Ollama's app, conda's installers)
// come last, so they never shadow a tool found earlier.
func SearchPath(home string) []string {
	return []string{
		"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin", "/bin", "/usr/sbin", "/sbin",
		"/Applications/Docker.app/Contents/Resources/bin", filepath.Join(home, ".docker/bin"),
		"/Applications/Ollama.app/Contents/Resources",
		filepath.Join(home, "miniconda3/bin"), filepath.Join(home, "miniforge3/bin"),
		filepath.Join(home, "anaconda3/bin"), filepath.Join(home, "opt/miniconda3/bin"),
		filepath.Join(home, "opt/anaconda3/bin"),
	}
}

// systemTools maps macOS system tools to their fixed, SIP-protected location.
// They are never looked up on the search path, whose user-writable folders
// (Homebrew) come first and could shadow them. It is unexported so no other
// package can change it; use SystemToolPath to read it.
var systemTools = map[string]string{
	"osascript": "/usr/bin/osascript",
	"tmutil":    "/usr/bin/tmutil",
	"xcrun":     "/usr/bin/xcrun",
	"plutil":    "/usr/bin/plutil",
	"mdls":      "/usr/bin/mdls",
	"open":      "/usr/bin/open",
	"sips":      "/usr/bin/sips",
	"ps":        "/bin/ps",
	"diskutil":  "/usr/sbin/diskutil",
}

// SystemToolPath returns the fixed location of a macOS system tool.
func SystemToolPath(name string) (string, bool) {
	p, ok := systemTools[name]
	return p, ok
}

// Runner implements application.CommandRunner.
type Runner struct {
	// Dirs is the only search path, also exported as PATH to the child.
	Dirs []string
}

var _ ports.CommandRunner = Runner{}

// LookPath finds an executable by bare name: system tools at their fixed
// location, anything else (docker, brew) in Dirs.
func (r Runner) LookPath(name string) (string, error) {
	if name == "" || strings.ContainsRune(name, '/') {
		return "", fmt.Errorf("invalid command name %q", name)
	}
	if p, ok := systemTools[name]; ok {
		if isExecutable(p) {
			return p, nil
		}
		return "", fmt.Errorf("%s: %w", name, exec.ErrNotFound)
	}
	for _, d := range r.Dirs {
		p := filepath.Join(d, name)
		if isExecutable(p) {
			return p, nil
		}
	}
	return "", fmt.Errorf("%s: %w", name, exec.ErrNotFound)
}

func isExecutable(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.Mode().IsRegular() && info.Mode()&0o111 != 0
}

// Run executes cmd with its argument array. The whole process group is killed
// when ctx ends, so tools that spawn children (brew) stop too.
func (r Runner) Run(ctx context.Context, cmd recommendation.Command) (ports.CommandOutput, error) {
	path, err := r.LookPath(cmd.Name)
	if err != nil {
		return ports.CommandOutput{}, err
	}
	c := exec.CommandContext(ctx, path, cmd.Args...)
	c.Env = append(r.env(), cmd.Env...)
	c.Stdin = nil
	var stdout, stderr limitedBuffer
	c.Stdout, c.Stderr = &stdout, &stderr
	c.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	c.Cancel = func() error { return syscall.Kill(-c.Process.Pid, syscall.SIGKILL) }
	c.WaitDelay = 2 * time.Second
	err = c.Run()
	out := ports.CommandOutput{Stdout: stdout.String(), Stderr: stderr.String()}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return out, ctxErr
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return out, fmt.Errorf("%s exited with status %d", cmd.Name, exit.ExitCode())
		}
		return out, err
	}
	return out, nil
}

// env is the parent environment with PATH replaced by Dirs.
func (r Runner) env() []string {
	env := make([]string, 0, len(os.Environ())+1)
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "PATH=") {
			env = append(env, kv)
		}
	}
	return append(env, "PATH="+strings.Join(r.Dirs, ":"))
}

type limitedBuffer struct {
	bytes.Buffer
	truncated bool
}

// String returns the kept output, marked when part of it was dropped.
func (b *limitedBuffer) String() string {
	if b.truncated {
		return b.Buffer.String() + truncatedMarker
	}
	return b.Buffer.String()
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	room := maxOutput - b.Len()
	switch {
	case len(p) <= room:
		b.Buffer.Write(p)
	case room > 0:
		b.Buffer.Write(p[:room])
		b.truncated = true
	case len(p) > 0:
		b.truncated = true
	}
	return len(p), nil
}
