package scan

import (
	"errors"
	"fmt"
	"path"
	"sort"
	"strings"
	"sync"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/category"
)

var (
	// ErrSpaceMapUnavailable is returned before the first full scan finishes.
	ErrSpaceMapUnavailable = errors.New("no space map yet: run a scan first")
	// ErrFolderNotInMap is returned for a path that is not a scanned folder.
	ErrFolderNotInMap = errors.New("folder is not in the space map")
)

// SpaceItemKind tells what a tile of the space map stands for.
type SpaceItemKind string

const (
	// SpaceItemFolder is a subfolder the user can open.
	SpaceItemFolder SpaceItemKind = "folder"
	// SpaceItemFiles groups the files stored directly in the folder.
	SpaceItemFiles SpaceItemKind = "files"
	// SpaceItemOther groups the smallest items beyond the display limit.
	SpaceItemOther SpaceItemKind = "other"
)

// SpaceItem is one child of a folder in the space map.
type SpaceItem struct {
	// Path is the folder path; for SpaceItemFiles the parent folder; empty for SpaceItemOther.
	Path  string        `json:"path"`
	Name  string        `json:"name"`
	Kind  SpaceItemKind `json:"kind"`
	Bytes int64         `json:"bytes"`
	Files int64         `json:"files"`
	// Items is how many entries a SpaceItemOther bucket groups (1 otherwise).
	Items    int                 `json:"items"`
	Category category.CategoryID `json:"category"`
	Color    string              `json:"color"`
}

// SpaceFolder is a folder of the space map with its largest children.
type SpaceFolder struct {
	Path     string      `json:"path"`
	Name     string      `json:"name"`
	Bytes    int64       `json:"bytes"`
	Files    int64       `json:"files"`
	Children []SpaceItem `json:"children"`
}

// spaceDir is one folder of the size index. It keeps only its own name: the
// full path is rebuilt while descending, which keeps memory low.
type spaceDir struct {
	name     string
	parent   *spaceDir
	children []*spaceDir
	// ownBytes/ownFiles count regular files directly inside; bytes/files the whole subtree.
	ownBytes, ownFiles int64
	bytes, files       int64
	// bigFile is the size and category of the largest file directly inside.
	bigFileBytes int64
	bigFileCat   category.CategoryID
}

// dirIndexBuilder accumulates file sizes into their folders during a scan.
// It is not safe for concurrent use; the Walker contract makes emit sequential.
type dirIndexBuilder struct {
	dirs     map[string]*spaceDir
	lastPath string
	last     *spaceDir
}

func newDirIndexBuilder() *dirIndexBuilder {
	return &dirIndexBuilder{dirs: make(map[string]*spaceDir, 1<<16)}
}

// add counts one file in its parent folder. Walkers emit the files of a folder
// together, so the last folder is cached to skip the map lookup.
func (b *dirIndexBuilder) add(filePath string, size int64, cat category.CategoryID) {
	i := strings.LastIndexByte(filePath, '/')
	if i < 0 {
		return
	}
	dir := filePath[:i]
	if dir == "" {
		dir = "/"
	}
	d := b.last
	if d == nil || dir != b.lastPath {
		d = b.dirs[dir]
		if d == nil {
			d = &spaceDir{}
			b.dirs[strings.Clone(dir)] = d
		}
		b.last, b.lastPath = d, dir
	}
	d.ownBytes += size
	d.ownFiles++
	if d.ownFiles == 1 || size > d.bigFileBytes {
		d.bigFileBytes, d.bigFileCat = size, cat
	}
}

// finish links every folder to its parent up to "/", propagates sizes bottom-up
// and sorts children largest first. The builder must not be used afterwards.
func (b *dirIndexBuilder) finish() *spaceDir {
	root := b.dirs["/"]
	if root == nil {
		root = &spaceDir{}
		b.dirs["/"] = root
	}
	root.name = "/"
	paths := make([]string, 0, len(b.dirs))
	for p := range b.dirs {
		paths = append(paths, p)
	}
	for _, p := range paths {
		d := b.dirs[p]
		for p != "/" && d.parent == nil {
			parentPath, name := splitDir(p)
			parent := b.dirs[parentPath]
			created := parent == nil
			if created {
				parent = &spaceDir{}
				b.dirs[parentPath] = parent
			}
			d.name = strings.Clone(name)
			d.parent = parent
			parent.children = append(parent.children, d)
			if !created {
				break
			}
			p, d = parentPath, parent
		}
	}
	propagate(root)
	b.dirs, b.last, b.lastPath = nil, nil, ""
	return root
}

// splitDir splits a cleaned absolute folder path into its parent and name.
func splitDir(p string) (string, string) {
	i := strings.LastIndexByte(p, '/')
	if i <= 0 {
		return "/", p[i+1:]
	}
	return p[:i], p[i+1:]
}

func propagate(d *spaceDir) {
	d.bytes, d.files = d.ownBytes, d.ownFiles
	for _, c := range d.children {
		propagate(c)
		d.bytes += c.bytes
		d.files += c.files
	}
	sortDirs(d.children)
}

func sortDirs(ds []*spaceDir) {
	sort.Slice(ds, func(i, j int) bool {
		if ds[i].bytes != ds[j].bytes {
			return ds[i].bytes > ds[j].bytes
		}
		return ds[i].name < ds[j].name
	})
}

// SpaceMapService answers which folders take the space, from the folder size
// index built by the last full scan. It never touches the file system.
type SpaceMapService struct {
	classifier  *category.Classifier
	maxChildren int

	mu   sync.RWMutex
	root *spaceDir
}

