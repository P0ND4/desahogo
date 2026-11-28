package duplicates

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/cleanup"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/duplicates"
)

// Errors returned by DuplicatesService.
var (
	ErrDuplicateScanRunning = errors.New("a duplicate scan is already running")
	ErrDuplicatesNotScanned = errors.New("duplicates need a fresh scan")
	ErrPathNotInDuplicates  = errors.New("path is not part of the duplicate results")
	ErrWouldTrashAllCopies  = errors.New("at least one copy of each file must be kept")
)

// Duplicate scan phases, in order.
const (
	DuplicatePhaseListing   = "listing"
	DuplicatePhaseComparing = "comparing"
	DuplicatePhaseHashing   = "hashing"
	DuplicatePhaseDone      = "done"
)

// sampleBytes is how much of the start and of the end of a file is hashed
// before reading it whole.
const sampleBytes = 64 << 10

// DuplicateProgress is reported while the duplicate scan runs.
type DuplicateProgress struct {
	Phase string `json:"phase"`
	// FilesExamined counts files of at least the minimum size.
	FilesExamined int64 `json:"filesExamined"`
	// Candidates is the number of files the current phase compares.
	Candidates int64 `json:"candidates"`
	// Compared is how many of them the current phase already finished.
	Compared    int64  `json:"compared"`
	BytesHashed int64  `json:"bytesHashed"`
	BytesToHash int64  `json:"bytesToHash"`
	CurrentPath string `json:"currentPath"`
}

// DuplicateFile is one copy of a duplicated file.
type DuplicateFile struct {
	Path       string `json:"path"`
	Bytes      int64  `json:"bytes"`
	ModifiedMs int64  `json:"modifiedMs"`
	// Keep marks the suggested copy to keep (a default selection only).
	Keep bool `json:"keep"`
	// Cloned is true when the file shares blocks with an APFS clone, so moving
	// it to the Trash frees less than its size.
	Cloned bool `json:"cloned"`
}

// DuplicateGroup is a set of files with identical content.
type DuplicateGroup struct {
	ID string `json:"id"`
	// Bytes is the size of each copy.
	Bytes int64 `json:"bytes"`
	// WastedBytes is the size of every copy but one.
	WastedBytes int64           `json:"wastedBytes"`
	Files       []DuplicateFile `json:"files"`
	Cloned      bool            `json:"cloned"`
}

// DuplicatesReport is the result of a duplicate scan, groups by wasted bytes.
type DuplicatesReport struct {
	Groups           []DuplicateGroup `json:"groups"`
	TotalWastedBytes int64            `json:"totalWastedBytes"`
	FilesExamined    int64            `json:"filesExamined"`
	Errors           int64            `json:"errors"`
	DurationMs       int64            `json:"durationMs"`
	ScannedAtMs      int64            `json:"scannedAtMs"`
	// CloneAware is true when APFS clones could be detected.
	CloneAware bool `json:"cloneAware"`
}

// DuplicatesTrashResult summarizes moving duplicates to the Trash.
type DuplicatesTrashResult struct {
	MovedBytes int64                `json:"movedBytes"`
	MovedItems int                  `json:"movedItems"`
	Failures   []ports.CleanFailure `json:"failures"`
	// Report is the scan result without the moved copies.
	Report DuplicatesReport `json:"report"`
}

// DuplicatesDeps groups the collaborators of DuplicatesService.
type DuplicatesDeps struct {
	Home string
	// Roots defaults to Home.
	Roots  []string
	Lister ports.FileLister
	Hasher ports.ContentHasher
	// Clones is optional; without it clones are not detected.
	Clones ports.CloneInspector
	FS     ports.FileSystem
	Bin    ports.TrashBin
	Now    func() time.Time
	// MinSize defaults to domain.DuplicateMinBytes.
	MinSize int64
	// Workers bounds concurrent file reads. Defaults to 4.
	Workers int
	// ProgressEvery is the minimum time between progress reports. Defaults to 150ms.
	ProgressEvery time.Duration
}

// DuplicatesService finds identical files in the home folder and moves the
// copies the user selects to the Trash, always keeping one copy.
type DuplicatesService struct {
	deps   DuplicatesDeps
	runMu  sync.Mutex // held by a scan or a trash operation
	mu     sync.Mutex
	last   *DuplicatesReport
	byPath map[string]int // path -> group index in last
}

