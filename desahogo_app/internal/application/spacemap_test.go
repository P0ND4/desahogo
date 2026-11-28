package application_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

const mapHome = "/Users/ana"

func scanIntoMap(t *testing.T, files map[string]int64, maxChildren int) *application.SpaceMapService {
	t.Helper()
	c := domain.NewClassifier(mapHome)
	m := application.NewSpaceMapService(c, maxChildren)
	svc := application.NewScanService(&fakeWalker{files: files}, c, 10, time.Now).WithSpaceMap(m)
	if _, err := svc.Scan(context.Background(), []string{"/"}, nil); err != nil {
		t.Fatalf("scan: %v", err)
	}
	return m
}

func childByName(t *testing.T, f application.SpaceFolder, name string) application.SpaceItem {
	t.Helper()
	for _, c := range f.Children {
		if c.Name == name && c.Kind == application.SpaceItemFolder {
			return c
		}
	}
	t.Fatalf("no folder child %q in %s: %+v", name, f.Path, f.Children)
	return application.SpaceItem{}
}

func childOfKind(f application.SpaceFolder, kind application.SpaceItemKind) (application.SpaceItem, bool) {
	for _, c := range f.Children {
		if c.Kind == kind {
			return c, true
		}
	}
	return application.SpaceItem{}, false
}

var sampleFiles = map[string]int64{
	"/Users/ana/Movies/trip/a.mov":        5000,
	"/Users/ana/Movies/trip/b.mov":        3000,
	"/Users/ana/Movies/c.mov":             1000,
	"/Users/ana/Documents/deep/x/y/z.pdf": 700,
	"/Users/ana/notes.txt":                40,
	"/Applications/Foo.app/Contents/bin":  2500,
	"/rootfile":                           7,
}

func TestSpaceMapPropagatesSizesUpToTheRoot(t *testing.T) {
	m := scanIntoMap(t, sampleFiles, 80)

	root, err := m.Explore("/")
	if err != nil {
		t.Fatalf("explore /: %v", err)
	}
	var total int64
	for _, s := range sampleFiles {
		total += s
	}
	if root.Path != "/" || root.Bytes != total || root.Files != int64(len(sampleFiles)) {
		t.Fatalf("root = %s %d bytes %d files, want / %d bytes %d files", root.Path, root.Bytes, root.Files, total, len(sampleFiles))
	}
	var sum int64
	for _, c := range root.Children {
		sum += c.Bytes
	}
	if sum != root.Bytes {
		t.Fatalf("children of / add up to %d, want %d", sum, root.Bytes)
	}

	users := childByName(t, root, "Users")
	if users.Bytes != 9740 || users.Files != 5 || users.Path != "/Users" {
		t.Fatalf("/Users = %+v", users)
	}
	home, err := m.Explore(mapHome)
	if err != nil {
		t.Fatalf("explore home: %v", err)
	}
	movies := childByName(t, home, "Movies")
	if movies.Bytes != 9000 || movies.Files != 3 || movies.Path != "/Users/ana/Movies" {
		t.Fatalf("Movies = %+v", movies)
	}
	// Intermediate folders without files of their own still exist.
	deep, err := m.Explore("/Users/ana/Documents/deep/x")
	if err != nil || deep.Bytes != 700 || deep.Name != "x" {
		t.Fatalf("deep = %+v, %v", deep, err)
	}
}

func TestSpaceMapChildrenAreSortedAndIncludeOwnFiles(t *testing.T) {
	m := scanIntoMap(t, sampleFiles, 80)
	movies, err := m.Explore("/Users/ana/Movies")
	if err != nil {
		t.Fatalf("explore: %v", err)
	}
	if len(movies.Children) != 2 {
		t.Fatalf("children = %+v", movies.Children)
	}
	first, second := movies.Children[0], movies.Children[1]
	if first.Kind != application.SpaceItemFolder || first.Name != "trip" || first.Bytes != 8000 {
		t.Fatalf("first = %+v", first)
	}
	if second.Kind != application.SpaceItemFiles || second.Bytes != 1000 || second.Files != 1 || second.Path != "/Users/ana/Movies" {
		t.Fatalf("own files pseudo-child = %+v", second)
	}
	if second.Category != domain.CategoryVideos {
		t.Fatalf("own files category = %s, want videos", second.Category)
	}
	// A folder classified as "other" by its path takes the colour of what fills it.
	if first.Category != domain.CategoryVideos || first.Color != domain.CategoryByID(domain.CategoryVideos).Color {
		t.Fatalf("trip category = %s %s", first.Category, first.Color)
	}

	root, _ := m.Explore("/")
	if own, ok := childOfKind(root, application.SpaceItemFiles); !ok || own.Bytes != 7 {
		t.Fatalf("root own files = %+v %v", own, ok)
	}
	apps := childByName(t, root, "Applications")
	if apps.Category != domain.CategoryApps {
		t.Fatalf("Applications category = %s", apps.Category)
	}
	for i := 1; i < len(root.Children); i++ {
		if root.Children[i-1].Bytes < root.Children[i].Bytes {
			t.Fatalf("children of / are not sorted: %+v", root.Children)
		}
	}
}

