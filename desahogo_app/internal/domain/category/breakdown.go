package category

import (
	"container/heap"
	"path/filepath"
	"sort"
)

// Item is one entry in a top-items list: a single file or an aggregated group.
type Item struct {
	Path    string `json:"path"`
	Name    string `json:"name"`
	Bytes   int64  `json:"bytes"`
	Files   int64  `json:"files"`
	IsGroup bool   `json:"isGroup"`
}

// CategoryUsage is the aggregated usage of one category.
type CategoryUsage struct {
	Category
	Bytes    int64  `json:"bytes"`
	Files    int64  `json:"files"`
	TopItems []Item `json:"topItems"`
}

// Report is the result of aggregating a scan.
type Report struct {
	TotalBytes   int64           `json:"totalBytes"`
	TotalFiles   int64           `json:"totalFiles"`
	Categories   []CategoryUsage `json:"categories"`
	LargestFiles []Item          `json:"largestFiles"`
}

type groupAcc struct {
	bytes int64
	files int64
}

type categoryAcc struct {
	bytes  int64
	files  int64
	groups map[string]*groupAcc
	files1 *itemHeap // single files (group == path), bounded
}

// Breakdown aggregates classified files. It is NOT safe for concurrent use;
// feed it from a single goroutine.
type Breakdown struct {
	topN    int
	cats    map[CategoryID]*categoryAcc
	largest *itemHeap
	total   int64
	files   int64
}

// NewBreakdown creates an aggregator keeping topN items per category and
// topN largest files overall.
func NewBreakdown(topN int) *Breakdown {
	if topN < 1 {
		topN = 1
	}
	return &Breakdown{topN: topN, cats: map[CategoryID]*categoryAcc{}, largest: &itemHeap{}}
}

// Add records one file of the given size.
func (b *Breakdown) Add(c Classification, path string, size int64) {
	acc := b.cats[c.Category]
	if acc == nil {
		acc = &categoryAcc{groups: map[string]*groupAcc{}, files1: &itemHeap{}}
		b.cats[c.Category] = acc
	}
	acc.bytes += size
	acc.files++
	b.total += size
	b.files++

	file := Item{Path: path, Name: filepath.Base(path), Bytes: size, Files: 1}
	pushBounded(b.largest, file, b.topN)

	if c.Group == "" || c.Group == path {
		pushBounded(acc.files1, file, b.topN)
		return
	}
	g := acc.groups[c.Group]
	if g == nil {
		g = &groupAcc{}
		acc.groups[c.Group] = g
	}
	g.bytes += size
	g.files++
}

// CategoryBytes is the running size of one category, used for live progress.
type CategoryBytes struct {
	ID    CategoryID `json:"id"`
	Bytes int64      `json:"bytes"`
}

// Totals returns the non-empty categories and their sizes, largest first.
// It is cheap enough to call on every progress event.
func (b *Breakdown) Totals() []CategoryBytes {
	out := make([]CategoryBytes, 0, len(b.cats))
	for id, acc := range b.cats {
		if acc.bytes > 0 {
			out = append(out, CategoryBytes{ID: id, Bytes: acc.bytes})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Bytes != out[j].Bytes {
			return out[i].Bytes > out[j].Bytes
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Report builds an immutable snapshot of the aggregation.
func (b *Breakdown) Report() Report {
	r := Report{TotalBytes: b.total, TotalFiles: b.files}
	for _, meta := range categories {
		u := CategoryUsage{Category: meta, TopItems: []Item{}}
		if acc := b.cats[meta.ID]; acc != nil {
			u.Bytes, u.Files = acc.bytes, acc.files
			u.TopItems = topItems(acc, b.topN)
		}
		r.Categories = append(r.Categories, u)
	}
	sort.SliceStable(r.Categories, func(i, j int) bool { return r.Categories[i].Bytes > r.Categories[j].Bytes })
	r.LargestFiles = sortedDesc(*b.largest)
	return r
}

func topItems(acc *categoryAcc, n int) []Item {
	items := append([]Item{}, *acc.files1...)
	for path, g := range acc.groups {
		items = append(items, Item{Path: path, Name: filepath.Base(path), Bytes: g.bytes, Files: g.files, IsGroup: true})
	}
	items = sortedDesc(items)
	if len(items) > n {
		items = items[:n]
	}
	return items
}

func sortedDesc(items []Item) []Item {
	out := append([]Item{}, items...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Bytes != out[j].Bytes {
			return out[i].Bytes > out[j].Bytes
		}
		return out[i].Path < out[j].Path
	})
	return out
}

func pushBounded(h *itemHeap, it Item, n int) {
	if h.Len() < n {
		heap.Push(h, it)
		return
	}
	if (*h)[0].Bytes < it.Bytes {
		(*h)[0] = it
		heap.Fix(h, 0)
	}
}

// itemHeap is a min-heap by Bytes.
type itemHeap []Item

func (h itemHeap) Len() int           { return len(h) }
func (h itemHeap) Less(i, j int) bool { return h[i].Bytes < h[j].Bytes }
func (h itemHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *itemHeap) Push(x any)        { *h = append(*h, x.(Item)) }
func (h *itemHeap) Pop() any {
	old := *h
	it := old[len(old)-1]
	*h = old[:len(old)-1]
	return it
}
