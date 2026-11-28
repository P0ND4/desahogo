package recommendations

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

const dockerDF = `{"Active":"9","Reclaimable":"10.81GB (98%)","Size":"10.92GB","TotalCount":"10","Type":"Images"}
{"Active":"1","Reclaimable":"1MB (50%)","Size":"2MB","TotalCount":"2","Type":"Containers"}
{"Active":"17","Reclaimable":"425.7MB (6%)","Size":"6.291GB","TotalCount":"21","Type":"Local Volumes"}
{"Active":"0","Reclaimable":"4GB","Size":"6.365GB","TotalCount":"71","Type":"Build Cache"}`

const simsJSON = `{"devices":{"com.apple.CoreSimulator.SimRuntime.iOS-16-0":[
 {"udid":"6B7E1C0A-1111-4C2B-9C3D-0123456789AB","name":"iPhone 14","isAvailable":false}]}}`

// destructive lists every command that changes the system. Analysis must never run them.
var destructive = []string{"docker system prune", "brew cleanup", "xcrun simctl delete", "tmutil deletelocalsnapshots",
	"tmutil thinlocalsnapshots"}

func assertNoDestructiveCalls(t *testing.T, calls []string) {
	t.Helper()
	for _, c := range calls {
		for _, d := range destructive {
			if c == d || (strings.HasPrefix(c, d) && !strings.HasPrefix(c, "brew cleanup --dry-run")) {
				t.Fatalf("analysis ran a destructive command: %q", c)
			}
		}
	}
}

func TestAnalyzeRunsOnlyReadOnlyCommands(t *testing.T) {
	e := newEnv()
	e.runner.on("docker system df --format {{json .}}", cmdReply{stdout: dockerDF})
	e.fs.dir(testHome+"/Library/Developer/CoreSimulator/Devices", testNow)
	e.runner.on("xcrun simctl list devices unavailable -j", cmdReply{stdout: simsJSON})
	e.analyze(t)
	calls := e.runner.displays()
	if len(calls) == 0 {
		t.Fatal("expected read-only probes")
	}
	assertNoDestructiveCalls(t, calls)
	if len(e.bin.trashed) != 0 || len(e.admin.scripts) != 0 {
		t.Fatal("analysis must not trash or elevate")
	}
}

func TestDockerEstimateAndAction(t *testing.T) {
	e := newEnv()
	e.runner.on("docker system df --format {{json .}}", cmdReply{stdout: dockerDF})
	e.runner.on("docker images --filter dangling=true --format {{.Size}}", cmdReply{stdout: "500MB\n"})
	r := e.analyze(t)[recommendation.RecDocker]
	if !r.Available || !r.Actionable {
		t.Fatalf("docker should be available: %+v", r)
	}
	if want := int64(1_000_000 + 4_000_000_000 + 500_000_000); r.Bytes != want {
		t.Fatalf("bytes = %d, want %d", r.Bytes, want)
	}
	if !r.Permanent || r.Kind != recommendation.KindCommand {
		t.Fatalf("docker prune is a permanent command: %+v", r)
	}
	if !reflect.DeepEqual(r.Commands, []string{"docker system prune -f"}) {
		t.Fatalf("commands = %v", r.Commands)
	}

	e.runner.on("docker system prune -f", cmdReply{stdout: "Total reclaimed space: 4GB"})
	res, err := e.svc.Apply(context.Background(), string(recommendation.RecDocker), nil)
	if err != nil {
		t.Fatal(err)
	}
	cmd, ok := e.runner.call("docker system prune -f")
	if !ok || !reflect.DeepEqual(append([]string{cmd.Name}, cmd.Args...), []string{"docker", "system", "prune", "-f"}) {
		t.Fatalf("prune argv = %+v", cmd)
	}
	if res.FreedBytes != r.Bytes || !reflect.DeepEqual(res.Ran, []string{"docker system prune -f"}) {
		t.Fatalf("result = %+v", res)
	}
}

