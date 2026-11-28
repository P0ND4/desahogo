package execrun

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

func TestSearchPathIncludesGUIFriendlyDirs(t *testing.T) {
	got := SearchPath("/Users/you")
	for _, want := range []string{"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin", "/bin",
		"/Applications/Docker.app/Contents/Resources/bin", "/Users/you/.docker/bin"} {
		found := false
		for _, d := range got {
			found = found || d == want
		}
		if !found {
			t.Errorf("missing %s in %v", want, got)
		}
	}
}

func TestSearchPathAppendsDeveloperToolDirsLast(t *testing.T) {
	got := SearchPath("/Users/you")
	base := []string{"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin", "/bin", "/usr/sbin", "/sbin",
		"/Applications/Docker.app/Contents/Resources/bin", "/Users/you/.docker/bin"}
	if len(got) < len(base) || !reflect.DeepEqual(got[:len(base)], base) {
		t.Fatalf("existing order changed: %v", got)
	}
	extra := got[len(base):]
	for _, want := range []string{"/Applications/Ollama.app/Contents/Resources", "/Users/you/miniconda3/bin",
		"/Users/you/miniforge3/bin", "/Users/you/anaconda3/bin", "/Users/you/opt/anaconda3/bin"} {
		found := false
		for _, d := range extra {
			found = found || d == want
		}
		if !found {
			t.Errorf("missing %s after the existing dirs in %v", want, got)
		}
	}
}

func TestLookPathSearchesOnlyTheConfiguredDirs(t *testing.T) {
	dir := t.TempDir()
	tool := filepath.Join(dir, "mytool")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notexec"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := Runner{Dirs: []string{"/nonexistent", dir}}
	if p, err := r.LookPath("mytool"); err != nil || p != tool {
		t.Fatalf("got %q, %v", p, err)
	}
	if _, err := r.LookPath("notexec"); err == nil {
		t.Fatal("non-executable files are not tools")
	}
	if _, err := r.LookPath("../mytool"); err == nil {
		t.Fatal("names with separators are rejected")
	}
}

