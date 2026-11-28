package cli

import (
	"context"
	"flag"
	"fmt"
	"strconv"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/scan"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/settings"
)

func init() {
	register(command{10, "scan", "Scan the disk and summarize the space by category", scanHelp, runScan})
	register(command{50, "free", "Show the free space of the startup disk", freeHelp, runFree})
}

const scanHelp = `Scan the disk and summarize the space by category.

Usage:
  desahogo scan [--json] [--top N] [path ...]

Scans the startup disk (/) or the given paths, then prints the size of every
category and the largest files. While it runs in a terminal, a progress line
is shown on stderr. Read-only.

Options:
  --json     Print the full scan result as JSON
  --top N    Number of largest files to list (default 10)

Examples:
  desahogo scan
  desahogo scan --top 25 ~/Library
  desahogo scan --json > scan.json
`

const freeHelp = `Show the free space of the startup disk.

Usage:
  desahogo free [--json]

Options:
  --json    Print the path, total and free bytes as JSON

Examples:
  desahogo free
`

// size formats bytes the way the app does in English: "56.2 GB".
func size(b int64) string { return settings.FormatBytes(b, "en") }

func runScan(ctx context.Context, c *cli, args []string) int {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "")
	top := fs.Int("top", 10, "")
	roots, code, ok := c.parse(fs, args)
	if !ok {
		return code
	}
	if *top < 0 {
		return c.usageError("scan", "--top must be 0 or more")
	}
	if len(roots) == 0 {
		roots = c.Roots
	}

	show := c.IsTerminal && !*asJSON
	res, err := c.Scan.Scan(ctx, roots, func(p scan.ScanProgress) {
		if !p.Done {
			c.progress(show, fmt.Sprintf("Scanning… %s files, %s", formatCount(p.Files), size(p.Bytes)))
		}
	})
	c.endProgress(show)
	if err != nil {
		return c.fail("scan", err)
	}
	if *asJSON {
		return c.printJSON(res)
	}

	r := res.Report
	duration := (time.Duration(res.DurationMs) * time.Millisecond).Round(100 * time.Millisecond)
	fmt.Fprintf(c.Stdout, "Scanned %s files (%s) in %s", formatCount(r.TotalFiles), size(r.TotalBytes), duration)
	if res.Errors > 0 {
		fmt.Fprintf(c.Stdout, ", %s unreadable", formatCount(res.Errors))
	}
	fmt.Fprintln(c.Stdout)

	if len(r.Categories) > 0 {
		fmt.Fprintln(c.Stdout, "\nBy category")
		for _, cat := range r.Categories {
			if cat.Bytes == 0 {
				continue
			}
			fmt.Fprintf(c.Stdout, "  %-22s %10s  %s files\n", cat.Name, size(cat.Bytes), formatCount(cat.Files))
		}
	}
	files := r.LargestFiles
	if len(files) > *top {
		files = files[:*top]
	}
	if len(files) > 0 {
		fmt.Fprintln(c.Stdout, "\nLargest files")
		for _, it := range files {
			fmt.Fprintf(c.Stdout, "  %10s  %s\n", size(it.Bytes), c.pretty(it.Path))
		}
	}
	return ExitOK
}

func runFree(_ context.Context, c *cli, args []string) int {
	fs := flag.NewFlagSet("free", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "")
	pos, code, ok := c.parse(fs, args)
	if !ok {
		return code
	}
	if len(pos) > 0 {
		return c.usageError("free", "unexpected argument "+strconv.Quote(pos[0]))
	}
	total, free, err := c.Disk.Usage(c.DiskPath)
	if err != nil {
		return c.fail("free", err)
	}
	if *asJSON {
		return c.printJSON(struct {
			Path       string `json:"path"`
			TotalBytes int64  `json:"totalBytes"`
			FreeBytes  int64  `json:"freeBytes"`
		}{c.DiskPath, total, free})
	}
	pct := int64(0)
	if total > 0 {
		pct = free * 100 / total
	}
	fmt.Fprintf(c.Stdout, "Startup disk: %s free of %s (%d%% free)\n", size(free), size(total), pct)
	return ExitOK
}
