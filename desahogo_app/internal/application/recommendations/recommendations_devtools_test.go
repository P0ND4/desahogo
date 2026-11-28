package recommendations

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/cleanup"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

const runtimesJSON = `{
 "B19B1D48-A238-4148-A805-48401E46AD77": {"build":"23D8133","deletable":true,"identifier":"B19B1D48-A238-4148-A805-48401E46AD77",
  "platformIdentifier":"com.apple.platform.iphonesimulator","sizeBytes":8000,"version":"26.3.1","lastUsedAt":"2026-11-25T20:04:32Z"},
 "0A1B2C3D-0000-4000-8000-000000000001": {"build":"21F79","deletable":true,"identifier":"0A1B2C3D-0000-4000-8000-000000000001",
  "platformIdentifier":"com.apple.platform.iphonesimulator","sizeBytes":7000,"version":"17.5"}
}`

func runtimesEnv(t *testing.T) *env {
	t.Helper()
	e := newEnv()
	e.fs.dir(testHome+"/Library/Developer/CoreSimulator", testNow)
	e.runner.on("xcrun simctl runtime list -j", cmdReply{stdout: runtimesJSON})
	return e
}

func TestSimulatorRuntimesListAndKeepTheNewestUnselected(t *testing.T) {
	e := runtimesEnv(t)
	r := e.analyze(t)[recommendation.RecSimRuntimes]
	if !r.Available || !r.Permanent || !r.Selectable || r.Kind != recommendation.KindCommand || r.Bytes != 15000 {
		t.Fatalf("rec = %+v", r)
	}
	newest, _ := itemByPath(r, "B19B1D48-A238-4148-A805-48401E46AD77")
	old, _ := itemByPath(r, "0A1B2C3D-0000-4000-8000-000000000001")
	if !newest.Deselected || newest.Note != NoteNewestRuntime || newest.Name != "iOS 26.3.1 (23D8133)" ||
		newest.Command != "xcrun simctl runtime delete B19B1D48-A238-4148-A805-48401E46AD77" ||
		newest.LastUsedMs == 0 {
		t.Fatalf("newest = %+v", newest)
	}
	if old.Deselected || old.Bytes != 7000 {
		t.Fatalf("old = %+v", old)
	}
	assertNoDestructiveCalls(t, e.runner.displays())
	for _, c := range e.runner.displays() {
		if strings.Contains(c, "runtime delete") {
			t.Fatalf("analysis ran %q", c)
		}
	}
}

func TestSimulatorRuntimesNeedXcode(t *testing.T) {
	e := newEnv()
	if r := e.analyze(t)[recommendation.RecSimRuntimes]; r.Available || r.Reason != ReasonNotInstalled {
		t.Fatalf("rec = %+v", r)
	}
	if _, ok := e.runner.call("xcrun simctl runtime list -j"); ok {
		t.Fatal("xcrun must not run without simulators")
	}
}

func TestApplySimulatorRuntimesDeletesOnlySelected(t *testing.T) {
	e := runtimesEnv(t)
	e.analyze(t)
	e.runner.on("xcrun simctl runtime delete 0A1B2C3D-0000-4000-8000-000000000001", cmdReply{})
	res, err := e.svc.Apply(context.Background(), string(recommendation.RecSimRuntimes), []string{"0A1B2C3D-0000-4000-8000-000000000001"})
	if err != nil {
		t.Fatal(err)
	}
	cmd, ok := e.runner.call("xcrun simctl runtime delete 0A1B2C3D-0000-4000-8000-000000000001")
	if !ok || cmd.Name != "xcrun" || !reflect.DeepEqual(cmd.Args, []string{"simctl", "runtime", "delete", "0A1B2C3D-0000-4000-8000-000000000001"}) {
		t.Fatalf("cmd = %+v", cmd)
	}
	if res.Items != 1 || res.FreedBytes != 7000 || !reflect.DeepEqual(res.Ran, []string{cmd.Display()}) {
		t.Fatalf("res = %+v", res)
	}
	if _, ok := e.runner.call("xcrun simctl runtime delete B19B1D48-A238-4148-A805-48401E46AD77"); ok {
		t.Fatal("an unselected runtime was deleted")
	}
}

