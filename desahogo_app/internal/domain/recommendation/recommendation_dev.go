package recommendation

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ForgottenProjectAge is how long a project must go untouched before its
// regenerable build and dependency folders are suggested.
const ForgottenProjectAge = 90 * 24 * time.Hour

// ErrInvalidItem is returned for an item identifier that cannot be put in a command.
var ErrInvalidItem = errors.New("invalid item")

// HasItemCommands reports whether a command recommendation runs one command per
// selected item instead of a single fixed command.
func HasItemCommands(id RecommendationID) bool {
	return id == RecSimRuntimes || id == RecOllama
}

// NeedsItemChoice reports whether every item of a recommendation starts
// unselected, so the user must pick them in the app. The command line, which
// only applies the items selected by default, refuses these.
func NeedsItemChoice(id RecommendationID) bool { return id == RecLMStudio }

// ItemCommand builds the command that removes one selected item of a
// recommendation with per-item commands. The key is validated strictly.
func ItemCommand(id RecommendationID, key string) (Command, error) {
	switch id {
	case RecSimRuntimes:
		return DeleteSimRuntimeCommand(key)
	case RecOllama:
		return OllamaRemoveCommand(key)
	}
	return Command{}, fmt.Errorf("%w: %s has no item commands", ErrInvalidItem, id)
}

// DeleteSimRuntimeCommand deletes one simulator runtime by its identifier (a UUID).
func DeleteSimRuntimeCommand(identifier string) (Command, error) {
	if !IsValidUDID(identifier) {
		return Command{}, fmt.Errorf("%w: runtime %q", ErrInvalidItem, identifier)
	}
	return Command{Name: "xcrun", Args: []string{"simctl", "runtime", "delete", identifier}}, nil
}

var ollamaNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*(?:/[A-Za-z0-9][A-Za-z0-9._-]*)*(?::[A-Za-z0-9][A-Za-z0-9._-]*)?$`)

// IsValidOllamaModel reports whether s is an Ollama model name such as
// "llama3.2:latest" or "hf.co/user/model:Q4_K_M". No segment may start with a
// dot or a dash, so names can never be options or relative paths.
func IsValidOllamaModel(s string) bool {
	return len(s) <= 200 && ollamaNameRe.MatchString(s)
}

// OllamaRemoveCommand deletes one Ollama model by name.
func OllamaRemoveCommand(name string) (Command, error) {
	if !IsValidOllamaModel(name) {
		return Command{}, fmt.Errorf("%w: model %q", ErrInvalidItem, name)
	}
	return Command{Name: "ollama", Args: []string{"rm", name}}, nil
}

// SimRuntime is an installed simulator runtime.
type SimRuntime struct {
	Identifier string
	Platform   string
	Version    string
	Build      string
	Bytes      int64
	LastUsed   time.Time
}

// Label is how the runtime is shown, e.g. "iOS 17.5 (21F79)".
func (r SimRuntime) Label() string {
	l := r.Platform + " " + r.Version
	if r.Build != "" {
		l += " (" + r.Build + ")"
	}
	return l
}

var simPlatforms = map[string]string{
	"com.apple.platform.iphonesimulator":  "iOS",
	"com.apple.platform.watchsimulator":   "watchOS",
	"com.apple.platform.appletvsimulator": "tvOS",
	"com.apple.platform.xrsimulator":      "visionOS",
}

// ParseSimRuntimes reads `xcrun simctl runtime list -j`. Only runtimes that
// simctl says are deletable and that have a valid identifier are returned.
func ParseSimRuntimes(out string) ([]SimRuntime, error) {
	var doc map[string]struct {
		Identifier         string `json:"identifier"`
		Build              string `json:"build"`
		Deletable          bool   `json:"deletable"`
		PlatformIdentifier string `json:"platformIdentifier"`
		SizeBytes          int64  `json:"sizeBytes"`
		Version            string `json:"version"`
		LastUsedAt         string `json:"lastUsedAt"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		return nil, fmt.Errorf("unexpected simctl output: %w", err)
	}
	rs := []SimRuntime{}
	for _, d := range doc {
		if !d.Deletable || !IsValidUDID(d.Identifier) {
			continue
		}
		platform, ok := simPlatforms[d.PlatformIdentifier]
		if !ok {
			platform = "Simulator"
		}
		r := SimRuntime{Identifier: d.Identifier, Platform: platform, Version: d.Version, Build: d.Build, Bytes: d.SizeBytes}
		if t, err := time.Parse(time.RFC3339, d.LastUsedAt); err == nil {
			r.LastUsed = t
		}
		rs = append(rs, r)
	}
	return rs, nil
}