func TestDockerUnavailableReasons(t *testing.T) {
	e := newEnv()
	e.runner.missing["docker"] = true
	if r := e.analyze(t)[recommendation.RecDocker]; r.Available || r.Reason != ReasonNotInstalled {
		t.Fatalf("not installed: %+v", r)
	}

	e = newEnv()
	e.runner.on("docker system df --format {{json .}}", cmdReply{
		stderr: "Cannot connect to the Docker daemon at unix:///var/run/docker.sock. Is the docker daemon running?",
		err:    errors.New("exit status 1"),
	})
	if r := e.analyze(t)[recommendation.RecDocker]; r.Available || r.Reason != ReasonDaemonNotRunning {
		t.Fatalf("daemon down: %+v", r)
	}

	e = newEnv()
	if r := e.analyze(t)[recommendation.RecDocker]; r.Available || r.Reason != ReasonNothingToClean {
		t.Fatalf("nothing to clean: %+v", r)
	}
}

func TestHomebrewEstimateEnvAndAction(t *testing.T) {
	e := newEnv()
	e.runner.on("brew cleanup --dry-run", cmdReply{stdout: "==> This operation would free approximately 2GB of disk space.\n"})
	r := e.analyze(t)[recommendation.RecHomebrew]
	if !r.Available || r.Bytes != 2<<30 || !r.Permanent {
		t.Fatalf("brew = %+v", r)
	}
	probe, _ := e.runner.call("brew cleanup --dry-run")
	if !reflect.DeepEqual(probe.Env, recommendation.BrewEnv()) {
		t.Fatalf("dry-run env = %v", probe.Env)
	}

	e.runner.on("brew cleanup", cmdReply{})
	if _, err := e.svc.Apply(context.Background(), string(recommendation.RecHomebrew), nil); err != nil {
		t.Fatal(err)
	}
	cmd, ok := e.runner.call("brew cleanup")
	if !ok || !reflect.DeepEqual(cmd.Args, []string{"cleanup"}) || !reflect.DeepEqual(cmd.Env, recommendation.BrewEnv()) {
		t.Fatalf("cleanup = %+v", cmd)
	}

	e = newEnv()
	e.runner.missing["brew"] = true
	if r := e.analyze(t)[recommendation.RecHomebrew]; r.Available || r.Reason != ReasonNotInstalled {
		t.Fatalf("brew missing: %+v", r)
	}
	e = newEnv()
	if r := e.analyze(t)[recommendation.RecHomebrew]; r.Available || r.Reason != ReasonNothingToClean {
		t.Fatalf("brew clean: %+v", r)
	}
}

func TestSimulatorsMeasureDeviceFoldersAndDelete(t *testing.T) {
	e := newEnv()
	devices := testHome + "/Library/Developer/CoreSimulator/Devices"
	udid := "6B7E1C0A-1111-4C2B-9C3D-0123456789AB"
	e.fs.file(devices+"/"+udid+"/data/big", 3_000_000_000, daysAgo(400), daysAgo(400))
	e.fs.file(devices+"/OTHER-AVAILABLE/data/x", 9, testNow, testNow)
	e.runner.on("xcrun simctl list devices unavailable -j", cmdReply{stdout: simsJSON})
	r := e.analyze(t)[recommendation.RecSimulators]
	if !r.Available || r.Bytes != 3_000_000_000 || len(r.Items) != 1 || r.Items[0].Name != "iPhone 14" {
		t.Fatalf("simulators = %+v", r)
	}
	e.runner.on("xcrun simctl delete unavailable", cmdReply{})
	if _, err := e.svc.Apply(context.Background(), string(recommendation.RecSimulators), nil); err != nil {
		t.Fatal(err)
	}
	cmd, _ := e.runner.call("xcrun simctl delete unavailable")
	if !reflect.DeepEqual(append([]string{cmd.Name}, cmd.Args...), []string{"xcrun", "simctl", "delete", "unavailable"}) {
		t.Fatalf("argv = %+v", cmd)
	}

	e = newEnv() // no CoreSimulator folder: Xcode simulators are not installed
	if r := e.analyze(t)[recommendation.RecSimulators]; r.Available || r.Reason != ReasonNotInstalled {
		t.Fatalf("no simulators: %+v", r)
	}
	for _, c := range e.runner.displays() {
		if strings.HasPrefix(c, "xcrun") {
			t.Fatal("xcrun must not run without simulators (it can prompt to install tools)")
		}
	}
}

