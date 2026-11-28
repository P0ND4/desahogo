package recommendation

import (
	"errors"
	"reflect"
	"sort"
	"testing"
	"time"
)

// simRuntimesJSON mirrors real `xcrun simctl runtime list -j` output (trimmed).
const simRuntimesJSON = `{
  "B19B1D48-A238-4148-A805-48401E46AD77" : {
    "build" : "23D8133",
    "deletable" : true,
    "identifier" : "B19B1D48-A238-4148-A805-48401E46AD77",
    "kind" : "Patchable Cryptex Disk Image",
    "lastUsedAt" : "2026-11-25T20:04:32Z",
    "platformIdentifier" : "com.apple.platform.iphonesimulator",
    "runtimeIdentifier" : "com.apple.CoreSimulator.SimRuntime.iOS-26-3",
    "sizeBytes" : 8393503393,
    "state" : "Ready",
    "version" : "26.3.1"
  },
  "0A1B2C3D-0000-4000-8000-000000000001" : {
    "build" : "21F79",
    "deletable" : true,
    "identifier" : "0A1B2C3D-0000-4000-8000-000000000001",
    "platformIdentifier" : "com.apple.platform.iphonesimulator",
    "runtimeIdentifier" : "com.apple.CoreSimulator.SimRuntime.iOS-17-5",
    "sizeBytes" : 7000000000,
    "state" : "Ready",
    "version" : "17.5"
  },
  "0A1B2C3D-0000-4000-8000-000000000002" : {
    "build" : "21T575",
    "deletable" : true,
    "identifier" : "0A1B2C3D-0000-4000-8000-000000000002",
    "platformIdentifier" : "com.apple.platform.watchsimulator",
    "runtimeIdentifier" : "com.apple.CoreSimulator.SimRuntime.watchOS-10-5",
    "sizeBytes" : 4000000000,
    "version" : "10.5"
  },
  "0A1B2C3D-0000-4000-8000-000000000003" : {
    "build" : "20A360",
    "deletable" : false,
    "identifier" : "0A1B2C3D-0000-4000-8000-000000000003",
    "platformIdentifier" : "com.apple.platform.iphonesimulator",
    "sizeBytes" : 5000000000,
    "version" : "16.0"
  },
  "not-a-uuid; rm -rf ~" : {
    "deletable" : true,
    "identifier" : "not-a-uuid; rm -rf ~",
    "platformIdentifier" : "com.apple.platform.iphonesimulator",
    "sizeBytes" : 1,
    "version" : "1.0"
  }
}`

func TestParseSimRuntimesKeepsOnlyDeletableValidRuntimes(t *testing.T) {
	rs, err := ParseSimRuntimes(simRuntimesJSON)
	if err != nil {
		t.Fatal(err)
	}
	sort.Slice(rs, func(i, j int) bool { return rs[i].Identifier < rs[j].Identifier })
	if len(rs) != 3 {
		t.Fatalf("want 3 runtimes, got %+v", rs)
	}
	ios := rs[2]
	want := SimRuntime{Identifier: "B19B1D48-A238-4148-A805-48401E46AD77", Platform: "iOS", Version: "26.3.1",
		Build: "23D8133", Bytes: 8393503393, LastUsed: time.Date(2026, 11, 25, 20, 4, 32, 0, time.UTC)}
	if !reflect.DeepEqual(ios, want) {
		t.Fatalf("got %+v\nwant %+v", ios, want)
	}
	if rs[1].Platform != "watchOS" || rs[0].Version != "17.5" {
		t.Fatalf("got %+v", rs)
	}
	if ios.Label() != "iOS 26.3.1 (23D8133)" {
		t.Fatalf("label = %q", ios.Label())
	}
}

func TestParseSimRuntimesRejectsGarbage(t *testing.T) {
	if _, err := ParseSimRuntimes("xcrun: error: unable to find utility"); err == nil {
		t.Fatal("expected an error")
	}
}

func TestNewestRuntimePerPlatform(t *testing.T) {
	rs := []SimRuntime{
		{Identifier: "a", Platform: "iOS", Version: "17.5"},
		{Identifier: "b", Platform: "iOS", Version: "26.3.1"},
		{Identifier: "c", Platform: "iOS", Version: "9.10"},
		{Identifier: "d", Platform: "watchOS", Version: "10.5"},
	}
	got := NewestRuntimes(rs)
	if !reflect.DeepEqual(got, map[string]bool{"b": true, "d": true}) {
		t.Fatalf("got %v", got)
	}
}

