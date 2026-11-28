package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	dupapp "github.com/P0ND4/desahogo/desahogo_app/internal/application/duplicates"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/duplicates"
)

type fakeDupes struct {
	rep dupapp.DuplicatesReport
}

func (f *fakeDupes) Scan(_ context.Context, cb func(dupapp.DuplicateProgress)) (dupapp.DuplicatesReport, error) {
	cb(dupapp.DuplicateProgress{Phase: "hash", FilesExamined: 42})
	return f.rep, nil
}

func dupesDeps(minSize *int64) Deps {
	rep := dupapp.DuplicatesReport{
		TotalWastedBytes: 2_400_000_000,
		FilesExamined:    4567,
		Groups: []dupapp.DuplicateGroup{
			{ID: "g1", Bytes: 1_200_000_000, WastedBytes: 2_400_000_000, Files: []dupapp.DuplicateFile{
				{Path: "/Users/test/Movies/a.mov", Keep: true},
				{Path: "/Users/test/Desktop/a.mov"},
				{Path: "/Users/test/Downloads/a.mov"},
			}},
		},
	}
	return Deps{Duplicates: func(n int64) DuplicateFinder {
		*minSize = n
		return &fakeDupes{rep: rep}
	}}
}

func TestDupesReport(t *testing.T) {
	var minSize int64
	code, out, _ := run(t, dupesDeps(&minSize), "dupes")
	if code != ExitOK {
		t.Fatalf("code = %d", code)
	}
	if minSize != duplicates.DuplicateMinBytes {
		t.Fatalf("default min size = %d", minSize)
	}
	for _, want := range []string{"1 group", "2.4 GB wasted", "4,567 files", "3 copies of 1.2 GB",
		"~/Movies/a.mov (keep)", "~/Desktop/a.mov", "read-only"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output misses %q:\n%s", want, out)
		}
	}
}

func TestDupesMinSizeAndJSON(t *testing.T) {
	var minSize int64
	code, out, _ := run(t, dupesDeps(&minSize), "dupes", "--min-size", "100MB", "--json")
	if code != ExitOK || minSize != 100_000_000 {
		t.Fatalf("code=%d minSize=%d", code, minSize)
	}
	var rep dupapp.DuplicatesReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil || len(rep.Groups) != 1 {
		t.Fatalf("err=%v rep=%+v", err, rep)
	}
}

func TestDupesBadMinSizeExits2(t *testing.T) {
	var minSize int64
	code, _, _ := run(t, dupesDeps(&minSize), "dupes", "--min-size", "lots")
	if code != ExitUsage || minSize != 0 {
		t.Fatalf("code=%d minSize=%d", code, minSize)
	}
}

func TestParseSize(t *testing.T) {
	ok := map[string]int64{"1": 1, "500KB": 500_000, "1MB": 1_000_000, "1mb": 1_000_000, "2GB": 2_000_000_000,
		"1MiB": 1 << 20, "1.5GB": 1_500_000_000, "10 KB": 10_000}
	for in, want := range ok {
		if got, err := parseSize(in); err != nil || got != want {
			t.Fatalf("parseSize(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "lots", "-1MB", "0", "1XB"} {
		if _, err := parseSize(in); err == nil {
			t.Fatalf("parseSize(%q) succeeded", in)
		}
	}
}
