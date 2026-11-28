package application

import (
	"context"
	"errors"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

func TestAnalyzeTrashRunsOnlyTheRequestedTrashDetectors(t *testing.T) {
	e := newEnv()
	artifact(e, testHome+"/.nuget/packages", 50)
	e.build()
	recs, err := e.svc.AnalyzeTrash(context.Background(), []domain.RecommendationID{
		domain.RecPackageCaches, domain.RecDocker, domain.RecHomebrew, domain.RecTimeMachine,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 1 || recs[0].ID != domain.RecPackageCaches || recs[0].Bytes != 50 {
		t.Fatalf("recs = %+v", recs)
	}
	if calls := e.runner.displays(); len(calls) != 0 {
		t.Fatalf("command probes ran: %v", calls)
	}
	// The analysis is kept so ApplyTrash can check paths against it.
	res, err := e.svc.ApplyTrash(context.Background(), string(domain.RecPackageCaches), []string{testHome + "/.nuget/packages"})
	if err != nil || res.Items != 1 || res.FreedBytes != 50 {
		t.Fatalf("ApplyTrash = %+v, %v", res, err)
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
	for _, id := range domain.AllRecommendationIDs() {
		if domain.KindOf(id) == domain.KindTrash {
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