func TestDeviceSupportListsEveryPlatformChild(t *testing.T) {
	e := newEnv()
	x := testHome + "/Library/Developer/Xcode"
	e.fs.file(x+"/iOS DeviceSupport/17.0 (21A329)/Symbols/a", 2_000, daysAgo(10), daysAgo(10))
	e.fs.file(x+"/watchOS DeviceSupport/10.0/Symbols/b", 1_000, daysAgo(10), daysAgo(10))
	e.fs.file(x+"/iOS DeviceSupport/.DS_Store", 6, testNow, testNow)
	r := e.analyze(t)[recommendation.RecDeviceSupport]
	if !r.Available || r.Kind != recommendation.KindTrash || r.Permanent || r.Bytes != 3_000 || len(r.Items) != 2 {
		t.Fatalf("device support = %+v", r)
	}
}

func TestXcodeArchivesOnlyOlderThan180Days(t *testing.T) {
	e := newEnv()
	a := testHome + "/Library/Developer/Xcode/Archives"
	e.fs.dir(a+"/2025-01-01/Old.xcarchive", daysAgo(300)).file(a+"/2025-01-01/Old.xcarchive/Info.plist", 700, daysAgo(300), daysAgo(300))
	e.fs.dir(a+"/2026-11-01/New.xcarchive", daysAgo(20)).file(a+"/2026-11-01/New.xcarchive/Info.plist", 900, daysAgo(20), daysAgo(20))
	r := e.analyze(t)[recommendation.RecXcodeArchives]
	if !r.Available || len(r.Items) != 1 || !strings.HasSuffix(r.Items[0].Path, "Old.xcarchive") || r.Bytes != 700 {
		t.Fatalf("archives = %+v", r)
	}
	if r.Items[0].ModifiedMs != daysAgo(300).UnixMilli() {
		t.Fatalf("modified = %d", r.Items[0].ModifiedMs)
	}
}

func TestOldDownloadsUseModifiedAndOpenedDates(t *testing.T) {
	e := newEnv()
	d := testHome + "/Downloads"
	e.fs.file(d+"/old.dmg", 100, daysAgo(200), daysAgo(150))
	e.fs.file(d+"/opened-recently.pdf", 100, daysAgo(200), daysAgo(5))
	e.fs.file(d+"/new.zip", 100, daysAgo(3), daysAgo(3))
	e.fs.file(d+"/.hidden", 100, daysAgo(400), daysAgo(400))
	// Folder access times change when anything lists them, so only their modification date counts.
	e.fs.dir(d+"/old-project", daysAgo(120)).file(d+"/old-project/a", 50, daysAgo(120), daysAgo(120))
	e.fs.entries[d+"/old-project"] = ports.FileMeta{IsDir: true, Modified: daysAgo(120), Accessed: daysAgo(1)}
	r := e.analyze(t)[recommendation.RecOldDownloads]
	var names []string
	for _, it := range r.Items {
		names = append(names, it.Name)
	}
	if !reflect.DeepEqual(names, []string{"old.dmg", "old-project"}) || r.Bytes != 150 {
		t.Fatalf("downloads = %v (%d bytes)", names, r.Bytes)
	}

	e = newEnv()
	e.fs.dir(d, testNow)
	e.fs.denied[d] = true
	if r := e.analyze(t)[recommendation.RecOldDownloads]; r.Available || r.Reason != ReasonNoPermission {
		t.Fatalf("denied = %+v", r)
	}
}