func TestApplyItemCommandsRejectUnknownKeysAndEmptySelection(t *testing.T) {
	e := runtimesEnv(t)
	e.analyze(t)
	if _, err := e.svc.Apply(context.Background(), string(recommendation.RecSimRuntimes), nil); !errors.Is(err, ports.ErrNothingSelected) {
		t.Fatalf("err = %v", err)
	}
	for _, keys := range [][]string{{"FFFFFFFF-0000-4000-8000-000000000009"}, {"0A1B2C3D-0000-4000-8000-000000000001", "all"}} {
		if _, err := e.svc.Apply(context.Background(), string(recommendation.RecSimRuntimes), keys); !errors.Is(err, ErrPathNotRecommended) {
			t.Fatalf("%v: err = %v", keys, err)
		}
	}
	// A tampered analysis cannot smuggle an invalid identifier into a command.
	e.svc.last[recommendation.RecSimRuntimes] = Recommendation{ID: recommendation.RecSimRuntimes, Kind: recommendation.KindCommand, Available: true,
		Actionable: true, Items: []RecommendationItem{{Path: "--all"}}}
	if _, err := e.svc.Apply(context.Background(), string(recommendation.RecSimRuntimes), []string{"--all"}); !errors.Is(err, recommendation.ErrInvalidItem) {
		t.Fatalf("err = %v", err)
	}
	for _, c := range e.runner.displays() {
		if strings.Contains(c, "delete") {
			t.Fatalf("ran %q", c)
		}
	}
}

