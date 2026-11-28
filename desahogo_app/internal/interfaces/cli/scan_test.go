package cli

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

type fakeScanner struct {
	res      application.ScanResult
	err      error
	progress []application.ScanProgress
	roots    []string
	calls    int
}

func (f *fakeScanner) Scan(_ context.Context, roots []string, cb func(application.ScanProgress)) (application.ScanResult, error) {
	f.calls++
	f.roots = roots
	for _, p := range f.progress {
		cb(p)
	}
	return f.res, f.err
}

type fakeDisk struct {
	total, free int64
	err         error
	path        string
}

func (f *fakeDisk) Usage(path string) (int64, int64, error) {
	f.path = path
	return f.total, f.free, f.err
}

// run executes the CLI against d and returns the exit code, stdout and stderr.

func sampleScan() application.ScanResult {
	return application.ScanResult{
		Report: domain.Report{
			TotalBytes: 3_500_000_000,
			TotalFiles: 1234,
			Categories: []domain.CategoryUsage{
				{Category: domain.Category{ID: "apps", Name: "Applications"}, Bytes: 2_500_000_000, Files: 1000},
				{Category: domain.Category{ID: "caches", Name: "Caches"}, Bytes: 1_000_000_000, Files: 234},
			},
			LargestFiles: []domain.Item{
				{Path: "/Users/test/Movies/a.mov", Name: "a.mov", Bytes: 900_000_000},
				{Path: "/Users/test/b.iso", Name: "b.iso", Bytes: 500_000_000},
				{Path: "/Library/c.pkg", Name: "c.pkg", Bytes: 100_000_000},
			},
		},
		Errors:     7,
		DurationMs: 4200,
		Roots:      []string{"/"},
	}
}

func TestFreeShowsStartupDisk(t *testing.T) {
	disk := &fakeDisk{total: 500_000_000_000, free: 120_300_000_000}
	code, out, _ := run(t, Deps{Disk: disk, DiskPath: "/"}, "free")
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	if disk.path != "/" {
		t.Fatalf("measured %q, want /", disk.path)
	}
	want := "Startup disk: 120 GB free of 500 GB (24% free)\n"
	if out != want {
		t.Fatalf("out = %q, want %q", out, want)
	}
}

func TestFreeJSON(t *testing.T) {
	disk := &fakeDisk{total: 1000, free: 250}
	code, out, _ := run(t, Deps{Disk: disk, DiskPath: "/"}, "free", "--json")
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("invalid JSON %q: %v", out, err)
	}
	if got["path"] != "/" || got["totalBytes"] != float64(1000) || got["freeBytes"] != float64(250) {
		t.Fatalf("got %v", got)
	}
}

func TestFreeErrorExits1(t *testing.T) {
	code, _, errOut := run(t, Deps{Disk: &fakeDisk{err: errors.New("boom")}, DiskPath: "/"}, "free")
	if code != ExitError || !strings.Contains(errOut, "boom") {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
}

func TestBadFlagExits2(t *testing.T) {
	code, _, errOut := run(t, Deps{Scan: &fakeScanner{}}, "scan", "--bogus")
	if code != ExitUsage || !strings.Contains(errOut, "desahogo help scan") {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
}

func TestScanSummary(t *testing.T) {
	sc := &fakeScanner{res: sampleScan()}
	code, out, errOut := run(t, Deps{Scan: sc, Roots: []string{"/"}}, "scan", "--top", "2")
	if code != ExitOK {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	if len(sc.roots) != 1 || sc.roots[0] != "/" {
		t.Fatalf("roots = %v", sc.roots)
	}
	for _, want := range []string{
		"Scanned 1,234 files (3.5 GB) in 4.2s, 7 unreadable",
		"Applications", "2.5 GB", "1,000 files",
		"Caches", "1 GB",
		"~/Movies/a.mov", "900 MB", "~/b.iso",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output misses %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "c.pkg") {
		t.Fatalf("--top 2 must keep two largest files:\n%s", out)
	}
}

func TestScanPathArgumentsOverrideRoots(t *testing.T) {
	sc := &fakeScanner{res: sampleScan()}
	code, _, _ := run(t, Deps{Scan: sc, Roots: []string{"/"}}, "scan", "/tmp/a", "--json", "/tmp/b")
	if code != ExitOK || strings.Join(sc.roots, ",") != "/tmp/a,/tmp/b" {
		t.Fatalf("code=%d roots=%v", code, sc.roots)
	}
}

func TestScanJSON(t *testing.T) {
	sc := &fakeScanner{res: sampleScan()}
	code, out, _ := run(t, Deps{Scan: sc, Roots: []string{"/"}}, "scan", "--json")
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, out)
	}
	for _, k := range []string{"report", "errors", "durationMs", "roots"} {
		if _, ok := got[k]; !ok {
			t.Fatalf("JSON misses %q: %v", k, got)
		}
	}
	rep := got["report"].(map[string]any)
	if rep["totalBytes"] != float64(3_500_000_000) || len(rep["categories"].([]any)) != 2 {
		t.Fatalf("report = %v", rep)
	}
}

func TestScanProgressOnlyOnTerminal(t *testing.T) {
	progress := []application.ScanProgress{{Files: 5000, Bytes: 2_000_000}, {Files: 6000, Done: true}}
	_, _, errOut := run(t, Deps{Scan: &fakeScanner{res: sampleScan(), progress: progress}, Roots: []string{"/"}, IsTerminal: true}, "scan")
	if !strings.Contains(errOut, "Scanning… 5,000 files, 2 MB") {
		t.Fatalf("terminal: stderr = %q", errOut)
	}
	_, _, errOut = run(t, Deps{Scan: &fakeScanner{res: sampleScan(), progress: progress}, Roots: []string{"/"}}, "scan")
	if errOut != "" {
		t.Fatalf("not a terminal: stderr = %q, want empty", errOut)
	}
	_, _, errOut = run(t, Deps{Scan: &fakeScanner{res: sampleScan(), progress: progress}, Roots: []string{"/"}, IsTerminal: true}, "scan", "--json")
	if errOut != "" {
		t.Fatalf("--json: stderr = %q, want empty", errOut)
	}
}

func TestScanNegativeTopExits2(t *testing.T) {
	sc := &fakeScanner{}
	code, _, _ := run(t, Deps{Scan: sc, Roots: []string{"/"}}, "scan", "--top", "-1")
	if code != ExitUsage || sc.calls != 0 {
		t.Fatalf("code=%d calls=%d", code, sc.calls)
	}
}

func TestScanErrorExits1(t *testing.T) {
	code, _, errOut := run(t, Deps{Scan: &fakeScanner{err: errors.New("walk failed")}, Roots: []string{"/"}}, "scan")
	if code != ExitError || !strings.Contains(errOut, "walk failed") {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
}
