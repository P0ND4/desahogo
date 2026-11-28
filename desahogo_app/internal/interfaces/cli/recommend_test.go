package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/recommendations"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

type applyCall struct {
	id    string
	paths []string
}

type fakeRecs struct {
	report   recommendations.RecommendationsReport
	analyzed int
	applied  []applyCall
	result   recommendations.RecommendationResult
}

func (f *fakeRecs) Analyze(context.Context) (recommendations.RecommendationsReport, error) {
	f.analyzed++
	return f.report, nil
}

func (f *fakeRecs) ApplyTrash(_ context.Context, id string, paths []string) (recommendations.RecommendationResult, error) {
	f.applied = append(f.applied, applyCall{id, paths})
	return f.result, nil
}

func sampleRecs() *fakeRecs {
	return &fakeRecs{report: recommendations.RecommendationsReport{
		TotalBytes: 5_300_000_000,
		Recommendations: []recommendations.Recommendation{
			{ID: recommendation.RecDocker, Kind: recommendation.KindCommand, Bytes: 4_000_000_000, Permanent: true,
				Available: true, Actionable: true, Commands: []string{"docker system prune -f"}},
			{ID: recommendation.RecOldDownloads, Kind: recommendation.KindTrash, Bytes: 1_300_000_000, Selectable: true,
				Available: true, Actionable: true, Items: []recommendations.RecommendationItem{
					{Path: "/Users/test/Downloads/a.dmg", Bytes: 1_000_000_000},
					{Path: "/Users/test/Downloads/b.zip", Bytes: 300_000_000},
					{Path: "/Users/test/Downloads/c.iso", Bytes: 2_000_000_000, Deselected: true},
				}},
			{ID: recommendation.RecHomebrew, Kind: recommendation.KindCommand, Reason: recommendations.ReasonNotInstalled},
			{ID: recommendation.RecSimRuntimes, Kind: recommendation.KindCommand, Bytes: 6_000_000_000, Selectable: true, Permanent: true,
				Available: true, Actionable: true, Items: []recommendations.RecommendationItem{
					{Path: "iOS 17.0", Command: "xcrun simctl runtime delete ABC-123"},
				}},
		},
	}}
}

func TestRecommendListsRecommendations(t *testing.T) {
	recs := sampleRecs()
	code, out, _ := run(t, Deps{Recommendations: recs}, "recommend")
	if code != ExitOK || len(recs.applied) != 0 {
		t.Fatalf("code=%d applied=%v", code, recs.applied)
	}
	for _, want := range []string{
		"5.3 GB", "docker_prune", "4 GB", "permanent command",
		"old_downloads", "1.3 GB", "trash", "3 items",
		"brew_cleanup", "not available (not_installed)",
		"recommend apply <id>",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("output misses %q:\n%s", want, out)
		}
	}
}

func TestRecommendJSON(t *testing.T) {
	code, out, _ := run(t, Deps{Recommendations: sampleRecs()}, "recommend", "--json")
	var rep recommendations.RecommendationsReport
	if err := json.Unmarshal([]byte(out), &rep); err != nil || code != ExitOK {
		t.Fatalf("code=%d err=%v", code, err)
	}
	if len(rep.Recommendations) != 4 || rep.TotalBytes != 5_300_000_000 {
		t.Fatalf("report = %+v", rep)
	}
}

func TestRecommendApplyWithoutYesListsOnly(t *testing.T) {
	recs := sampleRecs()
	code, out, _ := run(t, Deps{Recommendations: recs}, "recommend", "apply", "old_downloads")
	if code != ExitOK || len(recs.applied) != 0 {
		t.Fatalf("code=%d applied=%v", code, recs.applied)
	}
	for _, want := range []string{"~/Downloads/a.dmg", "~/Downloads/b.zip", "1.3 GB", "1 more item", "--yes"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output misses %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "c.iso") {
		t.Fatalf("a deselected item is listed as selected:\n%s", out)
	}
}

func TestRecommendApplyYesUsesGuardedTrashPath(t *testing.T) {
	recs := sampleRecs()
	recs.result = recommendations.RecommendationResult{FreedBytes: 1_300_000_000, Items: 2}
	code, out, errOut := run(t, Deps{Recommendations: recs}, "recommend", "apply", "old_downloads", "--yes")
	if code != ExitOK {
		t.Fatalf("code=%d stderr=%q", code, errOut)
	}
	if len(recs.applied) != 1 || recs.applied[0].id != "old_downloads" ||
		strings.Join(recs.applied[0].paths, ",") != "/Users/test/Downloads/a.dmg,/Users/test/Downloads/b.zip" {
		t.Fatalf("applied = %+v", recs.applied)
	}
	if !strings.Contains(out, "Moved 2 items (1.3 GB) to the Trash") {
		t.Fatalf("out = %q", out)
	}
}

