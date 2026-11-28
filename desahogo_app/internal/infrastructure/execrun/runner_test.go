package execrun

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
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
	out, err := r.Run(context.Background(), domain.Command{Name: "printf", Args: []string{"%s|", "a b", "$(whoami)"}})
	if err != nil {
		t.Fatal(err)
	}
	if out.Stdout != "a b|$(whoami)|" {
		t.Fatalf("stdout = %q", out.Stdout)
	}
	out, err = r.Run(context.Background(), domain.Command{Name: "env", Env: []string{"DESAHOGO_TEST=1"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.Stdout, "DESAHOGO_TEST=1") || !strings.Contains(out.Stdout, "PATH=/usr/bin:/bin") {
		t.Fatalf("env = %q", out.Stdout)
	}
}

func TestRunReportsFailureAndStderr(t *testing.T) {
	r := Runner{Dirs: []string{"/usr/bin", "/bin"}}
	out, err := r.Run(context.Background(), domain.Command{Name: "ls", Args: []string{"/nonexistent-desahogo"}})
	if err == nil || out.Stderr == "" {
		t.Fatalf("err = %v, stderr = %q", err, out.Stderr)
	}
	if _, err := r.Run(context.Background(), domain.Command{Name: "no-such-tool-desahogo"}); err == nil {
		t.Fatal("missing tools fail")
	}
}

func TestRunStopsAtTheDeadline(t *testing.T) {
	r := Runner{Dirs: []string{"/bin", "/usr/bin"}}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := r.Run(ctx, domain.Command{Name: "sleep", Args: []string{"10"}}); err == nil {
		t.Fatal("expected a timeout error")
	}
	if time.Since(start) > 3*time.Second {
		t.Fatal("the process was not killed at the deadline")
	}
}