// NewDuplicatesService wires the duplicate finder.
func NewDuplicatesService(d DuplicatesDeps) *DuplicatesService {
	if d.Now == nil {
		d.Now = time.Now
	}
	if len(d.Roots) == 0 {
		d.Roots = []string{d.Home}
	}
	if d.MinSize <= 0 {
		d.MinSize = duplicates.DuplicateMinBytes
	}
	if d.Workers < 1 {
		d.Workers = 4
	}
	if d.ProgressEvery <= 0 {
		d.ProgressEvery = 150 * time.Millisecond
	}
	return &DuplicatesService{deps: d}
}

// Scan compares files by size, then by a sample of their content, then by a
// full SHA-256 hash. It is read-only. onProgress may be nil.
func (s *DuplicatesService) Scan(ctx context.Context, onProgress func(DuplicateProgress)) (DuplicatesReport, error) {
	if !s.runMu.TryLock() {
		return DuplicatesReport{}, ErrDuplicateScanRunning
	}
	defer s.runMu.Unlock()
	s.setLast(nil)

	rep, err := s.scan(ctx, newReporter(s.deps, onProgress))
	if err != nil {
		return DuplicatesReport{}, err
	}
	s.setLast(&rep)
	return rep, nil
}

func (s *DuplicatesService) scan(ctx context.Context, r *reporter) (DuplicatesReport, error) {
	start := s.deps.Now()
	var errCount int64

	// 1. List every file of at least MinSize and group by size.
	r.phase(DuplicatePhaseListing, 0)
	bySize := map[int64][]ports.FileEntry{}
	skip := func(p string) bool { return duplicates.SkipDirForDuplicates(s.deps.Home, p) }
	err := s.deps.Lister.List(ctx, s.deps.Roots, s.deps.MinSize, skip, func(f ports.FileEntry) {
		bySize[f.Size] = append(bySize[f.Size], f)
		r.p.FilesExamined++
		r.p.CurrentPath = f.Path
		r.maybe()
	}, func(string, error) { errCount++ })
	if err != nil {
		return DuplicatesReport{}, err
	}
	if err := ctx.Err(); err != nil {
		return DuplicatesReport{}, err
	}
	sizeGroups := keepGroups(bySize)
	bySize = nil

	// 2. Hash the start and end of files sharing a size.
	r.phase(DuplicatePhaseComparing, countFiles(sizeGroups))
	sampled, n, err := s.split(ctx, r, sizeGroups, func(f ports.FileEntry) (ports.Digest, error) {
		return s.deps.Hasher.Sample(f.Path, f.Size, sampleBytes)
	})
	errCount += n
	if err != nil {
		return DuplicatesReport{}, err
	}

	// 3. Hash whole files whose samples match.
	r.phase(DuplicatePhaseHashing, countFiles(sampled))
	for _, g := range sampled {
		for _, f := range g {
			r.p.BytesToHash += f.Size
		}
	}
	full, n, err := s.split(ctx, r, sampled, func(f ports.FileEntry) (ports.Digest, error) {
		return s.deps.Hasher.Full(ctx, f.Path, func(n int64) { r.hashed.Add(n) })
	})
	errCount += n
	if err != nil {
		return DuplicatesReport{}, err
	}

	rep := s.buildReport(full)
	rep.FilesExamined = r.p.FilesExamined
	rep.Errors = errCount
	rep.ScannedAtMs = s.deps.Now().UnixMilli()
	rep.DurationMs = s.deps.Now().Sub(start).Milliseconds()

	r.p.Phase, r.p.CurrentPath = DuplicatePhaseDone, ""
	r.p.BytesHashed = r.hashed.Load()
	r.emit()
	return rep, nil
}