func TestLargeOldFiles(t *testing.T) {
	e := newEnv()
	big := int64(recommendation.LargeFileMinBytes)
	e.fs.file(testHome+"/Movies/wedding.mov", big+1, daysAgo(400), daysAgo(400))
	e.fs.file(testHome+"/Movies/recent.mov", big+1, daysAgo(10), daysAgo(10))
	e.fs.file(testHome+"/Movies/small.mov", big-1, daysAgo(400), daysAgo(400))
	e.fs.file(testHome+"/Library/Containers/docker/Docker.raw", big*10, daysAgo(400), daysAgo(400))
	e.fs.file(testHome+"/code/node_modules/x.bin", big*2, daysAgo(400), daysAgo(400))
	e.fs.file(testHome+"/Pictures/P.photoslibrary/o.mov", big*2, daysAgo(400), daysAgo(400))
	e.fs.file(testHome+"/.colima/disk.img", big*2, daysAgo(400), daysAgo(400))
	r := e.analyze(t)[recommendation.RecLargeOldFiles]
	if !r.Available || len(r.Items) != 1 || r.Items[0].Path != testHome+"/Movies/wedding.mov" {
		t.Fatalf("large = %+v", r)
	}
}

func TestTimeMachineSnapshotsAndPurgeable(t *testing.T) {
	e := newEnv()
	e.purge = fakePurgeable{bytes: 12_000_000_000}
	e.runner.on("tmutil listlocalsnapshots /", cmdReply{stdout: "Snapshots for volume group containing disk /:\n" +
		"com.apple.TimeMachine.2026-11-20-101010.local\ncom.apple.os.update-ABC\ncom.apple.TimeMachine.2026-11-21-090000.local\n"})
	r := e.analyze(t)[recommendation.RecTimeMachine]
	if !r.Available || !r.Actionable || !r.Permanent || !r.NeedsAdmin {
		t.Fatalf("tm = %+v", r)
	}
	if !reflect.DeepEqual(r.Snapshots, []string{"2026-11-20-101010", "2026-11-21-090000"}) || r.PurgeableBytes != 12_000_000_000 {
		t.Fatalf("tm = %+v", r)
	}
	if !reflect.DeepEqual(r.Commands, []string{"tmutil deletelocalsnapshots 2026-11-20-101010", "tmutil deletelocalsnapshots 2026-11-21-090000"}) {
		t.Fatalf("commands = %v", r.Commands)
	}
}

func TestTimeMachineWithoutSnapshotsStillShowsPurgeable(t *testing.T) {
	e := newEnv()
	e.purge = fakePurgeable{bytes: 3_000_000_000}
	r := e.analyze(t)[recommendation.RecTimeMachine]
	if !r.Available || r.Actionable || r.PurgeableBytes != 3_000_000_000 || r.Reason != ReasonNoSnapshots {
		t.Fatalf("tm = %+v", r)
	}
	if _, err := e.svc.Apply(context.Background(), string(recommendation.RecTimeMachine), nil); !errors.Is(err, ErrRecommendationUnavailable) {
		t.Fatalf("err = %v", err)
	}
}

