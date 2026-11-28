package recommendation

import (
	"reflect"
	"testing"
	"time"
)

func TestParseDockerSize(t *testing.T) {
	cases := map[string]int64{
		"10.81GB (98%)": 10_810_000_000,
		"0B (0%)":       0,
		"425.7MB (6%)":  425_700_000,
		"4.401GB":       4_401_000_000,
		"2.884MB":       2_884_000,
		"12kB":          12_000,
		"1.5TB":         1_500_000_000_000,
		"":              0,
		"garbage":       0,
	}
	for in, want := range cases {
		if got := ParseDockerSize(in); got != want {
			t.Errorf("ParseDockerSize(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestParseDockerDiskUsageSumsWhatPruneRemoves(t *testing.T) {
	out := `{"Active":"9","Reclaimable":"10.81GB (98%)","Size":"10.92GB","TotalCount":"10","Type":"Images"}
{"Active":"11","Reclaimable":"1.5MB (50%)","Size":"2.884MB","TotalCount":"11","Type":"Containers"}
{"Active":"17","Reclaimable":"425.7MB (6%)","Size":"6.291GB","TotalCount":"21","Type":"Local Volumes"}
{"Active":"0","Reclaimable":"4.401GB","Size":"6.365GB","TotalCount":"71","Type":"Build Cache"}
`
	got, err := ParseDockerDiskUsage(out)
	if err != nil {
		t.Fatal(err)
	}
	// prune -f (no -a, no volumes) frees stopped containers and build cache;
	// unused tagged images and volumes are excluded.
	if want := int64(1_500_000 + 4_401_000_000); got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
}

func TestParseDockerDiskUsageRejectsUnparseableOutput(t *testing.T) {
	if _, err := ParseDockerDiskUsage("Cannot connect to the Docker daemon"); err == nil {
		t.Fatal("expected an error")
	}
}

func TestSumDockerSizes(t *testing.T) {
	if got := SumDockerSizes("1.2GB\n300MB\n\n"); got != 1_500_000_000 {
		t.Fatalf("got %d", got)
	}
}

func TestParseBrewDryRun(t *testing.T) {
	out := "Would remove: /x (810 files, 7.4MB)\n==> This operation would free approximately 15.2MB of disk space.\n"
	if got, want := ParseBrewDryRun(out), int64(15938355); got != want {
		t.Fatalf("got %d, want %d", got, want)
	}
	if got := ParseBrewDryRun("==> This operation would free approximately 1.5GB of disk space."); got != int64(1610612736) {
		t.Fatalf("GB: got %d", got)
	}
	if got := ParseBrewDryRun("==> This operation would free approximately 512B of disk space."); got != 512 {
		t.Fatalf("B: got %d", got)
	}
	if got := ParseBrewDryRun("nothing to do"); got != 0 {
		t.Fatalf("no line: got %d", got)
	}
}

func TestParseUnavailableSimulators(t *testing.T) {
	out := `{
  "devices" : {
    "com.apple.CoreSimulator.SimRuntime.iOS-16-0" : [
      {"udid" : "6B7E1C0A-1111-4C2B-9C3D-0123456789AB", "name" : "iPhone 14", "isAvailable" : false},
      {"udid" : "../../etc", "name" : "evil", "isAvailable" : false}
    ],
    "com.apple.CoreSimulator.SimRuntime.iOS-26-3" : []
  }
}`
	got, err := ParseUnavailableSimulators(out)
	if err != nil {
		t.Fatal(err)
	}
	want := []Simulator{{UDID: "6B7E1C0A-1111-4C2B-9C3D-0123456789AB", Name: "iPhone 14"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
	if _, err := ParseUnavailableSimulators("not json"); err == nil {
		t.Fatal("expected an error for invalid JSON")
	}
}

func TestParseTimeMachineSnapshotsKeepsOnlyValidTimeMachineDates(t *testing.T) {
	out := `Snapshots for volume group containing disk /:
com.apple.TimeMachine.2026-11-20-101010.local
com.apple.TimeMachine.2026-11-21-090000.local
com.apple.os.update-9E3B7EFBB732B00D98BF266D7444FDC8
com.apple.TimeMachine.2026-11-21-0900; rm -rf ~.local
com.apple.TimeMachine.2026-11-22-120000
`
	got := ParseTimeMachineSnapshots(out)
	want := []string{"2026-11-20-101010", "2026-11-21-090000", "2026-11-22-120000"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestIsValidSnapshotDate(t *testing.T) {
	for _, ok := range []string{"2026-11-20-101010", "1999-01-01-000000"} {
		if !IsValidSnapshotDate(ok) {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"", "2026-11-20", "2026-11-20-10101", "2026-11-20-101010 ", "x2026-11-20-101010",
		"2026-11-20-101010; rm", "2026-11-20-10101\"", "2026-11-20-101010\n"} {
		if IsValidSnapshotDate(bad) {
			t.Errorf("%q should be invalid", bad)
		}
	}
}

func TestIsStale(t *testing.T) {
	now := time.Date(2026, 11, 28, 0, 0, 0, 0, time.UTC)
	old := now.AddDate(0, 0, -100)
	recent := now.AddDate(0, 0, -10)
	if !IsStale(old, old, now, OldDownloadsAge) {
		t.Error("untouched for 100 days should be stale")
	}
	if IsStale(old, recent, now, OldDownloadsAge) {
		t.Error("recently opened should not be stale")
	}
	if IsStale(recent, old, now, OldDownloadsAge) {
		t.Error("recently modified should not be stale")
	}
}

func TestExcludedFromLargeFiles(t *testing.T) {
	home := "/Users/you"
	excluded := []string{
		"/Users/you/Library/Containers/x/big.raw",
		"/Users/you/.colima/disk.img",
		"/Users/you/code/app/node_modules/x/big.bin",
		"/Users/you/Applications/Big.app/Contents/x",
		"/Users/you/Pictures/Photos Library.photoslibrary/originals/a.mov",
		"/Users/you/.hidden.iso",
		"/Library/big.bin",
		"/Users/you",
	}
	for _, p := range excluded {
		if !ExcludedFromLargeFiles(home, p) {
			t.Errorf("%q should be excluded", p)
		}
	}
	for _, p := range []string{"/Users/you/Movies/wedding.mov", "/Users/you/Downloads/old/ubuntu.iso"} {
		if ExcludedFromLargeFiles(home, p) {
			t.Errorf("%q should be included", p)
		}
	}
}

func TestRecommendationCommandsAreFixedArgumentArrays(t *testing.T) {
	cases := map[RecommendationID][]string{
		RecDocker:     {"docker", "system", "prune", "-f"},
		RecHomebrew:   {"brew", "cleanup"},
		RecSimulators: {"xcrun", "simctl", "delete", "unavailable"},
	}
	for id, want := range cases {
		cmd, ok := ActionCommand(id)
		if !ok {
			t.Fatalf("%s has no command", id)
		}
		if got := append([]string{cmd.Name}, cmd.Args...); !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %v, want %v", id, got, want)
		}
	}
	brew, _ := ActionCommand(RecHomebrew)
	if !reflect.DeepEqual(brew.Env, []string{"HOMEBREW_NO_AUTO_UPDATE=1", "HOMEBREW_NO_ENV_HINTS=1"}) {
		t.Errorf("brew env = %v", brew.Env)
	}
	if _, ok := ActionCommand(RecOldDownloads); ok {
		t.Error("trash recommendations have no command")
	}
	if _, ok := ActionCommand("rm_rf"); ok {
		t.Error("unknown ids have no command")
	}
}

func TestDeleteSnapshotCommand(t *testing.T) {
	cmd, err := DeleteSnapshotCommand("2026-11-20-101010")
	if err != nil {
		t.Fatal(err)
	}
	if got := append([]string{cmd.Name}, cmd.Args...); !reflect.DeepEqual(got, []string{"tmutil", "deletelocalsnapshots", "2026-11-20-101010"}) {
		t.Fatalf("got %v", got)
	}
	if _, err := DeleteSnapshotCommand("2026-11-20-101010; rm -rf /"); err == nil {
		t.Fatal("invalid date must be rejected")
	}
}

func TestAdminDeleteSnapshotsScript(t *testing.T) {
	got, err := AdminDeleteSnapshotsScript([]string{"2026-11-20-101010", "2026-11-21-090000"})
	if err != nil {
		t.Fatal(err)
	}
	want := "/usr/bin/tmutil deletelocalsnapshots 2026-11-20-101010; /usr/bin/tmutil deletelocalsnapshots 2026-11-21-090000"
	if got != want {
		t.Fatalf("got %q", got)
	}
	if _, err := AdminDeleteSnapshotsScript([]string{"2026-11-20-101010", `x" & do shell script "rm`}); err == nil {
		t.Fatal("invalid date must be rejected")
	}
	if _, err := AdminDeleteSnapshotsScript(nil); err == nil {
		t.Fatal("empty list must be rejected")
	}
}

func TestCommandDisplay(t *testing.T) {
	c := Command{Name: "brew", Args: []string{"cleanup"}}
	if c.Display() != "brew cleanup" {
		t.Fatalf("got %q", c.Display())
	}
}

func TestRecommendationKinds(t *testing.T) {
	for _, id := range []RecommendationID{RecDeviceSupport, RecXcodeArchives, RecOldDownloads, RecLargeOldFiles} {
		if KindOf(id) != KindTrash {
			t.Errorf("%s should be trash", id)
		}
	}
	for _, id := range []RecommendationID{RecDocker, RecHomebrew, RecSimulators, RecTimeMachine} {
		if KindOf(id) != KindCommand {
			t.Errorf("%s should be command", id)
		}
	}
	if len(AllRecommendationIDs()) != 16 {
		t.Fatalf("want 16 ids, got %d", len(AllRecommendationIDs()))
	}
}

func TestIsSnapshotPermissionRefusal(t *testing.T) {
	cases := map[string]bool{
		"Must be run as root.": true,
		"tmutil: deletelocalsnapshots requires root privileges.":                        true,
		"Failed to delete local snapshot '2026-11-20-101010' (Operation not permitted)": true,
		"Permission denied": true,
		"Insufficient privileges to delete local snapshots.": true,
		"": false,
		"Failed to delete local snapshot '2026-11-20-101010'":                false,
		"No such snapshot 2026-11-20-101010":                                 false,
		"tmutil: deletelocalsnapshots requires Full Disk Access privileges.": false,
		"tmutil exited with status 1":                                        false,
	}
	for out, want := range cases {
		if got := IsSnapshotPermissionRefusal(out); got != want {
			t.Errorf("IsSnapshotPermissionRefusal(%q) = %v, want %v", out, got, want)
		}
	}
}
