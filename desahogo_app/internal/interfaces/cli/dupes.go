package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"

	dupapp "github.com/P0ND4/desahogo/desahogo_app/internal/application/duplicates"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/duplicates"
)

func init() {
	register(command{40, "dupes", "Find duplicate files in your home folder (read-only)", dupesHelp, runDupes})
}

const dupesHelp = `Find duplicate files in your home folder.

Usage:
  desahogo dupes [--min-size SIZE] [--top N] [--json]

Compares files by size, then by content (SHA-256), and lists the groups of
identical files with the space the extra copies waste. Read-only: use the app
to choose which copies to move to the Trash.

Options:
  --min-size SIZE   Smallest file to compare, like 500KB, 1MB or 2GB
                    (default 1 MiB)
  --top N           Number of groups to list (default 10)
  --json            Print the full report as JSON

Examples:
  desahogo dupes
  desahogo dupes --min-size 100MB --top 5
`

func runDupes(ctx context.Context, c *cli, args []string) int {
	fs := flag.NewFlagSet("dupes", flag.ContinueOnError)
	minSizeText := fs.String("min-size", "", "")
	top := fs.Int("top", 10, "")
	asJSON := fs.Bool("json", false, "")
	pos, code, ok := c.parse(fs, args)
	if !ok {
		return code
	}
	if len(pos) > 0 {
		return c.usageError("dupes", "unexpected argument "+strconv.Quote(pos[0]))
	}
	if *top < 0 {
		return c.usageError("dupes", "--top must be 0 or more")
	}
	minSize := duplicates.DuplicateMinBytes
	if *minSizeText != "" {
		n, err := parseSize(*minSizeText)
		if err != nil {
			return c.usageError("dupes", err.Error())
		}
		minSize = n
	}

	show := c.IsTerminal && !*asJSON
	rep, err := c.Duplicates(minSize).Scan(ctx, func(p dupapp.DuplicateProgress) {
		c.progress(show, fmt.Sprintf("Looking for duplicates… %s files examined", formatCount(p.FilesExamined)))
	})
	c.endProgress(show)
	if err != nil {
		return c.fail("dupes", err)
	}
	if *asJSON {
		return c.printJSON(rep)
	}

	noun := "groups"
	if len(rep.Groups) == 1 {
		noun = "group"
	}
	fmt.Fprintf(c.Stdout, "%d %s of duplicates, %s wasted (%s files examined)\n",
		len(rep.Groups), noun, size(rep.TotalWastedBytes), formatCount(rep.FilesExamined))
	groups := rep.Groups
	if len(groups) > *top {
		groups = groups[:*top]
	}
	for _, g := range groups {
		fmt.Fprintf(c.Stdout, "\n%d copies of %s (%s wasted)\n", len(g.Files), size(g.Bytes), size(g.WastedBytes))
		for _, f := range g.Files {
			suffix := ""
			if f.Keep {
				suffix = " (keep)"
			}
			fmt.Fprintf(c.Stdout, "  %s%s\n", c.pretty(f.Path), suffix)
		}
	}
	fmt.Fprintln(c.Stdout, "\nThis report is read-only: choose which copies to move to the Trash in the app.")
	return ExitOK
}

var sizeUnits = map[string]float64{
	"": 1, "B": 1,
	"KB": 1e3, "MB": 1e6, "GB": 1e9, "TB": 1e12,
	"KIB": 1 << 10, "MIB": 1 << 20, "GIB": 1 << 30, "TIB": 1 << 40,
}

// parseSize parses a positive size like 500KB, 1.5GB or 1MiB (decimal units,
// as the app shows them; KiB/MiB/GiB are binary).
func parseSize(s string) (int64, error) {
	text := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), " ", ""))
	i := len(text)
	for i > 0 && (text[i-1] < '0' || text[i-1] > '9') && text[i-1] != '.' {
		i--
	}
	mult, ok := sizeUnits[text[i:]]
	n, err := strconv.ParseFloat(text[:i], 64)
	if !ok || err != nil || n <= 0 {
		return 0, errors.New("invalid size " + strconv.Quote(s) + " (use a size like 500KB, 1MB or 2GB)")
	}
	return int64(n * mult), nil
}