func TestDeleteSnapshotsFallsBackToAdmin(t *testing.T) {
	e := newEnv()
	e.runner.on("tmutil listlocalsnapshots /", cmdReply{stdout: "com.apple.TimeMachine.2026-11-20-101010.local\ncom.apple.TimeMachine.2026-11-21-090000.local\n"})
	e.analyze(t)
	e.runner.on("tmutil deletelocalsnapshots 2026-11-20-101010", cmdReply{})
	e.runner.on("tmutil deletelocalsnapshots 2026-11-21-090000", cmdReply{err: errors.New("exit status 1"), stderr: "Operation not permitted"})
	res, err := e.svc.Apply(context.Background(), string(recommendation.RecTimeMachine), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(e.admin.scripts, []string{"/usr/bin/tmutil deletelocalsnapshots 2026-11-21-090000"}) {
		t.Fatalf("admin scripts = %v", e.admin.scripts)
	}
	if res.Items != 2 || !res.UsedAdmin || len(res.Failures) != 0 {
		t.Fatalf("result = %+v", res)
	}
}

func TestDeleteSnapshotsReportsAdminRefusal(t *testing.T) {
	e := newEnv()
	e.runner.on("tmutil listlocalsnapshots /", cmdReply{stdout: "com.apple.TimeMachine.2026-11-20-101010.local\n"})
	e.analyze(t)
	e.runner.on("tmutil deletelocalsnapshots 2026-11-20-101010", cmdReply{err: errors.New("exit status 1"), stderr: "Must be run as root."})
	e.admin.err = errors.New("User canceled.")
	res, err := e.svc.Apply(context.Background(), string(recommendation.RecTimeMachine), nil)
	if err != nil {
		t.Fatal(err)
	}
	if res.Items != 0 || len(res.Failures) != 1 || res.Failures[0].Path != "2026-11-20-101010" {
		t.Fatalf("result = %+v", res)
	}
}

func TestInvalidSnapshotDatesNeverRun(t *testing.T) {
	e := newEnv()
	e.build()
	e.svc.last = map[recommendation.RecommendationID]Recommendation{recommendation.RecTimeMachine: {
		ID: recommendation.RecTimeMachine, Kind: recommendation.KindCommand, Available: true, Actionable: true,
		Snapshots: []string{"2026-11-20-101010; rm -rf ~"},
	}}
	_, err := e.svc.Apply(context.Background(), string(recommendation.RecTimeMachine), nil)
	if !errors.Is(err, recommendation.ErrInvalidSnapshotDate) {
		t.Fatalf("err = %v", err)
	}
	if len(e.runner.calls) != 0 || len(e.admin.scripts) != 0 {
		t.Fatal("nothing may run with an invalid date")
	}
}

func TestDetectorTimeoutAndPanicBecomeUnavailable(t *testing.T) {
	e := newEnv()
	e.runner.on("brew cleanup --dry-run", cmdReply{block: true})
	e.runner.on("docker system df --format {{json .}}", cmdReply{block: true, ignoreCtx: true})
	r := e.analyze(t)
	if b := r[recommendation.RecHomebrew]; b.Available || b.Reason != ReasonTimeout {
		t.Fatalf("brew = %+v", b)
	}
	if d := r[recommendation.RecDocker]; d.Available || d.Reason != ReasonTimeout {
		t.Fatalf("docker = %+v", d)
	}
	if len(r) != len(recommendation.AllRecommendationIDs()) {
		t.Fatalf("every recommendation is reported, got %d", len(r))
	}

	e = newEnv()
	e.purge = fakePurgeable{}
	e.build()
	e.svc.deps.Purgeable = panicPurgeable{}
	if tm := e.analyze(t)[recommendation.RecTimeMachine]; tm.Available || tm.Reason != ReasonFailed {
		t.Fatalf("panic = %+v", tm)
	}
}

type panicPurgeable struct{}

func (panicPurgeable) Purgeable(string) (int64, error) { panic("boom") }

func TestApplyRejectsUnknownAndUnanalyzedIDs(t *testing.T) {
	e := newEnv()
	e.build()
	if _, err := e.svc.Apply(context.Background(), "rm_rf_everything", nil); !errors.Is(err, ErrUnknownRecommendation) {
		t.Fatalf("unknown: %v", err)
	}
	if _, err := e.svc.Apply(context.Background(), string(recommendation.RecDocker), nil); !errors.Is(err, ErrNotAnalyzed) {
		t.Fatalf("not analyzed: %v", err)
	}
	if len(e.runner.calls) != 0 {
		t.Fatal("nothing may run")
	}
}

func oldDownloadsEnv(t *testing.T) *env {
	e := newEnv()
	e.fs.file(testHome+"/Downloads/a.dmg", 10, daysAgo(200), daysAgo(200))
	e.fs.file(testHome+"/Downloads/b.iso", 20, daysAgo(200), daysAgo(200))
	e.analyze(t)
	return e
}

func TestApplyTrashMovesOnlySelectedRecommendedPaths(t *testing.T) {
	e := oldDownloadsEnv(t)
	res, err := e.svc.Apply(context.Background(), string(recommendation.RecOldDownloads), []string{testHome + "/Downloads/b.iso"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(e.bin.trashed, []string{testHome + "/Downloads/b.iso"}) || res.FreedBytes != 20 || res.Items != 1 {
		t.Fatalf("trashed = %v, res = %+v", e.bin.trashed, res)
	}
	if len(e.runner.displays()) != 4 { // only the analysis probes ran
		t.Fatalf("calls = %v", e.runner.displays())
	}
}

func TestApplyTrashRejectsPathsOutsideTheComputedList(t *testing.T) {
	e := oldDownloadsEnv(t)
	for _, paths := range [][]string{
		{testHome + "/Documents/thesis.pdf"},
		{testHome + "/Downloads/a.dmg", "/etc/hosts"},
		{testHome + "/Downloads/../Documents"},
	} {
		if _, err := e.svc.Apply(context.Background(), string(recommendation.RecOldDownloads), paths); !errors.Is(err, ErrPathNotRecommended) {
			t.Fatalf("%v: err = %v", paths, err)
		}
	}
	if _, err := e.svc.Apply(context.Background(), string(recommendation.RecOldDownloads), nil); !errors.Is(err, ports.ErrNothingSelected) {
		t.Fatalf("empty selection: %v", err)
	}
	if len(e.bin.trashed) != 0 {
		t.Fatalf("nothing may be trashed: %v", e.bin.trashed)
	}
}

func TestApplyTrashEnforcesIsSafeToTrash(t *testing.T) {
	e := newEnv()
	e.build()
	e.svc.last = map[recommendation.RecommendationID]Recommendation{recommendation.RecLargeOldFiles: {
		ID: recommendation.RecLargeOldFiles, Kind: recommendation.KindTrash, Available: true, Actionable: true,
		Items: []RecommendationItem{{Path: testHome + "/Library"}, {Path: testHome + "/Movies/a.mov"}},
	}}
	_, err := e.svc.Apply(context.Background(), string(recommendation.RecLargeOldFiles), []string{testHome + "/Movies/a.mov", testHome + "/Library"})
	if !errors.Is(err, ports.ErrUnsafePath) {
		t.Fatalf("err = %v", err)
	}
	if len(e.bin.trashed) != 0 {
		t.Fatal("the whole request is rejected before anything moves")
	}
}

func TestApplyReportsTrashFailuresAndInvalidatesTheRecommendation(t *testing.T) {
	e := oldDownloadsEnv(t)
	e.bin.fail[testHome+"/Downloads/a.dmg"] = true
	res, err := e.svc.Apply(context.Background(), string(recommendation.RecOldDownloads),
		[]string{testHome + "/Downloads/a.dmg", testHome + "/Downloads/b.iso"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Items != 1 || len(res.Failures) != 1 || res.Failures[0].Path != testHome+"/Downloads/a.dmg" {
		t.Fatalf("res = %+v", res)
	}
	if _, err := e.svc.Apply(context.Background(), string(recommendation.RecOldDownloads), []string{testHome + "/Downloads/b.iso"}); !errors.Is(err, ErrNotAnalyzed) {
		t.Fatalf("a second apply needs a fresh analysis: %v", err)
	}
}

func TestApplyCommandRejectsPaths(t *testing.T) {
	e := newEnv()
	e.runner.on("brew cleanup --dry-run", cmdReply{stdout: "would free approximately 1MB of disk space"})
	e.analyze(t)
	if _, err := e.svc.Apply(context.Background(), string(recommendation.RecHomebrew), []string{"/"}); !errors.Is(err, ErrPathNotRecommended) {
		t.Fatalf("err = %v", err)
	}
	if _, ok := e.runner.call("brew cleanup"); ok {
		t.Fatal("cleanup must not run")
	}
}

func TestApplyCommandFailureIsReturned(t *testing.T) {
	e := newEnv()
	e.runner.on("brew cleanup --dry-run", cmdReply{stdout: "would free approximately 1MB of disk space"})
	e.analyze(t)
	e.runner.on("brew cleanup", cmdReply{err: errors.New("exit status 1"), stderr: "Error: permission denied"})
	if _, err := e.svc.Apply(context.Background(), string(recommendation.RecHomebrew), nil); err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("err = %v", err)
	}
}

func TestReportTotalAndOrder(t *testing.T) {
	e := newEnv()
	e.runner.on("docker system df --format {{json .}}", cmdReply{stdout: dockerDF})
	e.runner.on("brew cleanup --dry-run", cmdReply{stdout: "would free approximately 1MB of disk space"})
	e.build()
	rep, err := e.svc.Analyze(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if rep.Recommendations[0].ID != recommendation.RecDocker || rep.Recommendations[1].ID != recommendation.RecHomebrew {
		t.Fatalf("order = %v, %v", rep.Recommendations[0].ID, rep.Recommendations[1].ID)
	}
	if want := int64(4_001_000_000 + 1<<20); rep.TotalBytes != want {
		t.Fatalf("total = %d, want %d", rep.TotalBytes, want)
	}
	if rep.AnalyzedAtMs != testNow.UnixMilli() {
		t.Fatalf("analyzedAt = %d", rep.AnalyzedAtMs)
	}
}

func TestApplyTrashSkipsItemsThatChangedSinceTheAnalysis(t *testing.T) {
	e := newEnv()
	d := testHome + "/Downloads"
	e.fs.file(d+"/kept.dmg", 10, daysAgo(200), daysAgo(200))
	e.fs.file(d+"/edited.dmg", 20, daysAgo(200), daysAgo(200))
	e.fs.file(d+"/opened.pdf", 30, daysAgo(200), daysAgo(200))
	e.fs.file(d+"/gone.zip", 40, daysAgo(200), daysAgo(200))
	if r := e.analyze(t)[recommendation.RecOldDownloads]; len(r.Items) != 4 {
		t.Fatalf("downloads = %+v", r)
	}
	e.fs.file(d+"/edited.dmg", 20, testNow, testNow)         // modified after the analysis
	e.fs.file(d+"/opened.pdf", 30, daysAgo(200), daysAgo(1)) // opened: no longer old
	delete(e.fs.entries, d+"/gone.zip")                      // removed by the user
	res, err := e.svc.Apply(context.Background(), string(recommendation.RecOldDownloads),
		[]string{d + "/kept.dmg", d + "/edited.dmg", d + "/opened.pdf", d + "/gone.zip"})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(e.bin.trashed, []string{d + "/kept.dmg"}) || res.Items != 1 || res.FreedBytes != 10 {
		t.Fatalf("trashed = %v, res = %+v", e.bin.trashed, res)
	}
	reasons := map[string]string{}
	for _, f := range res.Failures {
		reasons[f.Path] = f.Reason
	}
	want := map[string]string{
		d + "/edited.dmg": ReasonChangedSinceAnalysis,
		d + "/opened.pdf": ReasonNoLongerMatches,
		d + "/gone.zip":   ReasonMissingSinceAnalysis,
	}
	if !reflect.DeepEqual(reasons, want) {
		t.Fatalf("failures = %v, want %v", reasons, want)
	}
}

func TestApplyTrashRechecksTheAgeOfLargeOldFilesAndArchives(t *testing.T) {
	e := newEnv()
	e.build()
	movie := testHome + "/Movies/old.mov"
	archive := testHome + "/Library/Developer/Xcode/Archives/2025/App.xcarchive"
	e.fs.file(movie, 100, daysAgo(10), daysAgo(10))
	e.fs.dir(archive, daysAgo(10))
	// The analysis saw them as old; since then the clock says otherwise.
	e.svc.last = map[recommendation.RecommendationID]Recommendation{
		recommendation.RecLargeOldFiles: {ID: recommendation.RecLargeOldFiles, Kind: recommendation.KindTrash, Available: true, Actionable: true,
			Items: []RecommendationItem{{Path: movie, Bytes: 100, ModifiedMs: daysAgo(10).UnixMilli()}}},
		recommendation.RecXcodeArchives: {ID: recommendation.RecXcodeArchives, Kind: recommendation.KindTrash, Available: true, Actionable: true,
			Items: []RecommendationItem{{Path: archive, Bytes: 100, ModifiedMs: daysAgo(10).UnixMilli()}}},
	}
	for id, p := range map[recommendation.RecommendationID]string{recommendation.RecLargeOldFiles: movie, recommendation.RecXcodeArchives: archive} {
		res, err := e.svc.Apply(context.Background(), string(id), []string{p})
		if err != nil {
			t.Fatal(err)
		}
		if res.Items != 0 || len(res.Failures) != 1 || res.Failures[0].Reason != ReasonNoLongerMatches {
			t.Fatalf("%s: res = %+v", id, res)
		}
	}
	if len(e.bin.trashed) != 0 {
		t.Fatalf("trashed = %v", e.bin.trashed)
	}
}

func TestApplyTrashStillMovesUnchangedDeviceSupportFolders(t *testing.T) {
	e := newEnv()
	x := testHome + "/Library/Developer/Xcode/iOS DeviceSupport/17.0"
	e.fs.dir(x, daysAgo(10)).file(x+"/Symbols/a", 2_000, daysAgo(10), daysAgo(10))
	e.fs.entries[x] = ports.FileMeta{IsDir: true, Modified: daysAgo(10), Accessed: daysAgo(10)}
	e.analyze(t)
	res, err := e.svc.Apply(context.Background(), string(recommendation.RecDeviceSupport), []string{x})
	if err != nil {
		t.Fatal(err)
	}
	if res.Items != 1 || len(res.Failures) != 0 {
		t.Fatalf("res = %+v", res)
	}
}

func TestDeleteSnapshotsReportsOtherFailuresWithoutAskingForAdmin(t *testing.T) {
	e := newEnv()
	e.runner.on("tmutil listlocalsnapshots /", cmdReply{stdout: "com.apple.TimeMachine.2026-11-20-101010.local\ncom.apple.TimeMachine.2026-11-21-090000.local\ncom.apple.TimeMachine.2026-11-22-080000.local\n"})
	e.analyze(t)
	e.runner.on("tmutil deletelocalsnapshots 2026-11-20-101010", cmdReply{})
	e.runner.on("tmutil deletelocalsnapshots 2026-11-21-090000", cmdReply{err: errors.New("exit status 1"), stdout: "Failed to delete local snapshot '2026-11-21-090000'"})
	e.runner.on("tmutil deletelocalsnapshots 2026-11-22-080000", cmdReply{err: errors.New("exit status 1")})
	res, err := e.svc.Apply(context.Background(), string(recommendation.RecTimeMachine), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(e.admin.scripts) != 0 {
		t.Fatalf("no permission refusal, yet admin was asked: %v", e.admin.scripts)
	}
	if res.Items != 1 || res.UsedAdmin || len(res.Failures) != 2 {
		t.Fatalf("result = %+v", res)
	}
	reasons := map[string]string{}
	for _, f := range res.Failures {
		reasons[f.Path] = f.Reason
	}
	if !strings.Contains(reasons["2026-11-21-090000"], "Failed to delete local snapshot") || reasons["2026-11-22-080000"] == "" {
		t.Fatalf("failures = %v", reasons)
	}
}

func TestDeleteSnapshotsAsksForAdminOnlyForPermissionRefusals(t *testing.T) {
	e := newEnv()
	e.runner.on("tmutil listlocalsnapshots /", cmdReply{stdout: "com.apple.TimeMachine.2026-11-20-101010.local\ncom.apple.TimeMachine.2026-11-21-090000.local\n"})
	e.analyze(t)
	e.runner.on("tmutil deletelocalsnapshots 2026-11-20-101010", cmdReply{err: errors.New("exit status 1"), stderr: "tmutil: deletelocalsnapshots requires root privileges."})
	e.runner.on("tmutil deletelocalsnapshots 2026-11-21-090000", cmdReply{err: errors.New("exit status 1"), stderr: "No such snapshot"})
	res, err := e.svc.Apply(context.Background(), string(recommendation.RecTimeMachine), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(e.admin.scripts, []string{"/usr/bin/tmutil deletelocalsnapshots 2026-11-20-101010"}) {
		t.Fatalf("admin scripts = %v", e.admin.scripts)
	}
	if res.Items != 1 || !res.UsedAdmin || len(res.Failures) != 1 || res.Failures[0].Path != "2026-11-21-090000" {
		t.Fatalf("result = %+v", res)
	}
}
