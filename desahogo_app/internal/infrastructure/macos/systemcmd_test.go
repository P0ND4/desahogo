//go:build darwin

package macos

import (
	"context"
	"testing"
)

func TestSystemCommandsUseAbsolutePaths(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // a hostile PATH must not matter
	for name, want := range map[string]string{"open": "/usr/bin/open", "osascript": "/usr/bin/osascript"} {
		c := systemCommand(context.Background(), name, "-x")
		if c.Path != want || c.Err != nil {
			t.Errorf("systemCommand(%q).Path = %q (%v), want %q", name, c.Path, c.Err, want)
		}
		if len(c.Args) != 2 || c.Args[1] != "-x" {
			t.Errorf("args = %v", c.Args)
		}
	}
	if c := systemCommand(context.Background(), "rm"); c.Err == nil {
		t.Error("tools outside the system allowlist must not resolve")
	}
}