// CompareVersions compares dotted numeric versions: -1, 0 or 1.
func CompareVersions(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
	}
	return 0
}

// NewestRuntimes returns the identifiers of the newest runtime of each platform.
func NewestRuntimes(rs []SimRuntime) map[string]bool {
	newest := map[string]SimRuntime{}
	for _, r := range rs {
		if cur, ok := newest[r.Platform]; !ok || CompareVersions(r.Version, cur.Version) > 0 {
			newest[r.Platform] = r
		}
	}
	out := make(map[string]bool, len(newest))
	for _, r := range newest {
		out[r.Identifier] = true
	}
	return out
}

// OllamaModel is one model listed by `ollama list`.
type OllamaModel struct {
	Name  string
	Bytes int64
}

// ParseOllamaList reads `ollama list`. Its sizes use decimal units. Models whose
// name could not be passed safely to `ollama rm` are left out.
func ParseOllamaList(out string) ([]OllamaModel, error) {
	models := []OllamaModel{}
	sc := bufio.NewScanner(strings.NewReader(out))
	header := false
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 0 {
			continue
		}
		if !header {
			if f[0] != "NAME" {
				return nil, errors.New("unexpected ollama output")
			}
			header = true
			continue
		}
		if len(f) < 4 || !IsValidOllamaModel(f[0]) {
			continue
		}
		models = append(models, OllamaModel{Name: f[0], Bytes: parseSize(f[2]+" "+f[3], 1000)})
	}
	if !header {
		return nil, errors.New("empty ollama output")
	}
	return models, nil
}

// ProjectEntry is one top-level entry of a folder checked for a project.
type ProjectEntry struct {
	Name  string
	IsDir bool
}

// projectType describes how a kind of project is recognized and which of its
// top-level folders its tools regenerate.
type projectType struct {
	markers   []string
	suffixes  []string
	artifacts []string
}

var projectTypes = []projectType{
	// dist is left out: it can be committed source. .next and .nuxt come from
	// FrameworkArtifacts, only for projects that use the framework.
	{markers: []string{"package.json"}, artifacts: []string{"node_modules"}},
	{markers: []string{"pyproject.toml", "requirements.txt", "setup.py"}, artifacts: []string{".venv", "venv"}},
	{markers: []string{"Cargo.toml", "pom.xml"}, artifacts: []string{"target"}},
	{suffixes: []string{".csproj", ".sln", ".fsproj", ".vbproj"}, artifacts: []string{"bin", "obj"}},
	{markers: []string{"build.gradle", "build.gradle.kts", "settings.gradle", "settings.gradle.kts"},
		artifacts: []string{"build", ".gradle"}},
	{markers: []string{"Podfile"}, artifacts: []string{"Pods"}},
	// Recognized as projects, but nothing of theirs is suggested.
	{markers: []string{"go.mod", "Gemfile", "composer.json"}},
}

func (pt projectType) matches(e ProjectEntry) bool {
	if e.IsDir {
		return false
	}
	for _, m := range pt.markers {
		if e.Name == m {
			return true
		}
	}
	for _, s := range pt.suffixes {
		if strings.HasSuffix(e.Name, s) && len(e.Name) > len(s) {
			return true
		}
	}
	return false
}

// IsProject reports whether a folder's top-level entries contain a project marker file.
func IsProject(entries []ProjectEntry) bool {
	for _, pt := range projectTypes {
		for _, e := range entries {
			if pt.matches(e) {
				return true
			}
		}
	}
	return false
}

// ProjectArtifactCandidates returns the names of the top-level folders the
// project's tools regenerate, only for the project types whose marker files
// are present. Folders still need to exist and, for virtualenvs, contain
// pyvenv.cfg.
func ProjectArtifactCandidates(entries []ProjectEntry) []string {
	var out []string
	for _, pt := range projectTypes {
		for _, e := range entries {
			if pt.matches(e) {
				out = append(out, pt.artifacts...)
				break
			}
		}
	}
	return out
}

// containerMarkers are files that make a project folder hold other projects.
var containerMarkers = []string{"settings.gradle", "settings.gradle.kts", "pnpm-workspace.yaml"}

var xmlComment = regexp.MustCompile(`(?s)<!--.*?-->`)

