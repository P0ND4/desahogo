//go:build darwin

package trash

import (
	"slices"
	"testing"
)

// The path reaches the script as an argument, never inside the script text,
// so an app name can never be read as AppleScript.
func TestFinderTrashArgsPassThePathAsAnArgument(t *testing.T) {
	path := `/Applications/Odd "name" & do shell script.app`
	got := finderTrashArgs(path)
	want := []string{
		"-e", "on run argv",
		"-e", `tell application "Finder" to delete (POSIX file (item 1 of argv) as alias)`,
		"-e", "end run",
		path,
	}
	if !slices.Equal(got, want) {
		t.Fatalf("args = %q", got)
	}
}
