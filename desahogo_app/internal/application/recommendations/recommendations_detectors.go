package recommendations

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

// Detectors only read: they run probe commands (df, --dry-run, list) and stat files.

func (s *RecommendationsService) probe(ctx context.Context, cmd recommendation.Command) (ports.CommandOutput, error) {
	out, err := s.deps.Runner.Run(ctx, cmd)
	if err != nil && ctx.Err() == nil {
		return out, unavailable(ReasonFailed, firstLine(out.Stderr, err))
	}
	return out, err
}

func (s *RecommendationsService) requireTool(name string) error {
	if _, err := s.deps.Runner.LookPath(name); err != nil {
		return unavailable(ReasonNotInstalled, err.Error())
	}
	return nil
}

func (s *RecommendationsService) detectDocker(ctx context.Context) (Recommendation, error) {
	if err := s.requireTool("docker"); err != nil {
		return Recommendation{}, err
	}
	out, err := s.deps.Runner.Run(ctx, recommendation.Command{Name: "docker", Args: []string{"system", "df", "--format", "{{json .}}"}})
	if err != nil {
		if ctx.Err() != nil {
			return Recommendation{}, ctx.Err()
		}
		msg := firstLine(out.Stderr, err)
		if strings.Contains(strings.ToLower(out.Stderr), "daemon") {
			return Recommendation{}, unavailable(ReasonDaemonNotRunning, msg)
		}
		return Recommendation{}, unavailable(ReasonFailed, msg)
	}
	bytes, err := recommendation.ParseDockerDiskUsage(out.Stdout)
	if err != nil {
		return Recommendation{}, unavailable(ReasonFailed, err.Error())
	}
	// Dangling images are removed too; unused tagged images are not (no -a).
	if dangling, err := s.deps.Runner.Run(ctx, recommendation.Command{Name: "docker",
		Args: []string{"images", "--filter", "dangling=true", "--format", "{{.Size}}"}}); err == nil {
		bytes += recommendation.SumDockerSizes(dangling.Stdout)
	}
	if bytes == 0 {
		return Recommendation{}, unavailable(ReasonNothingToClean, "")
	}
	return Recommendation{Bytes: bytes}, nil
}

func (s *RecommendationsService) detectHomebrew(ctx context.Context) (Recommendation, error) {
	if err := s.requireTool("brew"); err != nil {
		return Recommendation{}, err
	}
	out, err := s.probe(ctx, recommendation.Command{Name: "brew", Args: []string{"cleanup", "--dry-run"}, Env: recommendation.BrewEnv()})
	if err != nil {
		return Recommendation{}, err
	}
	bytes := recommendation.ParseBrewDryRun(out.Stdout + "\n" + out.Stderr)
	if bytes == 0 {
		return Recommendation{}, unavailable(ReasonNothingToClean, "")
	}
	return Recommendation{Bytes: bytes}, nil
}

func (s *RecommendationsService) detectSimulators(ctx context.Context) (Recommendation, error) {
	devices := filepath.Join(s.deps.Home, "Library/Developer/CoreSimulator/Devices")
	// Without simulators, xcrun is not even called: on a Mac without developer
	// tools it would ask to install them.
	if meta, err := s.deps.FS.Stat(devices); err != nil || !meta.IsDir {
		return Recommendation{}, unavailable(ReasonNotInstalled, "no simulators")
	}
	if err := s.requireTool("xcrun"); err != nil {
		return Recommendation{}, err
	}
	out, err := s.probe(ctx, recommendation.Command{Name: "xcrun", Args: []string{"simctl", "list", "devices", "unavailable", "-j"}})
	if err != nil {
		return Recommendation{}, err
	}
	sims, err := recommendation.ParseUnavailableSimulators(out.Stdout)
	if err != nil {
		return Recommendation{}, unavailable(ReasonFailed, err.Error())
	}
	if len(sims) == 0 {
		return Recommendation{}, unavailable(ReasonNothingToClean, "")
	}
	rec := Recommendation{}
	for _, sim := range sims {
		it, err := s.item(ctx, filepath.Join(devices, sim.UDID))
		if err != nil {
			it = RecommendationItem{Path: filepath.Join(devices, sim.UDID)}
		}
		it.Name = sim.Name
		rec.Items = append(rec.Items, it)
		rec.Bytes += it.Bytes
	}
	sortItems(rec.Items)
	return rec, nil
}

func (s *RecommendationsService) detectDeviceSupport(ctx context.Context) (Recommendation, error) {
	rec := Recommendation{}
	for _, platform := range []string{"iOS", "watchOS", "tvOS", "visionOS"} {
		dir := filepath.Join(s.deps.Home, "Library/Developer/Xcode", platform+" DeviceSupport")
		entries, err := s.deps.FS.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsSymlink || strings.HasPrefix(e.Name, ".") {
				continue
			}
			if err := ctx.Err(); err != nil {
				return Recommendation{}, err
			}
			if it, err := s.item(ctx, filepath.Join(dir, e.Name)); err == nil {
				it.Name = platform + " " + e.Name
				rec.Items = append(rec.Items, it)
				rec.Bytes += it.Bytes
			}
		}
	}
	return finishTrash(rec)
}