func TestOllamaModels(t *testing.T) {
	e := newEnv()
	delete(e.runner.missing, "ollama")
	e.runner.on("ollama list", cmdReply{stdout: "NAME              ID            SIZE     MODIFIED\nllama3.2:latest   a80c4f17acd5  2.0 GB   3 weeks ago\n"})
	r := e.analyze(t)[recommendation.RecOllama]
	if !r.Available || !r.Permanent || !r.Selectable || r.Bytes != 2_000_000_000 {
		t.Fatalf("rec = %+v", r)
	}
	it := r.Items[0]
	if it.Path != "llama3.2:latest" || it.Command != "ollama rm llama3.2:latest" || !it.Deselected {
		t.Fatalf("item = %+v", it)
	}
	if !reflect.DeepEqual(r.Commands, []string{"ollama rm llama3.2:latest"}) {
		t.Fatalf("commands = %v", r.Commands)
	}
	e.runner.on("ollama rm llama3.2:latest", cmdReply{})
	res, err := e.svc.Apply(context.Background(), string(recommendation.RecOllama), []string{"llama3.2:latest"})
	if err != nil || res.Items != 1 {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	cmd, _ := e.runner.call("ollama rm llama3.2:latest")
	if !reflect.DeepEqual(cmd.Args, []string{"rm", "llama3.2:latest"}) {
		t.Fatalf("args = %v", cmd.Args)
	}
}

func TestOllamaUnavailableReasons(t *testing.T) {
	e := newEnv()
	if r := e.analyze(t)[recommendation.RecOllama]; r.Available || r.Reason != ReasonNotInstalled {
		t.Fatalf("missing: %+v", r)
	}
	e = newEnv()
	delete(e.runner.missing, "ollama")
	e.runner.on("ollama list", cmdReply{err: errors.New("exit status 1"),
		stderr: "Error: could not connect to ollama app, is it running?"})
	if r := e.analyze(t)[recommendation.RecOllama]; r.Available || r.Reason != ReasonServerNotRunning {
		t.Fatalf("not running: %+v", r)
	}
}

func TestApplyItemCommandReportsFailuresPerItem(t *testing.T) {
	e := newEnv()
	delete(e.runner.missing, "ollama")
	e.runner.on("ollama list", cmdReply{stdout: "NAME ID SIZE MODIFIED\na:latest 1 1 GB x\nb:latest 2 2 GB y\n"})
	e.analyze(t)
	e.runner.on("ollama rm a:latest", cmdReply{err: errors.New("exit status 1"), stderr: "Error: model in use"})
	e.runner.on("ollama rm b:latest", cmdReply{})
	res, err := e.svc.Apply(context.Background(), string(recommendation.RecOllama), []string{"a:latest", "b:latest"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Items != 1 || res.FreedBytes != 2_000_000_000 || len(res.Failures) != 1 ||
		res.Failures[0] != (ports.CleanFailure{Path: "a:latest", Reason: "Error: model in use"}) {
		t.Fatalf("res = %+v", res)
	}
}

func TestCondaCleanEstimatesFromPackageCaches(t *testing.T) {
	e := newEnv()
	delete(e.runner.missing, "conda")
	pkgs := testHome + "/miniconda3/pkgs"
	e.fs.file(pkgs+"/numpy.conda", 500, daysAgo(10), daysAgo(10))
	e.runner.on("conda info --json", cmdReply{stdout: `{"pkgs_dirs":["` + pkgs + `","/nonexistent/pkgs","relative/pkgs"]}`})
	r := e.analyze(t)[recommendation.RecConda]
	if !r.Available || !r.Permanent || r.Selectable || r.Bytes != 500 ||
		!reflect.DeepEqual(r.Commands, []string{"conda clean --all --yes"}) {
		t.Fatalf("rec = %+v", r)
	}
	assertNoDestructiveCalls(t, e.runner.displays())
	if _, ok := e.runner.call("conda clean --all --yes"); ok {
		t.Fatal("analysis ran conda clean")
	}
	e.runner.on("conda clean --all --yes", cmdReply{})
	res, err := e.svc.Apply(context.Background(), string(recommendation.RecConda), nil)
	if err != nil || !reflect.DeepEqual(res.Ran, []string{"conda clean --all --yes"}) {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
}

func TestAndroidEmulatorsAndSystemImages(t *testing.T) {
	e := newEnv()
	avd := testHome + "/.android/avd"
	e.fs.file(avd+"/Pixel_8.ini", 1, daysAgo(10), daysAgo(10))
	artifact(e, avd+"/Pixel_8.avd", 4000)
	e.fs.file(avd+"/.DS_Store", 1, testNow, testNow)
	img := testHome + "/Library/Android/sdk/system-images/android-34/google_apis/arm64-v8a"
	artifact(e, img, 9000)
	r := e.analyze(t)[recommendation.RecAndroid]
	if !r.Available || r.Kind != recommendation.KindTrash {
		t.Fatalf("rec = %+v", r)
	}
	if got := itemPaths(r); !reflect.DeepEqual(got, []string{avd + "/Pixel_8.avd", avd + "/Pixel_8.ini", img}) {
		t.Fatalf("items = %v", got)
	}
	a, _ := itemByPath(r, avd+"/Pixel_8.avd")
	i, _ := itemByPath(r, img)
	if !a.Deselected || a.Note != NoteEmulator || i.Deselected || i.Name != "android-34/google_apis/arm64-v8a" {
		t.Fatalf("avd = %+v, image = %+v", a, i)
	}
}

func TestLMStudioModels(t *testing.T) {
	e := newEnv()
	artifact(e, testHome+"/.lmstudio/models/lmstudio-community/Qwen-7B-GGUF", 700)
	artifact(e, testHome+"/.cache/lm-studio/models/TheBloke/Mistral-GGUF", 300)
	r := e.analyze(t)[recommendation.RecLMStudio]
	if r.Bytes != 1000 || len(r.Items) != 2 || r.Items[0].Name != "lmstudio-community/Qwen-7B-GGUF" {
		t.Fatalf("rec = %+v", r)
	}
	// Like Ollama models, every model starts unselected: the user picks them.
	for _, it := range r.Items {
		if !it.Deselected {
			t.Fatalf("model %s starts selected", it.Name)
		}
	}
}

func TestPackageCaches(t *testing.T) {
	e := newEnv()
	h := testHome
	artifact(e, h+"/Library/Caches/pip/http-v2", 10)
	artifact(e, h+"/Library/Caches/pip/wheels", 20)
	artifact(e, h+"/.cargo/registry/cache", 30)
	artifact(e, h+"/.cargo/git/checkouts", 40)
	artifact(e, h+"/.nuget/packages", 50)
	artifact(e, h+"/Library/Caches/CocoaPods", 60)
	r := e.analyze(t)[recommendation.RecPackageCaches]
	want := []string{h + "/.cargo/git/checkouts", h + "/.cargo/registry/cache", h + "/.nuget/packages",
		h + "/Library/Caches/CocoaPods", h + "/Library/Caches/pip/http-v2", h + "/Library/Caches/pip/wheels"}
	if got := itemPaths(r); !reflect.DeepEqual(got, want) {
		t.Fatalf("items = %v", got)
	}
	n, _ := itemByPath(r, h+"/.nuget/packages")
	if n.Group != "NuGet" || n.Note != NoteRedownload {
		t.Fatalf("nuget = %+v", n)
	}
	if p, _ := itemByPath(r, h+"/Library/Caches/pip/wheels"); p.Group != "pip" {
		t.Fatalf("pip = %+v", p)
	}
}

func TestPackageCachesNeverFollowLinkedFolders(t *testing.T) {
	e := newEnv()
	e.fs.symlink(testHome + "/.nuget")
	e.fs.symlink(testHome + "/Library/Caches/CocoaPods")
	if r := e.analyze(t)[recommendation.RecPackageCaches]; r.Available {
		t.Fatalf("rec = %+v", r)
	}
}

func TestAppCachesOnlyKnownSubfoldersAndRunningAppsUnselected(t *testing.T) {
	e := newEnv()
	as := testHome + "/Library/Application Support"
	artifact(e, as+"/Slack/Cache", 10)
	artifact(e, as+"/Slack/Code Cache", 20)
	artifact(e, as+"/Slack/Service Worker/CacheStorage", 30)
	artifact(e, as+"/Slack/storage", 999) // user data: never offered
	artifact(e, testHome+"/Library/Containers/com.tinyspeck.slackmacgap/Data/Library/Application Support/Slack/Cache", 5)
	artifact(e, as+"/discord/GPUCache", 40)
	artifact(e, as+"/Spotify/PersistentCache", 50)
	e.procs.exes = []string{"/Applications/Spotify.app/Contents/MacOS/Spotify"}

	r := e.analyze(t)[recommendation.RecAppCaches]
	want := []string{as + "/Slack/Cache", as + "/Slack/Code Cache", as + "/Slack/Service Worker/CacheStorage",
		as + "/Spotify/PersistentCache", as + "/discord/GPUCache",
		testHome + "/Library/Containers/com.tinyspeck.slackmacgap/Data/Library/Application Support/Slack/Cache"}
	if got := itemPaths(r); !reflect.DeepEqual(got, want) {
		t.Fatalf("items = %v\nwant %v", got, want)
	}
	sp, _ := itemByPath(r, as+"/Spotify/PersistentCache")
	sl, _ := itemByPath(r, as+"/Slack/Cache")
	if !sp.Deselected || sp.Note != NoteAppRunning || sp.Group != "Spotify" || sl.Deselected || sl.Group != "Slack" {
		t.Fatalf("spotify = %+v, slack = %+v", sp, sl)
	}
	for _, it := range r.Items {
		if !cleanup.IsSafeToTrash(testHome, it.Path) {
			t.Fatalf("unsafe %s", it.Path)
		}
	}

	// Slack opened after the analysis: its cache is not moved while it runs.
	e.procs.exes = []string{"/Applications/Slack.app/Contents/Frameworks/Slack Helper.app/Contents/MacOS/Slack Helper"}
	res, err := e.svc.Apply(context.Background(), string(recommendation.RecAppCaches), []string{as + "/Slack/Cache", as + "/discord/GPUCache"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(e.bin.trashed, []string{as + "/discord/GPUCache"}) || len(res.Failures) != 1 ||
		res.Failures[0].Reason != ReasonAppRunning {
		t.Fatalf("trashed = %v, res = %+v", e.bin.trashed, res)
	}
}

func TestAppCachesStayPutWhenRunningAppsAreUnknown(t *testing.T) {
	e := newEnv()
	as := testHome + "/Library/Application Support"
	artifact(e, as+"/discord/Cache", 40)
	e.analyze(t)
	e.procs.err = errors.New("ps failed")
	res, err := e.svc.Apply(context.Background(), string(recommendation.RecAppCaches), []string{as + "/discord/Cache"})
	if err != nil {
		t.Fatal(err)
	}
	if len(e.bin.trashed) != 0 || len(res.Failures) != 1 || res.Failures[0].Reason != ReasonAppRunning {
		t.Fatalf("trashed = %v, res = %+v", e.bin.trashed, res)
	}
}

func TestAnalyzeNeverRunsDestructiveDeveloperCommands(t *testing.T) {
	e := runtimesEnv(t)
	delete(e.runner.missing, "ollama")
	delete(e.runner.missing, "conda")
	e.runner.on("ollama list", cmdReply{stdout: "NAME ID SIZE MODIFIED\na:latest 1 1 GB x\n"})
	e.runner.on("conda info --json", cmdReply{stdout: `{"pkgs_dirs":[]}`})
	e.analyze(t)
	for _, c := range e.runner.displays() {
		for _, bad := range []string{"ollama rm", "runtime delete", "conda clean"} {
			if strings.HasPrefix(c, bad) || strings.Contains(c, " "+bad) {
				t.Fatalf("analysis ran %q", c)
			}
		}
	}
	if len(e.bin.trashed) != 0 {
		t.Fatal("analysis trashed something")
	}
}
