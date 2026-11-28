package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func run(t *testing.T, d Deps, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	d.Stdout, d.Stderr = &out, &errOut
	if d.Version == "" {
		d.Version = "1.2.3"
	}
	if d.Home == "" {
		d.Home = "/Users/test"
	}
	code := Run(context.Background(), d, args)
	return code, out.String(), errOut.String()
}

func TestNoArgumentsPrintsUsageAndExits2(t *testing.T) {
	code, out, errOut := run(t, Deps{})
	if code != ExitUsage {
		t.Fatalf("code = %d, want %d", code, ExitUsage)
	}
	if out != "" || !strings.Contains(errOut, "Usage:") {
		t.Fatalf("usage must go to stderr; stdout=%q stderr=%q", out, errOut)
	}
}

func TestUnknownCommandExits2(t *testing.T) {
	code, _, errOut := run(t, Deps{}, "explode")
	if code != ExitUsage || !strings.Contains(errOut, `unknown command "explode"`) {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
}

func TestHelpListsEveryCommand(t *testing.T) {
	for _, args := range [][]string{{"help"}, {"-h"}, {"--help"}} {
		code, out, _ := run(t, Deps{}, args...)
		if code != ExitOK {
			t.Fatalf("%v: code = %d", args, code)
		}
		for _, cmd := range commands() {
			if !strings.Contains(out, "  "+cmd.name+" ") {
				t.Fatalf("%v: help misses %q:\n%s", args, cmd.name, out)
			}
		}
	}
}

func TestEveryCommandHasHelpWithExamples(t *testing.T) {
	for _, c := range commands() {
		if c.name == "help" {
			continue
		}
		cmd := c.name
		for _, args := range [][]string{{"help", cmd}, {cmd, "-h"}, {cmd, "--help"}} {
			code, out, errOut := run(t, Deps{}, args...)
			if code != ExitOK {
				t.Fatalf("%v: code = %d stderr=%q", args, code, errOut)
			}
			if !strings.Contains(out, "Usage:\n  desahogo "+cmd) || !strings.Contains(out, "Examples:") {
				t.Fatalf("%v: incomplete help:\n%s", args, out)
			}
		}
	}
}

func TestHelpForUnknownTopicExits2(t *testing.T) {
	code, _, errOut := run(t, Deps{}, "help", "nope")
	if code != ExitUsage || !strings.Contains(errOut, `unknown command "nope"`) {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
}

func TestVersion(t *testing.T) {
	code, out, _ := run(t, Deps{Version: "0.4.0"}, "version")
	if code != ExitOK || out != "desahogo 0.4.0\n" {
		t.Fatalf("code=%d out=%q", code, out)
	}
	if code, _, _ := run(t, Deps{}, "version", "extra"); code != ExitUsage {
		t.Fatalf("extra argument: code = %d, want 2", code)
	}
}

func TestFormatCount(t *testing.T) {
	for in, want := range map[int64]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567", -1500: "-1,500"} {
		if got := formatCount(in); got != want {
			t.Fatalf("formatCount(%d) = %q, want %q", in, got, want)
		}
	}
}