// split hashes every file of each group with a bounded worker pool and splits
// the groups by digest, keeping only subgroups of two or more files.
func (s *DuplicatesService) split(ctx context.Context, r *reporter, groups [][]ports.FileEntry,
	hash func(ports.FileEntry) (ports.Digest, error)) ([][]ports.FileEntry, int64, error) {
	type job struct{ g, i int }
	type result struct {
		job
		d   ports.Digest
		err error
	}
	jobs := make(chan job)
	results := make(chan result, s.deps.Workers)
	var wg sync.WaitGroup
	for w := 0; w < s.deps.Workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if ctx.Err() != nil {
					results <- result{job: j, err: ctx.Err()}
					continue
				}
				d, err := hash(groups[j.g][j.i])
				results <- result{j, d, err}
			}
		}()
	}
	go func() {
		defer close(jobs)
		for g := range groups {
			for i := range groups[g] {
				select {
				case jobs <- job{g, i}:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	go func() { wg.Wait(); close(results) }()

	digests := make([][]*ports.Digest, len(groups))
	for g := range groups {
		digests[g] = make([]*ports.Digest, len(groups[g]))
	}
	var errCount int64
	ticker := time.NewTicker(s.deps.ProgressEvery)
	defer ticker.Stop()
	for open := true; open; {
		select {
		case res, ok := <-results:
			if !ok {
				open = false
				break
			}
			r.p.Compared++
			r.p.CurrentPath = groups[res.g][res.i].Path
			if res.err != nil {
				errCount++ // unreadable or vanished: left out of the results
				continue
			}
			d := res.d
			digests[res.g][res.i] = &d
		case <-ticker.C:
			r.p.BytesHashed = r.hashed.Load()
			r.maybe()
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, errCount, err
	}

	var out [][]ports.FileEntry
	for g, files := range groups {
		byDigest := map[ports.Digest][]ports.FileEntry{}
		var order []ports.Digest
		for i, f := range files {
			d := digests[g][i]
			if d == nil {
				continue
			}
			if _, seen := byDigest[*d]; !seen {
				order = append(order, *d)
			}
			byDigest[*d] = append(byDigest[*d], f)
		}
		for _, d := range order {
			if len(byDigest[d]) > 1 {
				out = append(out, byDigest[d])
			}
		}
	}
	r.p.BytesHashed = r.hashed.Load()
	return out, errCount, nil
}

func (s *DuplicatesService) buildReport(groups [][]ports.FileEntry) DuplicatesReport {
	rep := DuplicatesReport{Groups: []DuplicateGroup{}, CloneAware: s.deps.Clones != nil}
	for _, files := range groups {
		sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
		cands := make([]duplicates.KeeperCandidate, len(files))
		for i, f := range files {
			cands[i] = duplicates.KeeperCandidate{Path: f.Path, Modified: f.Modified}
		}
		keep := duplicates.PickDuplicateKeeper(cands)
		g := DuplicateGroup{Bytes: files[0].Size, Files: make([]DuplicateFile, len(files))}
		for i, f := range files {
			df := DuplicateFile{Path: f.Path, Bytes: f.Size, ModifiedMs: f.Modified.UnixMilli(), Keep: i == keep}
			if s.deps.Clones != nil {
				if private, ok := s.deps.Clones.PrivateSize(f.Path); ok && private < f.Allocated {
					df.Cloned = true
					g.Cloned = true
				}
			}
			g.Files[i] = df
		}
		g.ID = groupID(files[0].Path, files[0].Size)
		rep.Groups = append(rep.Groups, g)
	}
	finishReport(&rep)
	return rep
}

// finishReport recomputes wasted bytes and sorts groups, largest waste first.
func finishReport(rep *DuplicatesReport) {
	rep.TotalWastedBytes = 0
	for i := range rep.Groups {
		g := &rep.Groups[i]
		g.WastedBytes = g.Bytes * int64(len(g.Files)-1)
		rep.TotalWastedBytes += g.WastedBytes
	}
	sort.SliceStable(rep.Groups, func(i, j int) bool {
		if rep.Groups[i].WastedBytes != rep.Groups[j].WastedBytes {
			return rep.Groups[i].WastedBytes > rep.Groups[j].WastedBytes
		}
		return rep.Groups[i].Files[0].Path < rep.Groups[j].Files[0].Path
	})
}

// groupID is a stable identifier for a group, derived from its first path and size.
func groupID(firstPath string, size int64) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d\x00%s", size, firstPath)))
	return hex.EncodeToString(sum[:8])
}

// Trash moves the selected copies to the Trash. Every path must belong to the
// last scan, pass the safety guard and be unchanged since the scan, and each
// group must keep at least one copy that is still on disk.
func (s *DuplicatesService) Trash(ctx context.Context, paths []string) (DuplicatesTrashResult, error) {
	if !s.runMu.TryLock() {
		return DuplicatesTrashResult{}, ErrDuplicateScanRunning
	}
	defer s.runMu.Unlock()
	if len(paths) == 0 {
		return DuplicatesTrashResult{}, ports.ErrNothingSelected
	}

	s.mu.Lock()
	if s.last == nil {
		s.mu.Unlock()
		return DuplicatesTrashResult{}, ErrDuplicatesNotScanned
	}
	rep := cloneReport(*s.last)
	byPath := s.byPath
	s.mu.Unlock()

	selected := map[string]bool{}
	var order []string
	for _, p := range paths {
		if _, ok := byPath[p]; !ok || filepath.Clean(p) != p {
			return DuplicatesTrashResult{}, fmt.Errorf("%w: %s", ErrPathNotInDuplicates, p)
		}
		if !cleanup.IsSafeToTrash(s.deps.Home, p) {
			return DuplicatesTrashResult{}, fmt.Errorf("%w: %s", ports.ErrUnsafePath, p)
		}
		if !selected[p] {
			selected[p] = true
			order = append(order, p)
		}
	}
	// Every touched group must keep a copy that still exists unchanged.
	for _, p := range order {
		g := rep.Groups[byPath[p]]
		kept := false
		for _, f := range g.Files {
			if !selected[f.Path] && s.unchanged(f) {
				kept = true
				break
			}
		}
		if !kept {
			return DuplicatesTrashResult{}, fmt.Errorf("%w: %s", ErrWouldTrashAllCopies, p)
		}
	}

	res := DuplicatesTrashResult{Failures: []ports.CleanFailure{}}
	moved := map[string]bool{}
	for _, p := range order {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		f := fileIn(rep.Groups[byPath[p]], p)
		if !s.unchanged(f) {
			res.Failures = append(res.Failures, ports.CleanFailure{Path: p, Reason: "changed or missing since the scan"})
			continue
		}
		if err := s.deps.Bin.Trash(p); err != nil {
			res.Failures = append(res.Failures, ports.CleanFailure{Path: p, Reason: err.Error()})
			continue
		}
		moved[p] = true
		res.MovedBytes += f.Bytes
		res.MovedItems++
	}

	rest := rep
	rest.Groups = rest.Groups[:0]
	for _, g := range rep.Groups {
		files := g.Files[:0]
		for _, f := range g.Files {
			if !moved[f.Path] {
				files = append(files, f)
			}
		}
		if len(files) < 2 {
			continue
		}
		g.Files = files
		g.Cloned = false
		for _, f := range files {
			g.Cloned = g.Cloned || f.Cloned
		}
		rest.Groups = append(rest.Groups, g)
	}
	finishReport(&rest)
	s.setLast(&rest)
	res.Report = cloneReport(rest)
	return res, nil
}

// unchanged reports whether a scanned file is still there with the same size and date.
func (s *DuplicatesService) unchanged(f DuplicateFile) bool {
	meta, err := s.deps.FS.Stat(f.Path)
	return err == nil && !meta.IsDir && meta.Length == f.Bytes && meta.Modified.UnixMilli() == f.ModifiedMs
}

func fileIn(g DuplicateGroup, path string) DuplicateFile {
	for _, f := range g.Files {
		if f.Path == path {
			return f
		}
	}
	return DuplicateFile{}
}

func (s *DuplicatesService) setLast(rep *DuplicatesReport) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.last, s.byPath = nil, nil
	if rep == nil {
		return
	}
	c := cloneReport(*rep)
	s.last = &c
	s.byPath = map[string]int{}
	for i, g := range c.Groups {
		for _, f := range g.Files {
			s.byPath[f.Path] = i
		}
	}
}

func cloneReport(r DuplicatesReport) DuplicatesReport {
	out := r
	out.Groups = make([]DuplicateGroup, len(r.Groups))
	for i, g := range r.Groups {
		g.Files = append([]DuplicateFile(nil), g.Files...)
		out.Groups[i] = g
	}
	return out
}

func keepGroups(bySize map[int64][]ports.FileEntry) [][]ports.FileEntry {
	var out [][]ports.FileEntry
	for _, files := range bySize {
		if len(files) > 1 {
			out = append(out, files)
		}
	}
	// Larger files first: they matter most if the user cancels midway.
	sort.Slice(out, func(i, j int) bool { return out[i][0].Size > out[j][0].Size })
	return out
}

func countFiles(groups [][]ports.FileEntry) int64 {
	var n int64
	for _, g := range groups {
		n += int64(len(g))
	}
	return n
}

// reporter throttles progress notifications. Only the scan goroutine uses it,
// except hashed, which hashing workers update.
type reporter struct {
	p      DuplicateProgress
	hashed atomic.Int64
	cb     func(DuplicateProgress)
	now    func() time.Time
	every  time.Duration
	lastAt time.Time
}

func newReporter(d DuplicatesDeps, cb func(DuplicateProgress)) *reporter {
	if cb == nil {
		cb = func(DuplicateProgress) {}
	}
	return &reporter{cb: cb, now: d.Now, every: d.ProgressEvery}
}

func (r *reporter) phase(name string, candidates int64) {
	r.p.Phase, r.p.Candidates, r.p.Compared = name, candidates, 0
	r.emit()
}

func (r *reporter) maybe() {
	if r.now().Sub(r.lastAt) >= r.every {
		r.emit()
	}
}

func (r *reporter) emit() {
	r.lastAt = r.now()
	r.cb(r.p)
}
