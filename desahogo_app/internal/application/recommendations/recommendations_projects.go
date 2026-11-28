package recommendations

import (
	"context"
	"path/filepath"
	"strings"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/cleanup"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

// Limits of the search for forgotten projects in the home folder.
const (
	// projectWalkDepth is how deep below the home folder projects are looked for.
	projectWalkDepth = 6
	// projectWalkMaxDirs bounds how many folders one analysis lists.
	projectWalkMaxDirs = 200_000
	// projectSourceEntries bounds how many entries of each source folder are dated.
	projectSourceEntries = 500
	// projectManifestMax bounds how much of a project manifest is read.
	projectManifestMax = 1 << 20
)

// project is a folder with a project marker file, as seen right now.
type project struct {
	// lastUsed is the newest modification among its files and source folders,
	// leaving out the regenerable folders themselves.
	lastUsed  time.Time
	artifacts []string
	// container is set when the project holds other projects (a solution,
	// a multi-module build or a workspace).
	container bool
}

func projectEntries(entries []ports.DirEntry) []recommendation.ProjectEntry {
	out := make([]recommendation.ProjectEntry, 0, len(entries))
	for _, e := range entries {
		out = append(out, recommendation.ProjectEntry{Name: e.Name, IsDir: e.IsDir && !e.IsSymlink})
	}
	return out
}

// inspectProject dates a project folder and lists which of its regenerable
// folders exist. ok is false when dir is not a project.
func (s *RecommendationsService) inspectProject(dir string, entries []ports.DirEntry) (project, bool) {
	pe := projectEntries(entries)
	if !recommendation.IsProject(pe) {
		return project{}, false
	}
	var p project
	p.container = recommendation.IsProjectContainer(pe, func(name string) []byte { return s.manifest(dir, name) })
	candidates := map[string]bool{}
	for _, c := range recommendation.ProjectArtifactCandidates(pe) {
		candidates[c] = true
	}
	for _, c := range s.frameworkArtifacts(dir, entries) {
		candidates[c] = true
	}
	seen := func(t time.Time) {
		if t.After(p.lastUsed) {
			p.lastUsed = t
		}
	}
	for _, e := range entries {
		if e.Name == ".DS_Store" {
			continue
		}
		path := filepath.Join(dir, e.Name)
		if candidates[e.Name] {
			if s.isArtifact(path, e) {
				p.artifacts = append(p.artifacts, path)
			}
			continue
		}
		meta, err := s.deps.FS.Stat(path)
		if err != nil {
			continue
		}
		seen(meta.Modified)
		if !e.IsDir || e.IsSymlink || strings.HasPrefix(e.Name, ".") {
			continue
		}
		// Editing a file inside a source folder may not change the folder's date.
		children, err := s.deps.FS.ReadDir(path)
		if err != nil {
			continue
		}
		for i, c := range children {
			if i >= projectSourceEntries {
				break
			}
			// In a container, the subfolders are its projects: their build
			// folders do not count as using it.
			if c.Name == ".DS_Store" || (p.container && c.IsDir && recommendation.IsArtifactName(c.Name)) {
				continue
			}
			if m, err := s.deps.FS.Stat(filepath.Join(path, c.Name)); err == nil {
				seen(m.Modified)
			}
		}
	}
	return p, true
}

// manifest reads a project's top-level file, or returns nil.
func (s *RecommendationsService) manifest(dir, name string) []byte {
	if s.deps.Files == nil {
		return nil
	}
	b, err := s.deps.Files.ReadFile(filepath.Join(dir, name), projectManifestMax)
	if err != nil {
		return nil
	}
	return b
}

// frameworkArtifacts returns the framework build folders a Node project uses,
// read from its package.json.
func (s *RecommendationsService) frameworkArtifacts(dir string, entries []ports.DirEntry) []string {
	if s.deps.Files == nil {
		return nil
	}
	for _, e := range entries {
		if e.Name == "package.json" && !e.IsDir && !e.IsSymlink {
			return recommendation.FrameworkArtifacts(s.manifest(dir, e.Name))
		}
	}
	return nil
}

// isArtifact reports whether a candidate entry really is a regenerable folder
// that may move to the Trash.
func (s *RecommendationsService) isArtifact(path string, e ports.DirEntry) bool {
	if !e.IsDir || e.IsSymlink || !cleanup.IsSafeToTrash(s.deps.Home, path) {
		return false
	}
	if meta, err := s.deps.FS.Stat(path); err != nil || !meta.IsDir {
		return false
	}
	if recommendation.ArtifactNeedsVenvMarker(e.Name) {
		cfg, err := s.deps.FS.Stat(filepath.Join(path, "pyvenv.cfg"))
		return err == nil && !cfg.IsDir
	}
	return true
}

func (s *RecommendationsService) detectForgottenProjects(ctx context.Context) (Recommendation, error) {
	home := filepath.Clean(s.deps.Home)
	now := s.deps.Now()
	rec := Recommendation{}
	visited := 0
	// containerUsed is when the enclosing project containers were last used;
	// inContainer is false outside of any container.
	var visit func(dir string, depth int, inContainer bool, containerUsed time.Time) error
	visit = func(dir string, depth int, inContainer bool, containerUsed time.Time) error {
		entries, err := s.deps.FS.ReadDir(dir)
		if err != nil {
			return nil
		}
		if depth > 0 {
			if p, ok := s.inspectProject(dir, entries); ok {
				// A project in a container is forgotten only when the
				// container is untouched too.
				used := p.lastUsed
				if inContainer && containerUsed.After(used) {
					used = containerUsed
				}
				if now.Sub(used) >= recommendation.ForgottenProjectAge {
					s.addProject(ctx, &rec, dir, p, used)
				}
				if !p.container {
					// A project is not searched further: nested folders are its own.
					return nil
				}
				inContainer, containerUsed = true, used
			}
		}
		if depth >= projectWalkDepth {
			return nil
		}
		for _, e := range entries {
			if err := ctx.Err(); err != nil {
				return err
			}
			if !e.IsDir || e.IsSymlink || recommendation.SkipDirInProjectWalk(e.Name, depth+1) ||
				(inContainer && recommendation.IsArtifactName(e.Name)) {
				continue
			}
			if visited++; visited > projectWalkMaxDirs {
				return nil
			}
			if err := visit(filepath.Join(dir, e.Name), depth+1, inContainer, containerUsed); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(home, 0, false, time.Time{}); err != nil {
		return Recommendation{}, err
	}
	return finishTrash(rec)
}

func (s *RecommendationsService) addProject(ctx context.Context, rec *Recommendation, dir string, p project, used time.Time) {
	for _, a := range p.artifacts {
		it, err := s.item(ctx, a)
		if err != nil || it.Bytes <= 0 {
			continue
		}
		it.Name = filepath.Base(dir) + "/" + filepath.Base(a)
		it.Group = dir
		it.LastUsedMs = used.UnixMilli()
		rec.Items = append(rec.Items, it)
		rec.Bytes += it.Bytes
	}
}

// stillForgotten re-checks a forgotten project's folder right before it moves:
// the project must still be of the same type and still be untouched, and so
// must every project container it is in. A project inside a project that is
// not a container was never offered, so it no longer matches.
func (s *RecommendationsService) stillForgotten(artifactPath string) bool {
	dir := filepath.Dir(artifactPath)
	entries, err := s.deps.FS.ReadDir(dir)
	if err != nil {
		return false
	}
	p, ok := s.inspectProject(dir, entries)
	if !ok || s.deps.Now().Sub(p.lastUsed) < recommendation.ForgottenProjectAge {
		return false
	}
	found := false
	for _, a := range p.artifacts {
		found = found || a == artifactPath
	}
	if !found {
		return false
	}
	home := filepath.Clean(s.deps.Home)
	for up := filepath.Dir(dir); up != home && strings.HasPrefix(up, home+"/"); up = filepath.Dir(up) {
		entries, err := s.deps.FS.ReadDir(up)
		if err != nil {
			return false
		}
		c, ok := s.inspectProject(up, entries)
		if !ok {
			continue
		}
		if !c.container || s.deps.Now().Sub(c.lastUsed) < recommendation.ForgottenProjectAge {
			return false
		}
	}
	return true
}
