package application

import (
	"context"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

// progressEvery is the number of files between two progress notifications.
const progressEvery = 5000

// ScanProgress is reported while a scan runs and once more when it finishes.
type ScanProgress struct {
	Files       int64  `json:"files"`
	Bytes       int64  `json:"bytes"`
	Errors      int64  `json:"errors"`
	CurrentPath string `json:"currentPath"`
	Done        bool   `json:"done"`
	// Categories are the running sizes per category, largest first.
	Categories []domain.CategoryBytes `json:"categories"`
}

// ScanResult is the outcome of a full scan.
type ScanResult struct {
	Report     domain.Report `json:"report"`
	Errors     int64         `json:"errors"`
	DurationMs int64         `json:"durationMs"`
	Roots      []string      `json:"roots"`
}

// ScanService scans file trees and aggregates them by category.
type ScanService struct {
	walker     Walker
	classifier *domain.Classifier
	topN       int
	now        func() time.Time
}

// NewScanService wires the scan use case.
func NewScanService(w Walker, c *domain.Classifier, topN int, now func() time.Time) *ScanService {
	return &ScanService{walker: w, classifier: c, topN: topN, now: now}
}

// Scan walks the roots, classifying every regular file. onProgress may be nil.
func (s *ScanService) Scan(ctx context.Context, roots []string, onProgress func(ScanProgress)) (ScanResult, error) {
	if onProgress == nil {
		onProgress = func(ScanProgress) {}
	}
	start := s.now()
	b := domain.NewBreakdown(s.topN)
	var p ScanProgress

	emit := func(r FileRecord) {
		b.Add(s.classifier.Classify(r.Path), r.Path, r.Size)
		p.Files++
		p.Bytes += r.Size
		if p.Files%progressEvery == 0 {
			p.CurrentPath = r.Path
			p.Categories = b.Totals()
			onProgress(p)
		}
	}
	onError := func(string, error) { p.Errors++ }

	if err := s.walker.Walk(ctx, roots, emit, onError); err != nil {
		return ScanResult{}, err
	}

	p.Done = true
	p.CurrentPath = ""
	p.Categories = b.Totals()
	onProgress(p)

	return ScanResult{
		Report:     b.Report(),
		Errors:     p.Errors,
		DurationMs: s.now().Sub(start).Milliseconds(),
		Roots:      roots,
	}, nil
}
