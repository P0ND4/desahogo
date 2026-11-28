package scan_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/scan"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/category"
)

type fakeWalker struct {
	files  map[string]int64
	errs   []string
	failed error
}

func (f *fakeWalker) Walk(ctx context.Context, roots []string, emit func(ports.FileRecord), onError func(string, error)) error {
	for p, s := range f.files {
		emit(ports.FileRecord{Path: p, Size: s})
	}
	for _, p := range f.errs {
		onError(p, errors.New("permission denied"))
	}
	return f.failed
}

func TestScanClassifiesAndAggregatesEveryFile(t *testing.T) {
	w := &fakeWalker{
		files: map[string]int64{
			"/Users/ana/Library/Caches/a/1": 300,
			"/Users/ana/Movies/x.mov":       2000,
			"/Users/ana/notes.weird":        5,
		},
		errs: []string{"/private/secret"},
	}
	now := time.Unix(1000, 0)
	clock := func() time.Time { now = now.Add(1500 * time.Millisecond); return now }
	svc := scan.NewScanService(w, category.NewClassifier("/Users/ana"), 10, clock)

	var progress []scan.ScanProgress
	res, err := svc.Scan(context.Background(), []string{"/"}, func(p scan.ScanProgress) { progress = append(progress, p) })
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Report.TotalBytes != 2305 || res.Report.TotalFiles != 3 {
		t.Fatalf("totals = %d / %d", res.Report.TotalBytes, res.Report.TotalFiles)
	}
	if res.Errors != 1 {
		t.Fatalf("errors = %d, want 1", res.Errors)
	}
	if res.DurationMs != 1500 {
		t.Fatalf("duration = %d, want 1500", res.DurationMs)
	}
	if res.Report.Categories[0].ID != category.CategoryVideos {
		t.Fatalf("largest category = %s", res.Report.Categories[0].ID)
	}
	if len(progress) == 0 {
		t.Fatalf("expected at least the final progress event")
	}
	last := progress[len(progress)-1]
	if !last.Done || last.Files != 3 || last.Bytes != 2305 || last.Errors != 1 {
		t.Fatalf("final progress = %+v", last)
	}
	got := map[category.CategoryID]int64{}
	for _, c := range last.Categories {
		got[c.ID] = c.Bytes
	}
	if got[category.CategoryVideos] != 2000 || got[category.CategoryCaches] != 300 || got[category.CategoryOther] != 5 || len(got) != 3 {
		t.Fatalf("progress categories = %+v, want videos 2000, caches 300, other 5", last.Categories)
	}
	if last.Categories[0].ID != category.CategoryVideos {
		t.Fatalf("progress categories must be sorted by size, got %+v", last.Categories)
	}
}

func TestScanPropagatesWalkerFailure(t *testing.T) {
	w := &fakeWalker{failed: context.Canceled}
	svc := scan.NewScanService(w, category.NewClassifier("/Users/ana"), 10, time.Now)
	if _, err := svc.Scan(context.Background(), []string{"/"}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}
