package domain_test

import (
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

func TestBreakdownAggregatesTotalsPerCategory(t *testing.T) {
	b := domain.NewBreakdown(3)
	b.Add(domain.Classification{Category: domain.CategoryCaches, Group: "/c/a"}, "/c/a/1", 100)
	b.Add(domain.Classification{Category: domain.CategoryCaches, Group: "/c/a"}, "/c/a/2", 50)
	b.Add(domain.Classification{Category: domain.CategoryVideos, Group: "/v.mov"}, "/v.mov", 1000)

	r := b.Report()
	if r.TotalBytes != 1150 || r.TotalFiles != 3 {
		t.Fatalf("totals = %d bytes / %d files, want 1150 / 3", r.TotalBytes, r.TotalFiles)
	}
	caches := findCategory(t, r, domain.CategoryCaches)
	if caches.Bytes != 150 || caches.Files != 2 {
		t.Fatalf("caches = %d / %d, want 150 / 2", caches.Bytes, caches.Files)
	}
	if len(caches.TopItems) != 1 || caches.TopItems[0].Path != "/c/a" || caches.TopItems[0].Bytes != 150 || !caches.TopItems[0].IsGroup || caches.TopItems[0].Files != 2 {
		t.Fatalf("caches top items = %+v", caches.TopItems)
	}
	if r.Categories[0].ID != domain.CategoryVideos {
		t.Fatalf("categories must be sorted by size desc, first = %s", r.Categories[0].ID)
	}
}

func TestBreakdownKeepsOnlyTopNItemsBySize(t *testing.T) {
	b := domain.NewBreakdown(2)
	for i, size := range []int64{5, 50, 20, 40, 1} {
		p := string(rune('a' + i))
		b.Add(domain.Classification{Category: domain.CategoryOther, Group: p}, p, size)
	}
	other := findCategory(t, b.Report(), domain.CategoryOther)
	if len(other.TopItems) != 2 || other.TopItems[0].Bytes != 50 || other.TopItems[1].Bytes != 40 {
		t.Fatalf("top items = %+v, want sizes [50 40]", other.TopItems)
	}
	if other.TopItems[0].IsGroup {
		t.Fatalf("a single file must not be reported as a group")
	}
	r := b.Report()
	if len(r.LargestFiles) != 2 || r.LargestFiles[0].Bytes != 50 {
		t.Fatalf("largest files = %+v", r.LargestFiles)
	}
}

func TestBreakdownReportsEmptyCategoriesWithZero(t *testing.T) {
	r := domain.NewBreakdown(5).Report()
	if len(r.Categories) != len(domain.AllCategories()) {
		t.Fatalf("want every category in report, got %d", len(r.Categories))
	}
}

func findCategory(t *testing.T, r domain.Report, id domain.CategoryID) domain.CategoryUsage {
	t.Helper()
	for _, c := range r.Categories {
		if c.ID == id {
			return c
		}
	}
	t.Fatalf("category %s not found", id)
	return domain.CategoryUsage{}
}

func TestBreakdownTotalsListsOnlyNonEmptyCategoriesBySize(t *testing.T) {
	b := domain.NewBreakdown(3)
	b.Add(domain.Classification{Category: domain.CategoryLogs, Group: "/l"}, "/l", 10)
	b.Add(domain.Classification{Category: domain.CategoryApps, Group: "/a"}, "/a", 90)
	b.Add(domain.Classification{Category: domain.CategoryLogs, Group: "/l2"}, "/l2", 5)
	got := b.Totals()
	if len(got) != 2 || got[0].ID != domain.CategoryApps || got[0].Bytes != 90 || got[1].ID != domain.CategoryLogs || got[1].Bytes != 15 {
		t.Fatalf("totals = %+v", got)
	}
}
