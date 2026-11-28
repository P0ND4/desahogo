package cli

import (
	"context"
	"flag"
	"fmt"
	"strconv"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/recommendations"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

func init() {
	register(command{30, "recommend", "List recommendations, or apply a Trash recommendation", recommendHelp, runRecommend})
}

const recommendHelp = `List recommendations, or apply a Trash recommendation.

Usage:
  desahogo recommend [--json]
  desahogo recommend apply <id> [--yes] [--json]

"recommend" analyzes developer tools, caches, old downloads, forgotten
projects and more, and lists what each recommendation would free. Read-only.

"recommend apply" applies a Trash recommendation: it moves the items selected
by default to the Trash, and only with --yes (without it, it lists them). If
any item could not be moved, what moved is still reported and the exit code
is 1. While the Desahogo app is cleaning, --yes is refused ("Desahogo is busy
with another cleanup") and the exit code is 1.
Recommendations that run a command or delete permanently are never run from
the command line: their exact command is printed so you can run it from the
app, where it can be confirmed. LM Studio models (lmstudio_models) all start
unselected, so they are not applied from the command line either: choose the
models to remove in the app.

Options:
  --json    Print the analysis or the result as JSON
  --yes     (apply) Move the items to the Trash

Examples:
  desahogo recommend
  desahogo recommend apply old_downloads
  desahogo recommend apply package_caches --yes
`

func runRecommend(ctx context.Context, c *cli, args []string) int {
	fs := flag.NewFlagSet("recommend", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "")
	yes := fs.Bool("yes", false, "")
	pos, code, ok := c.parse(fs, args)
	if !ok {
		return code
	}
	if len(pos) == 0 {
		if *yes {
			return c.usageError("recommend", "--yes needs \"recommend apply <id>\"")
		}
		return c.listRecommendations(ctx, *asJSON)
	}
	if pos[0] != "apply" {
		return c.usageError("recommend", "unknown subcommand "+strconv.Quote(pos[0]))
	}
	switch len(pos) {
	case 1:
		return c.usageError("recommend", "apply needs a recommendation id")
	case 2:
	default:
		return c.usageError("recommend", "unexpected argument "+strconv.Quote(pos[2]))
	}
	id := recommendation.RecommendationID(pos[1])
	known := false
	for _, k := range recommendation.AllRecommendationIDs() {
		known = known || k == id
	}
	if !known {
		return c.usageError("recommend", fmt.Sprintf("unknown recommendation %q", pos[1]))
	}
	if recommendation.NeedsItemChoice(id) {
		fmt.Fprintf(c.Stderr, "desahogo recommend: %s is not run from the command line: choose the models to remove in the app\n", id)
		return ExitError
	}
	return c.applyRecommendation(ctx, id, *yes, *asJSON)
}

func (c *cli) listRecommendations(ctx context.Context, asJSON bool) int {
	rep, err := c.Recommendations.Analyze(ctx)
	if err != nil {
		return c.fail("recommend", err)
	}
	if asJSON {
		return c.printJSON(rep)
	}
	fmt.Fprintf(c.Stdout, "Recommendations: about %s can be freed\n\n", size(rep.TotalBytes))
	for _, r := range rep.Recommendations {
		kind := "trash"
		if r.Kind != recommendation.KindTrash || recommendation.HasItemCommands(r.ID) {
			kind = "command"
			if r.Permanent {
				kind = "permanent command"
			}
		}
		var status string
		switch {
		case !r.Available:
			status = fmt.Sprintf("not available (%s)", r.Reason)
		case !r.Actionable:
			status = fmt.Sprintf("informational (%s)", r.Reason)
		case len(r.Items) > 0:
			status = countOf(len(r.Items), "item")
		default:
			status = "ready"
		}
		est := size(r.Bytes)
		if !r.Available {
			est = "-"
		}
		fmt.Fprintf(c.Stdout, "  %-24s %10s  %-18s %s\n", r.ID, est, kind, status)
	}
	fmt.Fprintln(c.Stdout, "\nApply a Trash recommendation with \"desahogo recommend apply <id>\" (add --yes to move the items).")
	return ExitOK
}

func (c *cli) applyRecommendation(ctx context.Context, id recommendation.RecommendationID, yes, asJSON bool) int {
	rep, err := c.Recommendations.Analyze(ctx)
	if err != nil {
		return c.fail("recommend", err)
	}
	var rec recommendations.Recommendation
	found := false
	for _, r := range rep.Recommendations {
		if r.ID == id {
			rec, found = r, true
		}
	}
	trashOnly := recommendation.KindOf(id) == recommendation.KindTrash && !recommendation.HasItemCommands(id)
	if !trashOnly {
		return c.refuseCommand(id, rec)
	}
	if !found || !rec.Available || !rec.Actionable {
		reason := recommendations.ReasonFailed
		if found && rec.Reason != "" {
			reason = rec.Reason
		}
		fmt.Fprintf(c.Stderr, "desahogo recommend: %s is not available (%s)\n", id, reason)
		return ExitError
	}

	var paths []string
	var bytes int64
	skipped := 0
	for _, it := range rec.Items {
		if it.Deselected {
			skipped++
			continue
		}
		paths = append(paths, it.Path)
		bytes += it.Bytes
	}
	if len(paths) == 0 {
		fmt.Fprintf(c.Stdout, "Nothing of %s is selected by default; choose items in the app.\n", id)
		return ExitOK
	}

	if !yes {
		fmt.Fprintf(c.Stdout, "%s (dry run): %s, %s would move to the Trash.\n", id, countOf(len(paths), "item"), size(bytes))
		for _, it := range rec.Items {
			if !it.Deselected {
				fmt.Fprintf(c.Stdout, "  %10s  %s\n", size(it.Bytes), c.pretty(it.Path))
			}
		}
		if skipped > 0 {
			noun := "items are"
			if skipped == 1 {
				noun = "item is"
			}
			fmt.Fprintf(c.Stdout, "%d more %s unselected by default and skipped; choose them in the app.\n", skipped, noun)
		}
		fmt.Fprintf(c.Stdout, "Run \"desahogo recommend apply %s --yes\" to move these items to the Trash.\n", id)
		return ExitOK
	}

	release, err := c.hold()
	if err != nil {
		return c.fail("recommend", err)
	}
	res, err := c.Recommendations.ApplyTrash(ctx, string(id), paths)
	release()
	if err != nil {
		return c.fail("recommend", err)
	}
	if asJSON {
		return failedIf(c.printJSON(res), len(res.Failures))
	}
	c.reportMoved(res.Items, res.FreedBytes, res.Failures)
	return failedIf(ExitOK, len(res.Failures))
}

// refuseCommand prints the exact commands of a command recommendation and
// refuses to run them: permanent actions are only confirmed in the app.
func (c *cli) refuseCommand(id recommendation.RecommendationID, rec recommendations.Recommendation) int {
	var cmds []string
	cmds = append(cmds, rec.Commands...)
	for _, it := range rec.Items {
		if it.Command != "" {
			cmds = append(cmds, it.Command)
		}
	}
	if len(cmds) > 0 {
		fmt.Fprintf(c.Stdout, "%s runs a command that deletes permanently:\n", id)
		for _, cmd := range cmds {
			fmt.Fprintf(c.Stdout, "  %s\n", cmd)
		}
	} else if rec.Reason != "" {
		fmt.Fprintf(c.Stdout, "%s is not available (%s).\n", id, rec.Reason)
	}
	fmt.Fprintf(c.Stderr, "desahogo recommend: %s is not run from the command line; run it from the app where it can be confirmed\n", id)
	return ExitError
}
