package recommendations

import (
	"context"
	"path/filepath"
	"strings"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/cleanup"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

// Developer tool detectors. Like the others they only read: list commands,
// `--json` info and file metadata.

// realDir reports whether p is a folder inside the home folder reached without
// crossing a symbolic link (Stat does not follow links, so a link is not a folder).
func (s *RecommendationsService) realDir(p string) bool {
	home := filepath.Clean(s.deps.Home)
	p = filepath.Clean(p)
	if !strings.HasPrefix(p, home+"/") {
		return false
	}
	cur := home
	for _, part := range strings.Split(p[len(home)+1:], "/") {
		cur = filepath.Join(cur, part)
		meta, err := s.deps.FS.Stat(cur)
		if err != nil || !meta.IsDir {
			return false
		}
	}
	return true
}

// folderItem measures a fixed folder when it exists, is reached without links
// and may move to the Trash. Empty folders are not offered.
func (s *RecommendationsService) folderItem(ctx context.Context, p string) (RecommendationItem, bool) {
	if !s.realDir(p) || !cleanup.IsSafeToTrash(s.deps.Home, p) {
		return RecommendationItem{}, false
	}
	it, err := s.item(ctx, p)
	if err != nil || it.Bytes <= 0 {
		return RecommendationItem{}, false
	}
	return it, true
}

// children lists the visible, non-link entries of a real folder.
func (s *RecommendationsService) children(dir string) []ports.DirEntry {
	if !s.realDir(dir) {
		return nil
	}
	entries, err := s.deps.FS.ReadDir(dir)
	if err != nil {
		return nil
	}
	out := entries[:0:0]
	for _, e := range entries {
		if !e.IsSymlink && !strings.HasPrefix(e.Name, ".") {
			out = append(out, e)
		}
	}
	return out
}

// childItem measures one entry found by children.
func (s *RecommendationsService) childItem(ctx context.Context, p string) (RecommendationItem, bool) {
	if !cleanup.IsSafeToTrash(s.deps.Home, p) {
		return RecommendationItem{}, false
	}
	it, err := s.item(ctx, p)
	if err != nil || it.Bytes <= 0 {
		return RecommendationItem{}, false
	}
	return it, true
}

func (rec *Recommendation) add(it RecommendationItem) {
	rec.Items = append(rec.Items, it)
	rec.Bytes += it.Bytes
}

func (s *RecommendationsService) detectSimRuntimes(ctx context.Context) (Recommendation, error) {
	// As with unavailable simulators, xcrun is not called without simulators.
	if meta, err := s.deps.FS.Stat(filepath.Join(s.deps.Home, "Library/Developer/CoreSimulator")); err != nil || !meta.IsDir {
		return Recommendation{}, unavailable(ReasonNotInstalled, "no simulators")
	}
	if err := s.requireTool("xcrun"); err != nil {
		return Recommendation{}, err
	}
	out, err := s.probe(ctx, recommendation.Command{Name: "xcrun", Args: []string{"simctl", "runtime", "list", "-j"}})
	if err != nil {
		return Recommendation{}, err
	}
	runtimes, err := recommendation.ParseSimRuntimes(out.Stdout)
	if err != nil {
		return Recommendation{}, unavailable(ReasonFailed, err.Error())
	}
	newest := recommendation.NewestRuntimes(runtimes)
	rec := Recommendation{}
	for _, r := range runtimes {
		cmd, err := recommendation.DeleteSimRuntimeCommand(r.Identifier)
		if err != nil {
			continue
		}
		it := RecommendationItem{Path: r.Identifier, Name: r.Label(), Bytes: r.Bytes, Command: cmd.Display()}
		if !r.LastUsed.IsZero() {
			it.LastUsedMs = r.LastUsed.UnixMilli()
		}
		if newest[r.Identifier] {
			it.Deselected, it.Note = true, NoteNewestRuntime
		}
		rec.add(it)
	}
	return finishItemCommands(rec)
}

func (s *RecommendationsService) detectOllama(ctx context.Context) (Recommendation, error) {
	if err := s.requireTool("ollama"); err != nil {
		return Recommendation{}, err
	}
	out, err := s.deps.Runner.Run(ctx, recommendation.Command{Name: "ollama", Args: []string{"list"}})
	if err != nil {
		if ctx.Err() != nil {
			return Recommendation{}, ctx.Err()
		}
		msg := firstLine(out.Stderr, err)
		o := strings.ToLower(out.Stderr + out.Stdout)
		if strings.Contains(o, "could not connect") || strings.Contains(o, "connection refused") ||
			strings.Contains(o, "is it running") {
			return Recommendation{}, unavailable(ReasonServerNotRunning, msg)
		}
		return Recommendation{}, unavailable(ReasonFailed, msg)
	}
	models, err := recommendation.ParseOllamaList(out.Stdout)
	if err != nil {
		return Recommendation{}, unavailable(ReasonFailed, err.Error())
	}
	rec := Recommendation{}
	for _, m := range models {
		cmd, err := recommendation.OllamaRemoveCommand(m.Name)
		if err != nil {
			continue
		}
		// Models are chosen downloads, not caches: the user opts in to each one.
		rec.add(RecommendationItem{Path: m.Name, Name: m.Name, Bytes: m.Bytes, Command: cmd.Display(), Deselected: true})
	}
	return finishItemCommands(rec)
}

func finishItemCommands(rec Recommendation) (Recommendation, error) {
	rec, err := finishTrash(rec)
	if err != nil {
		return rec, err
	}
	rec.Commands = make([]string, 0, len(rec.Items))
	for _, it := range rec.Items {
		rec.Commands = append(rec.Commands, it.Command)
	}
	return rec, nil
}

func (s *RecommendationsService) detectConda(ctx context.Context) (Recommendation, error) {
	if err := s.requireTool("conda"); err != nil {
		return Recommendation{}, err
	}
	out, err := s.probe(ctx, recommendation.Command{Name: "conda", Args: []string{"info", "--json"}})
	if err != nil {
		return Recommendation{}, err
	}
	dirs, err := recommendation.ParseCondaPkgsDirs(out.Stdout)
	if err != nil {
		return Recommendation{}, unavailable(ReasonFailed, err.Error())
	}
	// An upper bound: `conda clean --all` keeps the packages environments still use.
	var bytes int64
	for _, d := range dirs {
		if meta, err := s.deps.FS.Stat(d); err == nil && meta.IsDir {
			n, _ := s.deps.Meter.Size(ctx, d)
			bytes += n
		}
	}
	if bytes == 0 {
		return Recommendation{}, unavailable(ReasonNothingToClean, "")
	}
	return Recommendation{Bytes: bytes}, nil
}

func (s *RecommendationsService) detectAndroid(ctx context.Context) (Recommendation, error) {
	rec := Recommendation{}
	avd := filepath.Join(s.deps.Home, ".android/avd")
	for _, e := range s.children(avd) {
		isAVD := e.IsDir && strings.HasSuffix(e.Name, ".avd")
		isINI := !e.IsDir && strings.HasSuffix(e.Name, ".ini")
		if !isAVD && !isINI {
			continue
		}
		if it, ok := s.childItem(ctx, filepath.Join(avd, e.Name)); ok {
			// An emulator holds its apps and data: the user opts in.
			it.Deselected, it.Note = true, NoteEmulator
			rec.add(it)
		}
	}
	images := filepath.Join(s.deps.Home, "Library/Android/sdk/system-images")
	for _, api := range s.children(images) {
		for _, tag := range s.children(filepath.Join(images, api.Name)) {
			for _, abi := range s.children(filepath.Join(images, api.Name, tag.Name)) {
				if !abi.IsDir {
					continue
				}
				if err := ctx.Err(); err != nil {
					return Recommendation{}, err
				}
				if it, ok := s.childItem(ctx, filepath.Join(images, api.Name, tag.Name, abi.Name)); ok {
					it.Name = api.Name + "/" + tag.Name + "/" + abi.Name
					rec.add(it)
				}
			}
		}
	}
	return finishTrash(rec)
}

func (s *RecommendationsService) detectLMStudio(ctx context.Context) (Recommendation, error) {
	rec := Recommendation{}
	for _, root := range []string{".lmstudio/models", ".cache/lm-studio/models"} {
		dir := filepath.Join(s.deps.Home, root)
		for _, pub := range s.children(dir) {
			for _, model := range s.children(filepath.Join(dir, pub.Name)) {
				if !model.IsDir {
					continue
				}
				if it, ok := s.childItem(ctx, filepath.Join(dir, pub.Name, model.Name)); ok {
					it.Name = pub.Name + "/" + model.Name
					// Like Ollama models, the user chooses which ones to remove.
					it.Deselected = true
					rec.add(it)
				}
			}
		}
	}
	return finishTrash(rec)
}

func (s *RecommendationsService) detectPackageCaches(ctx context.Context) (Recommendation, error) {
	h := s.deps.Home
	rec := Recommendation{}
	pip := filepath.Join(h, "Library/Caches/pip")
	for _, e := range s.children(pip) {
		if it, ok := s.childItem(ctx, filepath.Join(pip, e.Name)); ok {
			it.Name, it.Group = "pip/"+e.Name, "pip"
			rec.add(it)
		}
	}
	fixed := []struct{ group, rel, note, name string }{
		{"Cargo", ".cargo/registry/cache", "", "Cargo registry cache"},
		{"Cargo", ".cargo/git/checkouts", "", "Cargo git checkouts"},
		{"NuGet", ".nuget/packages", NoteRedownload, "NuGet packages"},
		{"CocoaPods", "Library/Caches/CocoaPods", "", "CocoaPods cache"},
	}
	for _, f := range fixed {
		if it, ok := s.folderItem(ctx, filepath.Join(h, f.rel)); ok {
			it.Name, it.Group, it.Note = f.name, f.group, f.note
			rec.add(it)
		}
	}
	return finishTrash(rec)
}

// cacheApp is an app whose cache folders are offered, and where they are.
type cacheApp struct {
	name   string
	bundle string
	dirs   []string
}

func cacheApps() []cacheApp {
	slack := []string{"Cache", "Code Cache", "Service Worker/CacheStorage"}
	var slackDirs []string
	for _, base := range []string{"Library/Application Support/Slack",
		"Library/Containers/com.tinyspeck.slackmacgap/Data/Library/Application Support/Slack"} {
		for _, d := range slack {
			slackDirs = append(slackDirs, base+"/"+d)
		}
	}
	return []cacheApp{
		{"Slack", "Slack.app", slackDirs},
		{"Discord", "Discord.app", []string{"Library/Application Support/discord/Cache",
			"Library/Application Support/discord/Code Cache", "Library/Application Support/discord/GPUCache"}},
		{"Spotify", "Spotify.app", []string{"Library/Application Support/Spotify/PersistentCache"}},
	}
}

// runningApps reports which cache apps have a running process.
func (s *RecommendationsService) runningApps(ctx context.Context) (map[string]bool, error) {
	running := map[string]bool{}
	if s.deps.Processes == nil {
		return running, nil
	}
	exes, err := s.deps.Processes.Executables(ctx)
	if err != nil {
		return nil, err
	}
	for _, app := range cacheApps() {
		marker := "/" + app.bundle + "/Contents/"
		for _, exe := range exes {
			if strings.Contains(exe, marker) {
				running[app.name] = true
				break
			}
		}
	}
	return running, nil
}

// appRunning is used right before trashing a cache: an unknown answer counts as running.
func (s *RecommendationsService) appRunning(ctx context.Context, app string) bool {
	running, err := s.runningApps(ctx)
	return err != nil || running[app]
}

func (s *RecommendationsService) detectAppCaches(ctx context.Context) (Recommendation, error) {
	running, err := s.runningApps(ctx)
	if err != nil {
		running = map[string]bool{}
	}
	rec := Recommendation{}
	for _, app := range cacheApps() {
		for _, rel := range app.dirs {
			it, ok := s.folderItem(ctx, filepath.Join(s.deps.Home, rel))
			if !ok {
				continue
			}
			it.Name, it.Group = app.name+" · "+filepath.Base(rel), app.name
			if running[app.name] {
				it.Deselected, it.Note = true, NoteAppRunning
			}
			rec.add(it)
		}
	}
	return finishTrash(rec)
}