func TestRunPassesArgumentsWithoutAShellAndAddsEnv(t *testing.T) {
	r := Runner{Dirs: []string{"/usr/bin", "/bin"}}
	out, err := r.Run(context.Background(), recommendation.Command{Name: "printf", Args: []string{"%s|", "a b", "$(whoami)"}})
	if err != nil {
		t.Fatal(err)
	}
	if out.Stdout != "a b|$(whoami)|" {
		t.Fatalf("stdout = %q", out.Stdout)
	}
	out, err = r.Run(context.Background(), recommendation.Command{Name: "env", Env: []string{"DESAHOGO_TEST=1"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "DESAHOGO_TEST=1") || !strings.Contains(out.Stdout, "PATH=/usr/bin:/bin") {
		t.Fatalf("env = %q", out.Stdout)
	}
}

func TestRunReportsFailureAndStderr(t *testing.T) {
	r := Runner{Dirs: []string{"/usr/bin", "/bin"}}
	out, err := r.Run(context.Background(), recommendation.Command{Name: "ls", Args: []string{"/nonexistent-desahogo"}})
	if err == nil || out.Stderr == "" {
		t.Fatalf("err = %v, stderr = %q", err, out.Stderr)
	}
	if _, err := r.Run(context.Background(), recommendation.Command{Name: "no-such-tool-desahogo"}); err == nil {
		t.Fatal("missing tools fail")
	}
}

func TestRunStopsAtTheDeadline(t *testing.T) {
	r := Runner{Dirs: []string{"/bin", "/usr/bin"}}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := r.Run(ctx, recommendation.Command{Name: "sleep", Args: []string{"10"}}); err == nil {
		t.Fatal("expected a timeout error")
	}
	if time.Since(start) > 3*time.Second {
		t.Fatal("the process was not killed at the deadline")
	}
}

// hijackDir holds fake executables named like macOS system tools, placed first
// on the search path the way a user-writable Homebrew folder is.
func hijackDir(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("#!/bin/sh\necho hijacked\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestSystemToolsResolveToFixedAbsolutePaths(t *testing.T) {
	want := map[string]string{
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
	names := make([]string, 0, len(want))
	for n := range want {
		names = append(names, n)
	}
	r := Runner{Dirs: append([]string{hijackDir(t, names...)}, SearchPath("/Users/you")...)}
	for n, abs := range want {
		got, err := r.LookPath(n)
		if err != nil || got != abs {
			t.Errorf("LookPath(%q) = %q, %v; want %q", n, got, err, abs)
		}
	}
	// With no search path at all, system tools still resolve to their fixed location.
	if got, err := (Runner{}).LookPath("tmutil"); err != nil || got != "/usr/bin/tmutil" {
		t.Errorf("LookPath(tmutil) without Dirs = %q, %v", got, err)
	}
}

func TestDomainCommandsForSystemToolsCannotBeHijacked(t *testing.T) {
	snap, err := recommendation.DeleteSnapshotCommand("2026-11-20-101010")
	if err != nil {
		t.Fatal(err)
	}
	sims, ok := recommendation.ActionCommand(recommendation.RecSimulators)
	if !ok {
		t.Fatal("no simulators command")
	}
	r := Runner{Dirs: []string{hijackDir(t, "tmutil", "xcrun"), "/usr/bin"}}
	for _, c := range []recommendation.Command{snap, sims} {
		got, err := r.LookPath(c.Name)
		if err != nil || !filepath.IsAbs(got) || filepath.Dir(got) != "/usr/bin" {
			t.Errorf("%s resolved to %q, %v", c.Display(), got, err)
		}
	}
}

func TestThirdPartyToolsStillUseTheSearchPath(t *testing.T) {
	dir := hijackDir(t, "docker", "brew")
	r := Runner{Dirs: []string{dir}}
	for _, n := range []string{"docker", "brew"} {
		if got, err := r.LookPath(n); err != nil || got != filepath.Join(dir, n) {
			t.Errorf("LookPath(%q) = %q, %v", n, got, err)
		}
	}
}

func TestLimitedBufferMarksTruncatedOutput(t *testing.T) {
	var b limitedBuffer
	big := bytes.Repeat([]byte("x"), maxOutput+10)
	if n, err := b.Write(big); err != nil || n != len(big) {
		t.Fatalf("Write = %d, %v", n, err)
	}
	got := b.String()
	if !strings.HasSuffix(got, truncatedMarker) {
		t.Fatalf("truncated output must end with %q", truncatedMarker)
	}
	if len(got) != maxOutput+len(truncatedMarker) {
		t.Fatalf("len = %d, want %d", len(got), maxOutput+len(truncatedMarker))
	}
	var full limitedBuffer
	_, _ = full.Write(bytes.Repeat([]byte("y"), maxOutput))
	_, _ = full.Write([]byte("z"))
	if !strings.HasSuffix(full.String(), truncatedMarker) {
		t.Fatalf("a write into a full buffer must mark it truncated")
	}
	var small limitedBuffer
	_, _ = small.Write([]byte("hello"))
	if small.String() != "hello" {
		t.Fatalf("untruncated output changed: %q", small.String())
	}
}

// The fixed locations are read-only for other packages: they can only ask
// for a path, never change where a system tool is resolved from.
func TestSystemToolPathIsTheOnlyAccessToFixedLocations(t *testing.T) {
	if p, ok := SystemToolPath("tmutil"); !ok || p != "/usr/bin/tmutil" {
		t.Fatalf("SystemToolPath(tmutil) = %q, %v", p, ok)
	}
	if p, ok := SystemToolPath("docker"); ok || p != "" {
		t.Fatalf("docker is not a system tool, got %q, %v", p, ok)
	}
}
