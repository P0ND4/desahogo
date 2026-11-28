package recommendations

import (
	"context"
	"errors"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

func TestAnalyzeTrashRunsOnlyTheRequestedTrashDetectors(t *testing.T) {
	e := newEnv()
	artifact(e, testHome+"/.nuget/packages", 50)
	e.build()
	recs, err := e.svc.AnalyzeTrash(context.Background(), []recommendation.RecommendationID{
		recommendation.RecPackageCaches, recommendation.RecDocker, recommendation.RecHomebrew, recommendation.RecTimeMachine,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 1 || recs[0].ID != recommendation.RecPackageCaches || recs[0].Bytes != 50 {
		t.Fatalf("recs = %+v", recs)
	}
	if calls := e.runner.displays(); len(calls) != 0 {
		t.Fatalf("command probes ran: %v", calls)
	}
	// The analysis is kept so ApplyAnalyzedTrash can check paths against it.
	res, err := e.svc.ApplyAnalyzedTrash(context.Background(), string(recommendation.RecPackageCaches), []string{testHome + "/.nuget/packages"})
	if err != nil || res.Items != 1 || res.FreedBytes != 50 {
		t.Fatalf("ApplyAnalyzedTrash = %+v, %v", res, err)
	}
}

func TestAutomaticCleanupKeepsTheAppsAnalysis(t *testing.T) {
	e := newEnv()
	artifact(e, testHome+"/.nuget/packages", 50)
	artifact(e, testHome+"/Library/Caches/CocoaPods", 60)
	e.analyze(t) // the analysis the app shows
	ctx := context.Background()
	id := string(recommendation.RecPackageCaches)

	// The automatic cleanup applies against its own analysis only.
	if _, err := e.svc.ApplyAnalyzedTrash(ctx, id, []string{testHome + "/.nuget/packages"}); !errors.Is(err, ErrNotAnalyzed) {
		t.Fatalf("ApplyAnalyzedTrash before AnalyzeTrash = %v, want ErrNotAnalyzed", err)
	}
	if _, err := e.svc.AnalyzeTrash(ctx, []recommendation.RecommendationID{recommendation.RecPackageCaches}); err != nil {
		t.Fatal(err)
	}
	if res, err := e.svc.ApplyAnalyzedTrash(ctx, id, []string{testHome + "/.nuget/packages"}); err != nil || res.Items != 1 {
		t.Fatalf("ApplyAnalyzedTrash = %+v, %v", res, err)
	}

	// The app's analysis is untouched: the user can still apply what it shows.
	res, err := e.svc.Apply(ctx, id, []string{testHome + "/Library/Caches/CocoaPods"})
	if err != nil || res.Items != 1 || res.FreedBytes != 60 {
		t.Fatalf("Apply after the automatic cleanup = %+v, %v", res, err)
	}
	// And the CLI's ApplyTrash still uses the app's analysis, not the automatic one.
	if _, err := e.svc.ApplyTrash(ctx, id, []string{testHome + "/.nuget/packages"}); !errors.Is(err, ErrNotAnalyzed) {
		t.Fatalf("ApplyTrash after Apply = %v, want ErrNotAnalyzed", err)
	}
}

func TestApplyTrashRefusesEveryCommandRecommendation(t *testing.T) {
	e := newEnv()
	e.runner.on("docker system df --format {{json .}}", cmdReply{stdout: `{"Type":"Images","Reclaimable":"2GB (50%)"}`})
	e.runner.on("docker system prune -f", cmdReply{})
	e.runner.on("brew cleanup --dry-run", cmdReply{stdout: "==> This operation would free approximately 15.2MB of disk space."})
	e.runner.on("brew cleanup", cmdReply{})
	e.analyze(t)
	before := len(e.runner.displays())
	for _, id := range recommendation.AllRecommendationIDs() {
		if recommendation.KindOf(id) == recommendation.KindTrash {
			continue
		}
		if _, err := e.svc.ApplyTrash(context.Background(), string(id), nil); !errors.Is(err, ErrNotTrashRecommendation) {
			t.Errorf("ApplyTrash(%s) = %v, want ErrNotTrashRecommendation", id, err)
		}
	}
	if calls := e.runner.displays()[before:]; len(calls) != 0 {
		t.Fatalf("commands ran: %v", calls)
	}
	if len(e.admin.scripts) != 0 {
		t.Fatalf("admin scripts ran: %v", e.admin.scripts)
	}
}