func TestSpaceMapBucketsSmallItemsBeyondTheLimit(t *testing.T) {
	files := map[string]int64{}
	var total int64
	for i := 1; i <= 10; i++ {
		files[fmt.Sprintf("/data/d%02d/f", i)] = int64(i * 100)
		total += int64(i * 100)
	}
	files["/data/loose.bin"] = 50
	total += 50
	m := scanIntoMap(t, files, 4)

	data, err := m.Explore("/data")
	if err != nil {
		t.Fatalf("explore: %v", err)
	}
	if len(data.Children) != 4 {
		t.Fatalf("want 3 largest + other bucket, got %+v", data.Children)
	}
	for i, want := range []string{"d10", "d09", "d08"} {
		if data.Children[i].Name != want || data.Children[i].Kind != application.SpaceItemFolder {
			t.Fatalf("child %d = %+v, want %s", i, data.Children[i], want)
		}
	}
	other := data.Children[3]
	// d01..d07 (2800 bytes) plus the loose file (50 bytes) are grouped together.
	if other.Kind != application.SpaceItemOther || other.Bytes != 2850 || other.Items != 8 || other.Files != 8 || other.Path != "" {
		t.Fatalf("other bucket = %+v", other)
	}
	var sum int64
	for _, c := range data.Children {
		sum += c.Bytes
	}
	if sum != total || data.Bytes != total {
		t.Fatalf("children add up to %d, folder %d, want %d", sum, data.Bytes, total)
	}
}

func TestSpaceMapErrorsAndPathCleaning(t *testing.T) {
	c := domain.NewClassifier(mapHome)
	empty := application.NewSpaceMapService(c, 80)
	if _, err := empty.Explore("/"); !errors.Is(err, application.ErrSpaceMapUnavailable) {
		t.Fatalf("before scan: %v", err)
	}

	m := scanIntoMap(t, sampleFiles, 80)
	for _, p := range []string{"/nope", "/Users/ana/Movies/c.mov", "Users/ana", "../etc"} {
		if _, err := m.Explore(p); !errors.Is(err, application.ErrFolderNotInMap) {
			t.Fatalf("Explore(%q) err = %v, want ErrFolderNotInMap", p, err)
		}
	}
	for _, p := range []string{"/Users/ana/Movies/", "/Users//ana/./Movies", "/Users/ana/Documents/../Movies"} {
		f, err := m.Explore(p)
		if err != nil || f.Path != "/Users/ana/Movies" || f.Name != "Movies" {
			t.Fatalf("Explore(%q) = %s %q, %v", p, f.Path, f.Name, err)
		}
	}
	if f, err := m.Explore(""); err != nil || f.Path != "/" {
		t.Fatalf("empty path = %+v, %v", f, err)
	}
}

func TestSpaceMapKeepsPreviousTreeWhenAScanFails(t *testing.T) {
	c := domain.NewClassifier(mapHome)
	m := application.NewSpaceMapService(c, 80)
	ok := application.NewScanService(&fakeWalker{files: sampleFiles}, c, 10, time.Now).WithSpaceMap(m)
	if _, err := ok.Scan(context.Background(), []string{"/"}, nil); err != nil {
		t.Fatal(err)
	}
	failing := application.NewScanService(&fakeWalker{files: map[string]int64{"/x/y": 1}, failed: context.Canceled}, c, 10, time.Now).WithSpaceMap(m)
	if _, err := failing.Scan(context.Background(), []string{"/"}, nil); err == nil {
		t.Fatal("want error")
	}
	if _, err := m.Explore("/Users/ana/Movies"); err != nil {
		t.Fatalf("previous map lost: %v", err)
	}
}

func TestSpaceMapForgetRemovesAFolderFromItsAncestors(t *testing.T) {
	m := scanIntoMap(t, sampleFiles, 80)
	removed, err := m.Forget("/Users/ana/Movies/trip")
	if err != nil || removed != 8000 {
		t.Fatalf("forget = %d, %v", removed, err)
	}
	movies, _ := m.Explore("/Users/ana/Movies")
	if movies.Bytes != 1000 || movies.Files != 1 || len(movies.Children) != 1 {
		t.Fatalf("movies after forget = %+v", movies)
	}
	root, _ := m.Explore("/")
	if root.Bytes != 12247-8000 {
		t.Fatalf("root after forget = %d", root.Bytes)
	}
	if _, err := m.Explore("/Users/ana/Movies/trip"); !errors.Is(err, application.ErrFolderNotInMap) {
		t.Fatalf("forgotten folder still explorable: %v", err)
	}
	if _, err := m.Forget("/"); err == nil {
		t.Fatal("forgetting the root must fail")
	}
	if _, err := m.Forget("/nope"); !errors.Is(err, application.ErrFolderNotInMap) {
		t.Fatalf("forget unknown = %v", err)
	}
}