// IsProjectContainer reports whether a project folder holds other projects
// in its subfolders: a .NET solution, a Gradle multi-project build, a Maven
// parent with modules, npm, yarn or pnpm workspaces, or a Cargo workspace.
// manifest returns the content of a top-level file, or nil when unreadable.
func IsProjectContainer(entries []ProjectEntry, manifest func(name string) []byte) bool {
	for _, e := range entries {
		if e.IsDir {
			continue
		}
		switch {
		case strings.HasSuffix(e.Name, ".sln") && len(e.Name) > len(".sln"):
			return true
		case slices.Contains(containerMarkers, e.Name):
			return true
		case e.Name == "package.json" && packageHasWorkspaces(manifest(e.Name)):
			return true
		case e.Name == "Cargo.toml" && cargoIsWorkspace(manifest(e.Name)):
			return true
		case e.Name == "pom.xml" && strings.Contains(xmlComment.ReplaceAllString(string(manifest(e.Name)), ""), "<modules>"):
			return true
		}
	}
	return false
}

func packageHasWorkspaces(b []byte) bool {
	var doc struct {
		Workspaces json.RawMessage `json:"workspaces"`
	}
	if b == nil || json.Unmarshal(b, &doc) != nil {
		return false
	}
	var list []string
	if json.Unmarshal(doc.Workspaces, &list) == nil {
		return len(list) > 0
	}
	var obj struct {
		Packages []string `json:"packages"`
	}
	return json.Unmarshal(doc.Workspaces, &obj) == nil && len(obj.Packages) > 0
}

func cargoIsWorkspace(b []byte) bool {
	for _, line := range strings.Split(string(b), "\n") {
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		if line == "[workspace]" || strings.HasPrefix(line, "[workspace.") {
			return true
		}
	}
	return false
}

// IsArtifactName reports whether name is a folder some project type
// regenerates. Inside a project container such folders are never walked
// into, and they do not date the container.
func IsArtifactName(name string) bool {
	for _, pt := range projectTypes {
		if slices.Contains(pt.artifacts, name) {
			return true
		}
	}
	for _, f := range frameworkArtifacts {
		if f.dir == name {
			return true
		}
	}
	return false
}

// frameworkArtifacts are the build folders of Node frameworks, by package.
var frameworkArtifacts = []struct{ pkg, dir string }{{"next", ".next"}, {"nuxt", ".nuxt"}}

// FrameworkArtifacts returns the framework build folders (.next, .nuxt) a
// Node project regenerates, given its package.json: only those whose framework
// is in its dependencies or devDependencies.
func FrameworkArtifacts(packageJSON []byte) []string {
	var doc struct {
		Dependencies    map[string]json.RawMessage `json:"dependencies"`
		DevDependencies map[string]json.RawMessage `json:"devDependencies"`
	}
	if json.Unmarshal(packageJSON, &doc) != nil {
		return nil
	}
	var out []string
	for _, f := range frameworkArtifacts {
		_, dep := doc.Dependencies[f.pkg]
		_, dev := doc.DevDependencies[f.pkg]
		if dep || dev {
			out = append(out, f.dir)
		}
	}
	return out
}

// ArtifactNeedsVenvMarker reports whether an artifact folder is a Python
// virtualenv, which is only offered when it contains pyvenv.cfg.
func ArtifactNeedsVenvMarker(name string) bool { return name == ".venv" || name == "venv" }

var bundleSuffixes = []string{".app", ".photoslibrary", ".bundle", ".framework", ".xcodeproj", ".xcworkspace",
	".musiclibrary", ".tvlibrary"}

// SkipDirInProjectWalk reports whether the search for projects must not enter
// a folder. depth is 1 for direct children of the home folder.
func SkipDirInProjectWalk(name string, depth int) bool {
	if strings.HasPrefix(name, ".") || name == "node_modules" || name == "Pods" {
		return true
	}
	if depth == 1 && (name == "Library" || name == "Applications") {
		return true
	}
	for _, s := range bundleSuffixes {
		if strings.HasSuffix(name, s) {
			return true
		}
	}
	return false
}

// ParseCondaPkgsDirs reads the package cache folders from `conda info --json`.
// Only absolute paths are kept.
func ParseCondaPkgsDirs(out string) ([]string, error) {
	var doc struct {
		PkgsDirs []string `json:"pkgs_dirs"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		return nil, fmt.Errorf("unexpected conda output: %w", err)
	}
	dirs := []string{}
	for _, d := range doc.PkgsDirs {
		if strings.HasPrefix(d, "/") {
			dirs = append(dirs, filepath.Clean(d))
		}
	}
	return dirs, nil
}
