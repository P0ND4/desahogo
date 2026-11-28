package move

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/cleanup"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/volume"
)

// Errors returned by MoveService.
var (
	ErrMoveRunning       = errors.New("a move to an external drive is already running")
	ErrNothingToMove     = errors.New("nothing selected to move")
	ErrVolumeUnavailable = errors.New("the drive is not connected or cannot be written to")
	ErrMoveOverlap       = errors.New("the items to move and the destination overlap")
	ErrNotEnoughSpace    = errors.New("not enough free space on the drive")
	ErrFileTooLarge      = errors.New("a file is too large for the drive's file system (4 GB limit)")
)

// ReasonChangedDuringMove: the original changed after it was copied, so it
// was not moved to the Trash; the verified copy stays on the drive.
const ReasonChangedDuringMove = "changed during the move: the original was kept and the copy stays on the drive"

// Move phases, in order.
const (
	MovePhaseChecking = "checking"
	MovePhaseCopying  = "copying"
	MovePhaseDone     = "done"
)

// MoveProgress is reported while items move to a drive. Bytes count copied
// and verified data of the whole operation; the UI weighs both halves.
type MoveProgress struct {
	Phase         string `json:"phase"`
	ItemIndex     int    `json:"itemIndex"`
	ItemCount     int    `json:"itemCount"`
	BytesTotal    int64  `json:"bytesTotal"`
	BytesCopied   int64  `json:"bytesCopied"`
	BytesVerified int64  `json:"bytesVerified"`
	CurrentPath   string `json:"currentPath"`
}

// MovedItem is an item whose verified copy is on the drive and whose original
// is in the Trash.
type MovedItem struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Bytes       int64  `json:"bytes"`
	Files       int    `json:"files"`
}

// MoveFailure is an item that was not moved. Destination is set when the
// verified copy exists but the original could not be moved to the Trash.
type MoveFailure struct {
	Path        string `json:"path"`
	Reason      string `json:"reason"`
	Destination string `json:"destination"`
}

// MoveResult summarizes a move to a drive.
type MoveResult struct {
	Volume     string               `json:"volume"`
	Moved      []MovedItem          `json:"moved"`
	MovedBytes int64                `json:"movedBytes"`
	Failures   []MoveFailure        `json:"failures"`
	Warnings   []ports.CleanFailure `json:"warnings"`
}

// MoveDeps groups the collaborators of MoveService.
type MoveDeps struct {
	Home string
	// VolumesRoot defaults to domain.VolumesRoot.
	VolumesRoot string
	FS          ports.FileSystem
	Inspector   ports.VolumeInspector
	Copier      ports.TreeCopier
	Bin         ports.TrashBin
	// ProgressEvery is the minimum time between progress reports. Defaults to 150ms.
	ProgressEvery time.Duration
}

// MoveService moves large items the user wants to keep to an external drive.
// An original goes to the Trash only after its copy is verified; it is never
// deleted.
type MoveService struct {
	deps  MoveDeps
	runMu sync.Mutex
}

// NewMoveService wires the move to an external drive.
func NewMoveService(d MoveDeps) *MoveService {
	if d.VolumesRoot == "" {
		d.VolumesRoot = volume.VolumesRoot
	}
	if d.ProgressEvery <= 0 {
		d.ProgressEvery = 150 * time.Millisecond
	}
	return &MoveService{deps: d}
}

// ListVolumes returns the drives files can be moved to, by name. Read-only.
func (s *MoveService) ListVolumes(ctx context.Context) ([]volume.Volume, error) {
	infos, err := s.volumes(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]volume.Volume, 0, len(infos))
	for _, v := range infos {
		out = append(out, volume.NewVolume(v))
	}
	return out, nil
}