// NewSpaceMapService creates an empty space map; ScanService.WithSpaceMap fills it.
// maxChildren is the most children a folder returns, the last one grouping the rest.
func NewSpaceMapService(c *category.Classifier, maxChildren int) *SpaceMapService {
	if maxChildren < 2 {
		maxChildren = 2
	}
	return &SpaceMapService{classifier: c, maxChildren: maxChildren}
}

func (m *SpaceMapService) store(root *spaceDir) {
	m.mu.Lock()
	m.root = root
	m.mu.Unlock()
}

// cleanMapPath validates and normalizes a folder path. "" means the root.
func cleanMapPath(p string) (string, error) {
	if p == "" {
		return "/", nil
	}
	if !strings.HasPrefix(p, "/") {
		return "", fmt.Errorf("%w: %q is not an absolute path", ErrFolderNotInMap, p)
	}
	return path.Clean(p), nil
}

// find descends from the root to a cleaned folder path. Callers hold the lock.
func (m *SpaceMapService) find(p string) (*spaceDir, error) {
	if m.root == nil {
		return nil, ErrSpaceMapUnavailable
	}
	d := m.root
	if p == "/" {
		return d, nil
	}
	for _, part := range strings.Split(p[1:], "/") {
		var next *spaceDir
		for _, c := range d.children {
			if c.name == part {
				next = c
				break
			}
		}
		if next == nil {
			return nil, fmt.Errorf("%w: %s", ErrFolderNotInMap, p)
		}
		d = next
	}
	return d, nil
}

// Explore returns a folder with its largest children: subfolders, the files
// stored directly in it and, beyond the limit, one bucket with the rest.
func (m *SpaceMapService) Explore(folder string) (SpaceFolder, error) {
	p, err := cleanMapPath(folder)
	if err != nil {
		return SpaceFolder{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	d, err := m.find(p)
	if err != nil {
		return SpaceFolder{}, err
	}

	// Lightweight entries in display order; categories are resolved only for shown items.
	type entry struct {
		dir *spaceDir // nil for the folder's own files
	}
	order := make([]entry, 0, len(d.children)+1)
	ownPending := d.ownFiles > 0
	for _, c := range d.children {
		if ownPending && d.ownBytes >= c.bytes {
			order = append(order, entry{})
			ownPending = false
		}
		order = append(order, entry{dir: c})
	}
	if ownPending {
		order = append(order, entry{})
	}

	shown := order
	if len(order) > m.maxChildren {
		shown = order[:m.maxChildren-1]
	}
	items := make([]SpaceItem, 0, len(shown)+1)
	for _, e := range shown {
		if e.dir == nil {
			items = append(items, SpaceItem{Path: p, Kind: SpaceItemFiles, Bytes: d.ownBytes, Files: d.ownFiles, Items: 1,
				Category: d.bigFileCat})
			continue
		}
		cp := path.Join(p, e.dir.name)
		items = append(items, SpaceItem{Path: cp, Name: e.dir.name, Kind: SpaceItemFolder, Bytes: e.dir.bytes,
			Files: e.dir.files, Items: 1, Category: m.dirCategory(e.dir, cp)})
	}
	if len(shown) < len(order) {
		rest := SpaceItem{Kind: SpaceItemOther, Category: category.CategoryOther}
		for _, e := range order[len(shown):] {
			rest.Items++
			if e.dir == nil {
				rest.Bytes += d.ownBytes
				rest.Files += d.ownFiles
			} else {
				rest.Bytes += e.dir.bytes
				rest.Files += e.dir.files
			}
		}
		items = append(items, rest)
	}
	for i := range items {
		items[i].Color = category.CategoryByID(items[i].Category).Color
	}
	return SpaceFolder{Path: p, Name: d.name, Bytes: d.bytes, Files: d.files, Children: items}, nil
}

// dirCategory colours a folder by its path when the classifier knows it, else
// by what fills it most: its largest file or, recursively, its largest subfolder.
func (m *SpaceMapService) dirCategory(d *spaceDir, p string) category.CategoryID {
	for depth := 0; depth < 64; depth++ {
		if cat := m.classifier.Classify(p + "/").Category; cat != category.CategoryOther {
			return cat
		}
		var big *spaceDir
		if len(d.children) > 0 {
			big = d.children[0]
		}
		if big == nil || d.bigFileBytes >= big.bytes {
			if d.ownFiles == 0 {
				return category.CategoryOther
			}
			return d.bigFileCat
		}
		d, p = big, path.Join(p, big.name)
	}
	return category.CategoryOther
}

// Forget removes a folder that was moved to the Trash and subtracts its size
// from every ancestor. It returns the bytes removed from the map.
func (m *SpaceMapService) Forget(folder string) (int64, error) {
	p, err := cleanMapPath(folder)
	if err != nil {
		return 0, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	d, err := m.find(p)
	if err != nil {
		return 0, err
	}
	if d.parent == nil {
		return 0, fmt.Errorf("%w: the root cannot be removed", ErrFolderNotInMap)
	}
	parent := d.parent
	for i, c := range parent.children {
		if c == d {
			parent.children = append(parent.children[:i:i], parent.children[i+1:]...)
			break
		}
	}
	for a := parent; a != nil; a = a.parent {
		a.bytes -= d.bytes
		a.files -= d.files
		if a.parent != nil {
			sortDirs(a.parent.children)
		}
	}
	d.parent = nil
	return d.bytes, nil
}