func (s *RecommendationsService) detectArchives(ctx context.Context) (Recommendation, error) {
	rec := Recommendation{}
	now := s.deps.Now()
	var visit func(dir string, depth int) error
	visit = func(dir string, depth int) error {
		entries, err := s.deps.FS.ReadDir(dir)
		if err != nil {
			return nil
		}
		for _, e := range entries {
			if err := ctx.Err(); err != nil {
				return err
			}
			if !e.IsDir || e.IsSymlink {
				continue
			}
			p := filepath.Join(dir, e.Name)
			if !strings.HasSuffix(e.Name, ".xcarchive") {
				if depth < 4 {
					if err := visit(p, depth+1); err != nil {
						return err
					}
				}
				continue
			}
			meta, err := s.deps.FS.Stat(p)
			if err != nil || now.Sub(meta.Modified) < recommendation.OldArchivesAge {
				continue
			}
			if it, err := s.item(ctx, p); err == nil {
				rec.Items = append(rec.Items, it)
				rec.Bytes += it.Bytes
			}
		}
		return nil
	}
	if err := visit(filepath.Join(s.deps.Home, "Library/Developer/Xcode/Archives"), 0); err != nil {
		return Recommendation{}, err
	}
	return finishTrash(rec)
}

func (s *RecommendationsService) detectOldDownloads(ctx context.Context) (Recommendation, error) {
	dir := filepath.Join(s.deps.Home, "Downloads")
	entries, err := s.deps.FS.ReadDir(dir)
	switch {
	case errors.Is(err, fs.ErrPermission):
		return Recommendation{}, unavailable(ReasonNoPermission, err.Error())
	case err != nil:
		return Recommendation{}, unavailable(ReasonNothingToClean, err.Error())
	}
	rec := Recommendation{}
	now := s.deps.Now()
	for _, e := range entries {
		if e.IsSymlink || strings.HasPrefix(e.Name, ".") {
			continue
		}
		if err := ctx.Err(); err != nil {
			return Recommendation{}, err
		}
		p := filepath.Join(dir, e.Name)
		meta, err := s.deps.FS.Stat(p)
		if err != nil {
			continue
		}
		accessed := meta.Accessed
		if meta.IsDir {
			// Listing a folder updates its access time, so it says nothing about use.
			accessed = time.Time{}
		}
		if !recommendation.IsStale(meta.Modified, accessed, now, recommendation.OldDownloadsAge) {
			continue
		}
		if it, err := s.item(ctx, p); err == nil {
			rec.Items = append(rec.Items, it)
			rec.Bytes += it.Bytes
		}
	}
	return finishTrash(rec)
}

func (s *RecommendationsService) detectLargeOldFiles(ctx context.Context) (Recommendation, error) {
	home := filepath.Clean(s.deps.Home)
	var candidates []ports.FileRecord
	err := s.deps.LargeFiles.Walk(ctx, []string{home}, func(r ports.FileRecord) {
		if r.Size >= recommendation.LargeFileMinBytes && !recommendation.ExcludedFromLargeFiles(home, r.Path) {
			candidates = append(candidates, r)
		}
	}, func(string, error) {})
	if err != nil {
		return Recommendation{}, err
	}
	rec := Recommendation{}
	now := s.deps.Now()
	for _, c := range candidates {
		meta, err := s.deps.FS.Stat(c.Path)
		if err != nil || meta.IsDir || now.Sub(meta.Modified) < recommendation.LargeOldFilesAge {
			continue
		}
		rec.Items = append(rec.Items, RecommendationItem{Path: c.Path, Name: filepath.Base(c.Path), Bytes: c.Size,
			ModifiedMs: meta.Modified.UnixMilli()})
		rec.Bytes += c.Size
	}
	return finishTrash(rec)
}

func (s *RecommendationsService) detectTimeMachine(ctx context.Context) (Recommendation, error) {
	purgeable, _ := s.deps.Purgeable.Purgeable("/") // unknown purgeable space counts as 0
	if purgeable < 0 {
		purgeable = 0
	}
	rec := Recommendation{PurgeableBytes: purgeable, NeedsAdmin: true, Snapshots: []string{}, Commands: []string{}}
	if err := s.requireTool("tmutil"); err != nil {
		return Recommendation{}, err
	}
	out, err := s.probe(ctx, recommendation.Command{Name: "tmutil", Args: []string{"listlocalsnapshots", "/"}})
	if err != nil {
		return Recommendation{}, err
	}
	for _, d := range recommendation.ParseTimeMachineSnapshots(out.Stdout) {
		cmd, err := recommendation.DeleteSnapshotCommand(d)
		if err != nil {
			continue
		}
		rec.Snapshots = append(rec.Snapshots, d)
		rec.Commands = append(rec.Commands, cmd.Display())
	}
	if len(rec.Snapshots) == 0 {
		if purgeable == 0 {
			return Recommendation{}, unavailable(ReasonNothingToClean, "")
		}
		rec.Reason, rec.NeedsAdmin = ReasonNoSnapshots, false
	}
	return rec, nil
}

// item measures one file or folder.
func (s *RecommendationsService) item(ctx context.Context, p string) (RecommendationItem, error) {
	meta, err := s.deps.FS.Stat(p)
	if err != nil {
		return RecommendationItem{}, err
	}
	size := meta.Size
	if meta.IsDir {
		size, _ = s.deps.Meter.Size(ctx, p) // unreadable parts count as 0
	}
	return RecommendationItem{Path: p, Name: filepath.Base(p), Bytes: size, ModifiedMs: meta.Modified.UnixMilli()}, nil
}

func sortItems(items []RecommendationItem) {
	sort.SliceStable(items, func(i, j int) bool { return items[i].Bytes > items[j].Bytes })
}

func finishTrash(rec Recommendation) (Recommendation, error) {
	if len(rec.Items) == 0 {
		return Recommendation{}, unavailable(ReasonNothingToClean, "")
	}
	sortItems(rec.Items)
	return rec, nil
}