func TestCompareVersions(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{{"17.5", "17.5", 0}, {"9.10", "17.0", -1}, {"26.3.1", "26.3", 1}, {"10.0", "9.9", 1}}
	for _, c := range cases {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

func TestDeleteSimRuntimeCommandValidatesTheIdentifier(t *testing.T) {
	cmd, err := DeleteSimRuntimeCommand("B19B1D48-A238-4148-A805-48401E46AD77")
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Name != "xcrun" || !reflect.DeepEqual(cmd.Args, []string{"simctl", "runtime", "delete", "B19B1D48-A238-4148-A805-48401E46AD77"}) {
		t.Fatalf("got %+v", cmd)
	}
	for _, bad := range []string{"", "all", "--all", "B19B1D48-A238-4148-A805-48401E46AD77 x", "../x", "B19B1D48"} {
		if _, err := DeleteSimRuntimeCommand(bad); !errors.Is(err, ErrInvalidItem) {
			t.Errorf("%q: err = %v", bad, err)
		}
	}
}

// ollamaList mirrors real `ollama list` output.
const ollamaList = `NAME                          ID              SIZE      MODIFIED
llama3.2:latest               a80c4f17acd5    2.0 GB    3 weeks ago
hf.co/bartowski/Qwen2.5:Q4_K_M 1f2e3d4c5b6a    4.7 GB    2 months ago
nomic-embed-text:latest       0a109f422b47    274 MB    5 days ago
bad;name:latest               0a109f422b47    1 MB      5 days ago
`

func TestParseOllamaList(t *testing.T) {
	got, err := ParseOllamaList(ollamaList)
	if err != nil {
		t.Fatal(err)
	}
	want := []OllamaModel{
		{Name: "llama3.2:latest", Bytes: 2_000_000_000},
		{Name: "hf.co/bartowski/Qwen2.5:Q4_K_M", Bytes: 4_700_000_000},
		{Name: "nomic-embed-text:latest", Bytes: 274_000_000},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v", got)
	}
	if m, err := ParseOllamaList("NAME ID SIZE MODIFIED\n"); err != nil || len(m) != 0 {
		t.Fatalf("empty list: %v %v", m, err)
	}
	if _, err := ParseOllamaList("Error: could not connect to ollama app"); err == nil {
		t.Fatal("expected an error without the header")
	}
}

func TestOllamaRemoveCommandValidatesTheName(t *testing.T) {
	cmd, err := OllamaRemoveCommand("hf.co/bartowski/Qwen2.5:Q4_K_M")
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Name != "ollama" || !reflect.DeepEqual(cmd.Args, []string{"rm", "hf.co/bartowski/Qwen2.5:Q4_K_M"}) {
		t.Fatalf("got %+v", cmd)
	}
	for _, bad := range []string{"", "-h", "--help", "a b", "a;b", "../etc", "a/../b", "x:", "$(id)", "a\nb"} {
		if _, err := OllamaRemoveCommand(bad); !errors.Is(err, ErrInvalidItem) {
			t.Errorf("%q: err = %v", bad, err)
		}
	}
}

func TestItemCommandOnlyForItemCommandRecommendations(t *testing.T) {
	if !HasItemCommands(RecSimRuntimes) || !HasItemCommands(RecOllama) || HasItemCommands(RecDocker) {
		t.Fatal("wrong item-command set")
	}
	if _, err := ItemCommand(RecDocker, "x"); !errors.Is(err, ErrInvalidItem) {
		t.Fatalf("err = %v", err)
	}
	if c, err := ItemCommand(RecOllama, "llama3.2:latest"); err != nil || c.Display() != "ollama rm llama3.2:latest" {
		t.Fatalf("got %v %v", c, err)
	}
}

func TestCondaCleanIsAFixedCommand(t *testing.T) {
	c, ok := ActionCommand(RecConda)
	if !ok || c.Display() != "conda clean --all --yes" {
		t.Fatalf("got %+v", c)
	}
}

func entries(names ...string) []ProjectEntry {
	out := make([]ProjectEntry, 0, len(names))
	for _, n := range names {
		isDir := n[len(n)-1] == '/'
		if isDir {
			n = n[:len(n)-1]
		}
		out = append(out, ProjectEntry{Name: n, IsDir: isDir})
	}
	return out
}

func TestProjectArtifactsMatchTheProjectType(t *testing.T) {
	cases := []struct {
		name    string
		entries []ProjectEntry
		project bool
		want    []string
	}{
		// dist can be committed source, and .next/.nuxt need their framework (FrameworkArtifacts).
		{"node", entries("package.json", "node_modules/", ".next/", "dist/", "build/", "src/"), true,
			[]string{"node_modules"}},
		{"python", entries("pyproject.toml", ".venv/", "venv/"), true, []string{".venv", "venv"}},
		{"requirements", entries("requirements.txt"), true, []string{".venv", "venv"}},
		{"rust", entries("Cargo.toml", "target/", "build/"), true, []string{"target"}},
		{"maven", entries("pom.xml", "target/"), true, []string{"target"}},
		{"dotnet", entries("App.csproj", "bin/", "obj/"), true, []string{"bin", "obj"}},
		{"dotnet sln", entries("App.sln"), true, []string{"bin", "obj"}},
		{"gradle", entries("build.gradle.kts", "build/", ".gradle/"), true, []string{"build", ".gradle"}},
		{"pods", entries("Podfile", "Pods/"), true, []string{"Pods"}},
		{"go", entries("go.mod", "bin/", "build/"), true, nil},
		{"gemfile", entries("Gemfile"), true, nil},
		{"composer", entries("composer.json"), true, nil},
		{"plain folder", entries("notes.txt", "build/", "node_modules/"), false, nil},
		{"marker folder is not a marker", entries("package.json/", "node_modules/"), false, nil},
	}
	for _, c := range cases {
		if got := IsProject(c.entries); got != c.project {
			t.Errorf("%s: IsProject = %v", c.name, got)
		}
		got := ProjectArtifactCandidates(c.entries)
		sort.Strings(got)
		want := append([]string(nil), c.want...)
		sort.Strings(want)
		if len(got) != 0 || len(want) != 0 {
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s: candidates = %v, want %v", c.name, got, want)
			}
		}
	}
}

func TestFrameworkArtifactsNeedTheFrameworkDependency(t *testing.T) {
	cases := []struct {
		name, pkg string
		want      []string
	}{
		{"next", `{"dependencies": {"next": "14.2.0", "react": "18"}}`, []string{".next"}},
		{"nuxt dev", `{"devDependencies": {"nuxt": "^3"}}`, []string{".nuxt"}},
		{"both", `{"dependencies": {"next": "1"}, "devDependencies": {"nuxt": "1"}}`, []string{".next", ".nuxt"}},
		{"plain", `{"dependencies": {"react": "18"}, "scripts": {"next": "next build"}}`, nil},
		{"name only", `{"name": "next"}`, nil},
		{"invalid", `{"dependencies": `, nil},
		{"empty", ``, nil},
	}
	for _, c := range cases {
		if got := FrameworkArtifacts([]byte(c.pkg)); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: FrameworkArtifacts = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestProjectContainersHoldOtherProjects(t *testing.T) {
	cases := []struct {
		name      string
		entries   []ProjectEntry
		manifests map[string]string
		want      bool
	}{
		{"dotnet solution", entries("Shop.sln", "App/"), nil, true},
		{"gradle settings", entries("settings.gradle", "build.gradle", "app/"), nil, true},
		{"gradle kts settings", entries("settings.gradle.kts"), nil, true},
		{"pnpm workspace", entries("package.json", "pnpm-workspace.yaml"), map[string]string{"package.json": `{}`}, true},
		{"npm workspaces", entries("package.json"), map[string]string{"package.json": `{"workspaces": ["packages/*"]}`}, true},
		{"yarn workspaces object", entries("package.json"),
			map[string]string{"package.json": `{"workspaces": {"packages": ["apps/*"]}}`}, true},
		{"plain package", entries("package.json"), map[string]string{"package.json": `{"name": "web"}`}, false},
		{"empty workspaces", entries("package.json"), map[string]string{"package.json": `{"workspaces": []}`}, false},
		{"cargo workspace", entries("Cargo.toml"), map[string]string{"Cargo.toml": "[workspace]\nmembers = [\"crates/*\"]\n"}, true},
		{"cargo workspace table", entries("Cargo.toml"),
			map[string]string{"Cargo.toml": "[package]\nname = \"a\"\n\n[workspace.dependencies]\nserde = \"1\"\n"}, true},
		{"cargo crate", entries("Cargo.toml"),
			map[string]string{"Cargo.toml": "[package]\nname = \"a\" # [workspace]\n# [workspace]\n"}, false},
		{"maven parent", entries("pom.xml"),
			map[string]string{"pom.xml": "<project><modules><module>core</module></modules></project>"}, true},
		{"maven module", entries("pom.xml"),
			map[string]string{"pom.xml": "<project><!-- <modules> --><artifactId>core</artifactId></project>"}, false},
		{"dotnet project", entries("App.csproj"), nil, false},
		{"gradle module", entries("build.gradle"), nil, false},
		{"unreadable manifest", entries("package.json", "Cargo.toml", "pom.xml"), nil, false},
		{"marker folder", entries("Shop.sln/", "settings.gradle/"), nil, false},
	}
	for _, c := range cases {
		read := func(name string) []byte {
			if v, ok := c.manifests[name]; ok {
				return []byte(v)
			}
			return nil
		}
		if got := IsProjectContainer(c.entries, read); got != c.want {
			t.Errorf("%s: IsProjectContainer = %v, want %v", c.name, got, c.want)
		}
	}
}

func TestArtifactNames(t *testing.T) {
	for _, n := range []string{"node_modules", ".next", ".nuxt", ".venv", "venv", "target", "bin", "obj", "build", ".gradle", "Pods"} {
		if !IsArtifactName(n) {
			t.Errorf("%s is an artifact name", n)
		}
	}
	for _, n := range []string{"src", "dist", "packages", "App", "docs"} {
		if IsArtifactName(n) {
			t.Errorf("%s is not an artifact name", n)
		}
	}
}

func TestVirtualenvNeedsItsMarker(t *testing.T) {
	if !ArtifactNeedsVenvMarker(".venv") || !ArtifactNeedsVenvMarker("venv") || ArtifactNeedsVenvMarker("node_modules") {
		t.Fatal("only virtualenvs need pyvenv.cfg")
	}
}

func TestSkipDirInProjectWalk(t *testing.T) {
	skip := map[string]int{"Library": 1, "Applications": 1, ".Trash": 1, ".config": 1, ".git": 3,
		"Photos Library.photoslibrary": 2, "Xcode.app": 2, "node_modules": 3, "Pods": 2}
	for name, depth := range skip {
		if !SkipDirInProjectWalk(name, depth) {
			t.Errorf("%s at depth %d should be skipped", name, depth)
		}
	}
	keep := map[string]int{"Projects": 1, "Library": 3, "src": 4, "Documents": 1}
	for name, depth := range keep {
		if SkipDirInProjectWalk(name, depth) {
			t.Errorf("%s at depth %d should be walked", name, depth)
		}
	}
}

func TestAllRecommendationIDsAreUniqueAndKnown(t *testing.T) {
	seen := map[RecommendationID]bool{}
	for _, id := range AllRecommendationIDs() {
		if seen[id] {
			t.Fatalf("duplicate %s", id)
		}
		seen[id] = true
	}
	for _, id := range []RecommendationID{RecForgottenProjects, RecSimRuntimes, RecAndroid, RecOllama, RecLMStudio,
		RecPackageCaches, RecConda, RecAppCaches} {
		if !seen[id] {
			t.Errorf("%s missing", id)
		}
	}
	for _, id := range []RecommendationID{RecForgottenProjects, RecAndroid, RecLMStudio, RecPackageCaches, RecAppCaches} {
		if KindOf(id) != KindTrash {
			t.Errorf("%s should be trash", id)
		}
	}
	for _, id := range []RecommendationID{RecSimRuntimes, RecOllama, RecConda} {
		if KindOf(id) != KindCommand {
			t.Errorf("%s should be command", id)
		}
	}
}

func TestParseCondaPkgsDirsKeepsAbsolutePaths(t *testing.T) {
	got, err := ParseCondaPkgsDirs(`{"conda_version":"24.1.2","pkgs_dirs":["/Users/you/miniconda3/pkgs","relative/pkgs","/Users/you/.conda/pkgs",""]}`)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"/Users/you/miniconda3/pkgs", "/Users/you/.conda/pkgs"}) {
		t.Fatalf("got %v", got)
	}
	if _, err := ParseCondaPkgsDirs("conda: command not found"); err == nil {
		t.Fatal("expected an error")
	}
}
