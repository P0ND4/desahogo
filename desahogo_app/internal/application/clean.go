package application

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

var (
	// ErrUnknownTarget is returned when a quick clean target ID does not exist.
	ErrUnknownTarget = errors.New("unknown quick clean target")
	// ErrUnsafePath is returned when a path is protected from being trashed.
	ErrUnsafePath = errors.New("path is protected and cannot be moved to the Trash")
)

// TargetPreview is a quick clean target with the space it would free.
type TargetPreview struct {
	domain.CleanupTarget
	Bytes int64 `json:"bytes"`
	Items int   `json:"items"`
}

// CleanPreview lists what quick clean would move to the Trash.
type CleanPreview struct {
	Targets    []TargetPreview `json:"targets"`
	TotalBytes int64           `json:"totalBytes"`
}

// CleanFailure is an item that could not be moved to the Trash.
type CleanFailure struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// CleanResult summarizes a quick clean run.
type CleanResult struct {
	MovedBytes int64          `json:"movedBytes"`
	MovedItems int            `json:"movedItems"`
	Failures   []CleanFailure `json:"failures"`
}

// QuickCleanService previews and runs the quick clean, always via the Trash.
type QuickCleanService struct {
	home    string
	bin     TrashBin
	meter   SizeMeter
	targets []domain.CleanupTarget
}

// NewQuickCleanService wires the quick clean use case for a user home.
func NewQuickCleanService(home string, bin TrashBin, meter SizeMeter) *QuickCleanService {
	return &QuickCleanService{home: home, bin: bin, meter: meter, targets: domain.QuickCleanTargets(home)}
}

// Preview measures every target without modifying anything.
func (s *QuickCleanService) Preview(ctx context.Context) (CleanPreview, error) {
	out := CleanPreview{Targets: []TargetPreview{}}
	for _, t := range s.targets {
		tp := TargetPreview{CleanupTarget: t}
		for _, child := range children(t.Path) {
			if err := ctx.Err(); err != nil {
				return CleanPreview{}, err
			}
			size, _ := s.meter.Size(ctx, child) // unreadable items count as 0
			tp.Bytes += size
			tp.Items++
		}
		out.Targets = append(out.Targets, tp)
		out.TotalBytes += tp.Bytes
	}
	return out, nil
}

// Run moves the children of the selected targets to the Trash. Items that
// fail (in use, protected by macOS) are reported and skipped.
func (s *QuickCleanService) Run(ctx context.Context, targetIDs []string) (CleanResult, error) {
	selected := make([]domain.CleanupTarget, 0, len(targetIDs))
	for _, id := range targetIDs {
		t, ok := s.target(id)
		if !ok {
			return CleanResult{}, fmt.Errorf("%w: %s", ErrUnknownTarget, id)
		}
		selected = append(selected, t)
	}

	res := CleanResult{Failures: []CleanFailure{}}
	for _, t := range selected {
		for _, child := range children(t.Path) {
			if err := ctx.Err(); err != nil {
				return res, err
			}
			size, _ := s.meter.Size(ctx, child)
			if err := s.bin.Trash(child); err != nil {
				res.Failures = append(res.Failures, CleanFailure{Path: child, Reason: err.Error()})
				continue
			}
			res.MovedBytes += size
			res.MovedItems++
		}
	}
	return res, nil
}

// MoveToTrash moves one user-selected item to the Trash after the safety guard.
func (s *QuickCleanService) MoveToTrash(path string) error {
	if !domain.IsSafeToTrash(s.home, path) {
		return fmt.Errorf("%w: %s", ErrUnsafePath, path)
	}
	return s.bin.Trash(filepath.Clean(path))
}

// EmptyTrash permanently deletes the Trash contents.
func (s *QuickCleanService) EmptyTrash() error {
	return s.bin.Empty()
}

func (s *QuickCleanService) target(id string) (domain.CleanupTarget, bool) {
	for _, t := range s.targets {
		if t.ID == id {
			return t, true
		}
	}
	return domain.CleanupTarget{}, false
}

// children lists the direct children of dir; a missing dir has none.
func children(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.Name() == ".DS_Store" {
			continue
		}
		out = append(out, filepath.Join(dir, e.Name()))
	}
	return out
}