func TestRecommendApplyYesExits1WhenAnItemFails(t *testing.T) {
	for _, extra := range [][]string{nil, {"--json"}} {
		recs := sampleRecs()
		recs.result = recommendations.RecommendationResult{FreedBytes: 1_000_000_000, Items: 1,
			Failures: []ports.CleanFailure{{Path: "/Users/test/Downloads/b.zip", Reason: "changed_since_analysis"}}}
		args := append([]string{"recommend", "apply", "old_downloads", "--yes"}, extra...)
		code, out, errOut := run(t, Deps{Home: "/Users/test", Recommendations: recs}, args...)
		if code != ExitError || len(recs.applied) != 1 {
			t.Fatalf("%v: code=%d applied=%v", args, code, recs.applied)
		}
		if extra == nil && (!strings.Contains(out, "Moved 1 item (1 GB) to the Trash") ||
			!strings.Contains(errOut, "~/Downloads/b.zip: changed_since_analysis")) {
			t.Fatalf("%v: stdout=%q stderr=%q", args, out, errOut)
		}
		if extra != nil && !strings.Contains(out, `"items": 1`) {
			t.Fatalf("%v: stdout=%q", args, out)
		}
	}
}

func TestRecommendApplyYesIsRefusedWhileTheAppCleans(t *testing.T) {
	recs := sampleRecs()
	code, _, errOut := run(t, Deps{Recommendations: recs, Lock: &busyLock{}}, "recommend", "apply", "old_downloads", "--yes")
	if code != ExitError || len(recs.applied) != 0 ||
		!strings.Contains(errOut, "desahogo recommend: Desahogo is busy with another cleanup") {
		t.Fatalf("code=%d applied=%v stderr=%q", code, recs.applied, errOut)
	}
	lock := &freeLock{}
	if code, _, _ := run(t, Deps{Recommendations: sampleRecs(), Lock: lock}, "recommend", "apply", "old_downloads", "--yes"); code != ExitOK ||
		lock.held != 1 || lock.released != 1 {
		t.Fatalf("code=%d lock=%+v", code, lock)
	}
}

func TestRecommendApplyRefusesPermanentCommand(t *testing.T) {
	for _, tc := range []struct{ id, command string }{
		{"docker_prune", "docker system prune -f"},
		{"simulator_runtimes", "xcrun simctl runtime delete ABC-123"},
	} {
		recs := sampleRecs()
		code, out, errOut := run(t, Deps{Recommendations: recs}, "recommend", "apply", tc.id, "--yes")
		if code != ExitError {
			t.Fatalf("%s: code = %d, want 1", tc.id, code)
		}
		if len(recs.applied) != 0 {
			t.Fatalf("%s: applied %v", tc.id, recs.applied)
		}
		if !strings.Contains(out, "  "+tc.command+"\n") || !strings.Contains(errOut, "run it from the app where it can be confirmed") {
			t.Fatalf("%s: stdout=%q stderr=%q", tc.id, out, errOut)
		}
	}
}

func TestRecommendApplyRefusesLMStudioModels(t *testing.T) {
	recs := sampleRecs()
	recs.report.Recommendations = append(recs.report.Recommendations, recommendations.Recommendation{
		ID: recommendation.RecLMStudio, Kind: recommendation.KindTrash, Bytes: 5_000_000_000, Selectable: true,
		Available: true, Actionable: true, Items: []recommendations.RecommendationItem{
			{Path: "/Users/test/.lmstudio/models/a/b", Bytes: 5_000_000_000, Deselected: true},
		}})
	for _, args := range [][]string{{"recommend", "apply", "lmstudio_models"}, {"recommend", "apply", "lmstudio_models", "--yes"}} {
		code, _, errOut := run(t, Deps{Recommendations: recs}, args...)
		if code != ExitError || len(recs.applied) != 0 {
			t.Fatalf("%v: code=%d applied=%v", args, code, recs.applied)
		}
		if !strings.Contains(errOut, "lmstudio_models is not run from the command line: choose the models to remove in the app") {
			t.Fatalf("%v: stderr = %q", args, errOut)
		}
	}
}

func TestRecommendApplyUnavailableExits1(t *testing.T) {
	recs := sampleRecs()
	recs.report.Recommendations = append(recs.report.Recommendations, recommendations.Recommendation{
		ID: recommendation.RecPackageCaches, Kind: recommendation.KindTrash, Reason: recommendations.ReasonNothingToClean})
	code, _, errOut := run(t, Deps{Recommendations: recs}, "recommend", "apply", "package_caches", "--yes")
	if code != ExitError || len(recs.applied) != 0 || !strings.Contains(errOut, "nothing_to_clean") {
		t.Fatalf("code=%d applied=%v stderr=%q", code, recs.applied, errOut)
	}
}

func TestRecommendApplyUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{"recommend", "apply"},
		{"recommend", "apply", "nope"},
		{"recommend", "apply", "old_downloads", "extra"},
		{"recommend", "unknown"},
	} {
		recs := sampleRecs()
		code, _, _ := run(t, Deps{Recommendations: recs}, args...)
		if code != ExitUsage || recs.analyzed != 0 || len(recs.applied) != 0 {
			t.Fatalf("%v: code=%d analyzed=%d applied=%v", args, code, recs.analyzed, recs.applied)
		}
	}
}
