// Package cli is the command-line adapter of Desahogo. It drives the same
// application services as the desktop app; nothing it runs deletes
// permanently, and every move to the Trash needs --yes.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/autoclean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/clean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/duplicates"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/recommendations"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/scan"
)

// Exit codes.
const (
	ExitOK    = 0
	ExitError = 1
	ExitUsage = 2
)

// Scanner runs a full scan.
type Scanner interface {
	Scan(ctx context.Context, roots []string, onProgress func(scan.ScanProgress)) (scan.ScanResult, error)
}

// QuickCleaner previews and runs the quick clean (Trash only).
type QuickCleaner interface {
	Preview(ctx context.Context) (clean.CleanPreview, error)
	Run(ctx context.Context, targetIDs []string) (clean.CleanResult, error)
}

// Recommender analyzes recommendations and applies Trash ones only.
type Recommender interface {
	Analyze(ctx context.Context) (recommendations.RecommendationsReport, error)
	ApplyTrash(ctx context.Context, id string, paths []string) (recommendations.RecommendationResult, error)
}

// DuplicateFinder scans for duplicate files (read-only).
type DuplicateFinder interface {
	Scan(ctx context.Context, onProgress func(duplicates.DuplicateProgress)) (duplicates.DuplicatesReport, error)
}

// DiskUsage reports the capacity of the volume holding a path.
type DiskUsage interface {
	Usage(path string) (total int64, free int64, err error)
}

// Deps groups what the CLI needs. Duplicates builds a finder for a minimum size.
type Deps struct {
	Version string
	Home    string
	// Roots are scanned when `scan` gets no path.
	Roots []string
	// DiskPath is the startup disk path `free` measures.
	DiskPath        string
	Stdout, Stderr  io.Writer
	IsTerminal      bool // stdout is a terminal: show progress on stderr
	Scan            Scanner
	Clean           QuickCleaner
	Recommendations Recommender
	Duplicates      func(minSize int64) DuplicateFinder
	Disk            DiskUsage
	// Lock is held while items move to the Trash, so the CLI never cleans
	// while the app does. Optional.
	Lock autoclean.ProcessLock
}

type command struct {
	// order sorts the commands in the help.
	order   int
	name    string
	summary string
	help    string
	run     func(ctx context.Context, c *cli, args []string) int
}

type cli struct {
	Deps
}

// registry holds the commands; each command file registers its own.
var registry []command

func register(c command) { registry = append(registry, c) }

func init() {
	register(command{60, "version", "Print the version", versionHelp, runVersion})
	register(command{70, "help", "Show help for a command", helpHelp, nil})
}

func commands() []command {
	out := append([]command{}, registry...)
	sort.Slice(out, func(i, j int) bool { return out[i].order < out[j].order })
	return out
}

func lookup(name string) (command, bool) {
	for _, c := range commands() {
		if c.name == name {
			return c, true
		}
	}
	return command{}, false
}

// Run executes the command line args (without the program name) and returns
// the process exit code.
func Run(ctx context.Context, d Deps, args []string) int {
	c := &cli{Deps: d}
	if len(args) == 0 {
		fmt.Fprint(c.Stderr, mainHelp())
		return ExitUsage
	}
	name, rest := args[0], args[1:]
	switch name {
	case "help", "-h", "--help":
		return c.help(rest)
	case "-v", "--version":
		name = "version"
	}
	cmd, ok := lookup(name)
	if !ok {
		return c.usageError("", fmt.Sprintf("unknown command %q", name))
	}
	return cmd.run(ctx, c, rest)
}

func (c *cli) help(args []string) int {
	switch len(args) {
	case 0:
		fmt.Fprint(c.Stdout, mainHelp())
		return ExitOK
	case 1:
		cmd, ok := lookup(args[0])
		if !ok {
			return c.usageError("", fmt.Sprintf("unknown command %q", args[0]))
		}
		fmt.Fprint(c.Stdout, cmd.help)
		return ExitOK
	default:
		return c.usageError("help", "too many arguments")
	}
}

// usageError reports a usage problem and returns ExitUsage.
func (c *cli) usageError(cmd, msg string) int {
	if cmd == "" {
		fmt.Fprintf(c.Stderr, "desahogo: %s\nRun \"desahogo help\" for usage.\n", msg)
	} else {
		fmt.Fprintf(c.Stderr, "desahogo %s: %s\nRun \"desahogo help %s\" for usage.\n", cmd, msg, cmd)
	}
	return ExitUsage
}

// fail reports a runtime error and returns ExitError.
func (c *cli) fail(cmd string, err error) int {
	if errors.Is(err, context.Canceled) {
		fmt.Fprintf(c.Stderr, "desahogo %s: interrupted\n", cmd)
	} else {
		fmt.Fprintf(c.Stderr, "desahogo %s: %v\n", cmd, err)
	}
	return ExitError
}

// parse parses flags that may appear before, between or after positional
// arguments. It returns the positional arguments, or an exit code when done.
func (c *cli) parse(fs *flag.FlagSet, args []string) ([]string, int, bool) {
	fs.SetOutput(io.Discard)
	var positional []string
	for {
		err := fs.Parse(args)
		if errors.Is(err, flag.ErrHelp) {
			cmd, _ := lookup(fs.Name())
			fmt.Fprint(c.Stdout, cmd.help)
			return nil, ExitOK, false
		}
		if err != nil {
			return nil, c.usageError(fs.Name(), err.Error()), false
		}
		rest := fs.Args()
		if len(rest) == 0 {
			return positional, 0, true
		}
		if rest[0] == "--" {
			return append(positional, rest[1:]...), 0, true
		}
		positional = append(positional, rest[0])
		args = rest[1:]
	}
}

func (c *cli) printJSON(v any) int {
	enc := json.NewEncoder(c.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		fmt.Fprintf(c.Stderr, "desahogo: %v\n", err)
		return ExitError
	}
	return ExitOK
}

// progress writes a transient progress line to stderr when interactive.
func (c *cli) progress(enabled bool, line string) {
	if enabled {
		fmt.Fprintf(c.Stderr, "\r\033[K%s", line)
	}
}

// endProgress clears the progress line.
func (c *cli) endProgress(enabled bool) {
	if enabled {
		fmt.Fprint(c.Stderr, "\r\033[K")
	}
}

// pretty shortens paths inside the home folder to ~.
func (c *cli) pretty(path string) string {
	home := filepath.Clean(c.Home)
	if c.Home == "" || home == "/" {
		return path
	}
	if path == home {
		return "~"
	}
	if strings.HasPrefix(path, home+"/") {
		return "~" + path[len(home):]
	}
	return path
}

// hold takes the process lock for a cleanup. release is never nil on success.
func (c *cli) hold() (release func(), err error) {
	if c.Lock == nil {
		return func() {}, nil
	}
	return c.Lock.TryLock()
}

func runVersion(_ context.Context, c *cli, args []string) int {
	fs := flag.NewFlagSet("version", flag.ContinueOnError)
	pos, code, ok := c.parse(fs, args)
	if !ok {
		return code
	}
	if len(pos) > 0 {
		return c.usageError("version", "unexpected argument "+strconv.Quote(pos[0]))
	}
	fmt.Fprintf(c.Stdout, "desahogo %s\n", c.Version)
	return ExitOK
}

// countOf formats a count with its noun: "1 item", "3 items".
func countOf(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return formatCount(int64(n)) + " " + noun + "s"
}

// formatCount formats an integer with thousands separators: 1,234,567.
func formatCount(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}
