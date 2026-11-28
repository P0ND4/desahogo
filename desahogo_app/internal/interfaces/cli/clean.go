package cli

import (
	"context"
	"flag"
	"fmt"
	"strconv"
	"strings"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/clean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
)

func init() {
	register(command{20, "clean", "Preview or run the quick clean (moves items to the Trash)", cleanHelp, runClean})
}

const cleanHelp = `Preview or run the quick clean.

Usage:
  desahogo clean [--dry-run] [--yes] [--target id,...] [--json]

Quick clean empties caches and logs that apps and tools rebuild on demand by
moving their contents to the Trash. By default it is a dry run that lists what
would move and the total. Items are moved only with --yes. If any item could
not be moved, what moved is still reported and the exit code is 1. While the
Desahogo app is cleaning, --yes is refused ("Desahogo is busy with another
cleanup") and the exit code is 1.

Options:
  --dry-run          Only list what would move (the default)
  --yes              Move the items to the Trash
  --target id,...    Only these targets (default: all). Targets:
                     user_caches, user_logs, xcode_derived, simulator_cache,
                     npm_cache, gradle_cache
  --json             Print the preview or the result as JSON

Examples:
  desahogo clean
  desahogo clean --target user_caches,npm_cache
  desahogo clean --yes
`

func runClean(ctx context.Context, c *cli, args []string) int {
	fs := flag.NewFlagSet("clean", flag.ContinueOnError)
	dryRun := fs.Bool("dry-run", false, "")
	yes := fs.Bool("yes", false, "")
	targetList := fs.String("target", "", "")
	asJSON := fs.Bool("json", false, "")
	pos, code, ok := c.parse(fs, args)
	if !ok {
		return code
	}
	if len(pos) > 0 {
		return c.usageError("clean", "unexpected argument "+strconv.Quote(pos[0]))
	}
	if *dryRun && *yes {
		return c.usageError("clean", "--dry-run and --yes cannot be used together")
	}

	preview, err := c.Clean.Preview(ctx)
	if err != nil {
		return c.fail("clean", err)
	}
	selected, msg := selectTargets(preview, *targetList)
	if msg != "" {
		return c.usageError("clean", msg)
	}

	if !*yes {
		if *asJSON {
			return c.printJSON(selected)
		}
		fmt.Fprintln(c.Stdout, "Quick clean (dry run): nothing was moved.")
		for _, t := range selected.Targets {
			fmt.Fprintf(c.Stdout, "  %-18s %10s  %6s items  %s\n", t.Name, size(t.Bytes), formatCount(int64(t.Items)), c.pretty(t.Path))
		}
		fmt.Fprintf(c.Stdout, "Total: %s would move to the Trash.\n", size(selected.TotalBytes))
		hint := "desahogo clean --yes"
		if *targetList != "" {
			hint += " --target " + *targetList
		}
		fmt.Fprintf(c.Stdout, "Run \"%s\" to move these items to the Trash.\n", hint)
		return ExitOK
	}

	ids := make([]string, 0, len(selected.Targets))
	for _, t := range selected.Targets {
		ids = append(ids, t.ID)
	}
	release, err := c.hold()
	if err != nil {
		return c.fail("clean", err)
	}
	res, err := c.Clean.Run(ctx, ids)
	release()
	if err != nil {
		return c.fail("clean", err)
	}
	if *asJSON {
		return failedIf(c.printJSON(res), len(res.Failures))
	}
	c.reportMoved(res.MovedItems, res.MovedBytes, res.Failures)
	return failedIf(ExitOK, len(res.Failures))
}

// failedIf turns a successful exit code into ExitError when some items could
// not be moved; what did move was already reported.
func failedIf(code, failures int) int {
	if code == ExitOK && failures > 0 {
		return ExitError
	}
	return code
}

// selectTargets keeps the targets named in list (comma separated), or all of
// them when list is empty. It returns a usage message for an unknown target.
func selectTargets(p clean.CleanPreview, list string) (clean.CleanPreview, string) {
	if strings.TrimSpace(list) == "" {
		return p, ""
	}
	byID := map[string]clean.TargetPreview{}
	known := make([]string, 0, len(p.Targets))
	for _, t := range p.Targets {
		byID[t.ID] = t
		known = append(known, t.ID)
	}
	out := clean.CleanPreview{Targets: []clean.TargetPreview{}}
	seen := map[string]bool{}
	for _, id := range strings.Split(list, ",") {
		id = strings.TrimSpace(id)
		t, ok := byID[id]
		if !ok {
			return clean.CleanPreview{}, fmt.Sprintf("unknown target %q (targets: %s)", id, strings.Join(known, ", "))
		}
		if !seen[id] {
			seen[id] = true
			out.Targets = append(out.Targets, t)
			out.TotalBytes += t.Bytes
		}
	}
	return out, ""
}

// reportMoved prints what moved to the Trash and, on stderr, what could not.
func (c *cli) reportMoved(items int, bytes int64, failures []ports.CleanFailure) {
	fmt.Fprintf(c.Stdout, "Moved %s (%s) to the Trash.\n", countOf(items, "item"), size(bytes))
	if len(failures) == 0 {
		return
	}
	fmt.Fprintf(c.Stderr, "%s could not be moved:\n", countOf(len(failures), "item"))
	for _, f := range failures {
		fmt.Fprintf(c.Stderr, "  %s: %s\n", c.pretty(f.Path), f.Reason)
	}
}