func (s *MoveService) volumes(ctx context.Context) ([]volume.VolumeInfo, error) {
	entries, err := s.deps.FS.ReadDir(s.deps.VolumesRoot)
	if err != nil {
		return nil, err
	}
	out := []volume.VolumeInfo{}
	for _, e := range entries {
		// The startup disk appears as a symlink to /; mounts are folders.
		if !e.IsDir || e.IsSymlink {
			continue
		}
		v, err := s.deps.Inspector.Inspect(ctx, filepath.Join(s.deps.VolumesRoot, e.Name))
		if err != nil || !volume.EligibleVolume(s.deps.VolumesRoot, v) {
			continue
		}
		if v.Name == "" {
			v.Name = e.Name
		}
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

type moveItem struct {
	src  string
	plan ports.CopyPlan
}

// Move copies each item to the root of the drive mounted at mount, verifies
// the copy and then moves the original to the Trash. Items that fail keep
// their original untouched and leave nothing on the drive. onProgress may be nil.
func (s *MoveService) Move(ctx context.Context, paths []string, mount string, onProgress func(MoveProgress)) (MoveResult, error) {
	if !s.runMu.TryLock() {
		return MoveResult{}, ErrMoveRunning
	}
	defer s.runMu.Unlock()
	if onProgress == nil {
		onProgress = func(MoveProgress) {}
	}

	vol, items, err := s.check(ctx, paths, mount)
	if err != nil {
		return MoveResult{}, err
	}
	p := MoveProgress{Phase: MovePhaseCopying, ItemCount: len(items)}
	for _, it := range items {
		p.BytesTotal += it.plan.Bytes
	}
	onProgress(p)

	res := MoveResult{Volume: vol.Mount, Moved: []MovedItem{}, Failures: []MoveFailure{}, Warnings: []ports.CleanFailure{}}
	var doneCopied, doneVerified int64
	last := time.Time{}
	for i, it := range items {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		p.ItemIndex = i
		dst := volume.MoveDestination(mount, it.src, s.exists)
		rep, err := s.deps.Copier.Copy(ctx, it.src, dst, func(cp ports.CopyProgress) {
			p.BytesCopied, p.BytesVerified, p.CurrentPath = doneCopied+cp.BytesCopied, doneVerified+cp.BytesVerified, cp.CurrentPath
			if now := time.Now(); now.Sub(last) >= s.deps.ProgressEvery {
				last = now
				onProgress(p)
			}
		})
		doneCopied += it.plan.Bytes
		doneVerified += it.plan.Bytes
		p.BytesCopied, p.BytesVerified = doneCopied, doneVerified
		if err != nil {
			if ctx.Err() != nil {
				return res, ctx.Err()
			}
			res.Failures = append(res.Failures, MoveFailure{Path: it.src, Reason: err.Error()})
			continue
		}
		res.Warnings = append(res.Warnings, rep.Warnings...)
		// Anything added, removed or modified in the original since it was
		// copied would be lost with it: it stays where it is.
		if again, err := s.deps.Copier.Plan(ctx, it.src); err != nil || again.Fingerprint != rep.Fingerprint {
			if ctx.Err() != nil {
				return res, ctx.Err()
			}
			res.Failures = append(res.Failures, MoveFailure{Path: it.src, Destination: dst, Reason: ReasonChangedDuringMove})
			continue
		}
		// The copy is complete and verified: only now may the original go.
		if err := s.deps.Bin.Trash(it.src); err != nil {
			res.Failures = append(res.Failures, MoveFailure{Path: it.src, Destination: dst,
				Reason: "copied and verified, but the original could not be moved to the Trash: " + err.Error()})
			continue
		}
		res.Moved = append(res.Moved, MovedItem{Source: it.src, Destination: dst, Bytes: rep.Bytes, Files: rep.Files})
		res.MovedBytes += rep.Bytes
	}
	p.Phase, p.ItemIndex, p.CurrentPath = MovePhaseDone, len(items), ""
	onProgress(p)
	return res, nil
}

// check validates the request and measures the items without modifying anything.
func (s *MoveService) check(ctx context.Context, paths []string, mount string) (volume.VolumeInfo, []moveItem, error) {
	if len(paths) == 0 {
		return volume.VolumeInfo{}, nil, ErrNothingToMove
	}
	mount = filepath.Clean(mount)
	clean := make([]string, 0, len(paths))
	for _, p := range paths {
		if !cleanup.IsSafeToTrash(s.deps.Home, p) {
			return volume.VolumeInfo{}, nil, fmt.Errorf("%w: %s", ports.ErrUnsafePath, p)
		}
		c := filepath.Clean(p)
		if volume.PathsOverlap(c, mount) {
			return volume.VolumeInfo{}, nil, fmt.Errorf("%w: %s", ErrMoveOverlap, p)
		}
		for _, other := range clean {
			if volume.PathsOverlap(c, other) {
				return volume.VolumeInfo{}, nil, fmt.Errorf("%w: %s", ErrMoveOverlap, p)
			}
		}
		clean = append(clean, c)
	}

	vols, err := s.volumes(ctx)
	if err != nil {
		return volume.VolumeInfo{}, nil, fmt.Errorf("%w: %v", ErrVolumeUnavailable, err)
	}
	var vol volume.VolumeInfo
	found := false
	for _, v := range vols {
		if filepath.Clean(v.Mount) == mount {
			vol, found = v, true
		}
	}
	if !found {
		return volume.VolumeInfo{}, nil, fmt.Errorf("%w: %s", ErrVolumeUnavailable, mount)
	}

	items := make([]moveItem, 0, len(clean))
	var total, largest int64
	for _, src := range clean {
		plan, err := s.deps.Copier.Plan(ctx, src)
		if err != nil {
			return volume.VolumeInfo{}, nil, err
		}
		items = append(items, moveItem{src: src, plan: plan})
		total += plan.Bytes
		largest = max(largest, plan.LargestFile)
	}
	if limit := volume.MaxFileBytes(vol.FSType); limit > 0 && largest > limit {
		return volume.VolumeInfo{}, nil, ErrFileTooLarge
	}
	if volume.MoveSpaceNeeded(total) > vol.Free {
		return volume.VolumeInfo{}, nil, fmt.Errorf("%w: %d bytes needed, %d free", ErrNotEnoughSpace, volume.MoveSpaceNeeded(total), vol.Free)
	}
	return vol, items, nil
}

func (s *MoveService) exists(path string) bool {
	// Anything but "does not exist" counts as taken; the copier never
	// overwrites in any case.
	_, err := s.deps.FS.Stat(path)
	return !errors.Is(err, fs.ErrNotExist)
}
