package desktop

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	autocleanapp "github.com/P0ND4/desahogo/desahogo_app/internal/application/autoclean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/clean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/duplicates"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/recommendations"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/uninstaller"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/autoclean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

type memAutoLog struct{ log autoclean.AutoCleanLog }

func (m *memAutoLog) Load() (autoclean.AutoCleanLog, error) { return m.log, nil }
func (m *memAutoLog) Save(l autoclean.AutoCleanLog) error   { m.log = l; return nil }

type countingQuick struct{ ids []string }

func (q *countingQuick) Run(_ context.Context, ids []string) (clean.CleanResult, error) {
	q.ids = append(q.ids, ids...)
	return clean.CleanResult{MovedBytes: 10, MovedItems: 1}, nil
}

type noRecs struct{}

func (noRecs) AnalyzeTrash(context.Context, []recommendation.RecommendationID) ([]recommendations.Recommendation, error) {
	return nil, nil
}

func (noRecs) ApplyAnalyzedTrash(context.Context, string, []string) (recommendations.RecommendationResult, error) {
	return recommendations.RecommendationResult{}, errors.New("not expected")
}

func newAutoApp(guard *autocleanapp.ActivityGuard) (*App, *countingQuick, *memAutoLog) {
	q, log := &countingQuick{}, &memAutoLog{}
	svc := autocleanapp.NewAutoCleanService(autocleanapp.AutoCleanDeps{
		Settings: func() autoclean.AutoCleanSettings { return autoclean.DefaultAutoCleanSettings() },
		Store:    log, Quick: q, Recs: noRecs{}, Guard: guard,
		Now: func() time.Time { return time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC) },
	})
	return New(Deps{AutoClean: svc, Guard: guard}), q, log
}

func TestRunAutoCleanNowRunsTheSafePipelineAndRecordsIt(t *testing.T) {
	a, q, log := newAutoApp(&autocleanapp.ActivityGuard{})
	run, err := a.RunAutoCleanNow()
	if err != nil {
		t.Fatal(err)
	}
	if run.Trigger != autoclean.TriggerManual || len(q.ids) != 4 || run.FreedBytes != 40 {
		t.Fatalf("run = %+v, ids = %v", run, q.ids)
	}
	st, err := a.GetAutoCleanStatus()
	if err != nil || len(st.Runs) != 1 || st.Enabled || st.NextRunMs != 0 || len(log.log.Runs) != 1 {
		t.Fatalf("status = %+v, %v", st, err)
	}
}

func TestRunAutoCleanNowWaitsForAManualOperation(t *testing.T) {
	guard := &autocleanapp.ActivityGuard{}
	a, q, _ := newAutoApp(guard)
	end, _ := guard.BeginManual()
	defer end()
	if _, err := a.RunAutoCleanNow(); !errors.Is(err, autocleanapp.ErrAutoCleanBusy) {
		t.Fatalf("RunAutoCleanNow = %v", err)
	}
	if len(q.ids) != 0 {
		t.Fatal("ran during a manual operation")
	}
}

type blockingQuick struct {
	started, release chan struct{}
	once             *sync.Once
}

func (q blockingQuick) Run(context.Context, []string) (clean.CleanResult, error) {
	q.once.Do(func() { close(q.started) })
	<-q.release
	return clean.CleanResult{}, nil
}

func TestManualOperationsAreRefusedWhileTheAutomaticCleanupRuns(t *testing.T) {
	guard := &autocleanapp.ActivityGuard{}
	q := blockingQuick{started: make(chan struct{}), release: make(chan struct{}), once: &sync.Once{}}
	svc := autocleanapp.NewAutoCleanService(autocleanapp.AutoCleanDeps{
		Settings: autoclean.DefaultAutoCleanSettings, Store: &memAutoLog{}, Quick: q, Recs: noRecs{}, Guard: guard,
	})
	a := New(Deps{AutoClean: svc, Guard: guard,
		Recommendations: recommendations.NewRecommendationsService(recommendations.RecommendationsDeps{}),
		Clean:           clean.NewQuickCleanService("/nonexistent-home", nil, nil),
		Duplicates:      duplicates.NewDuplicatesService(duplicates.DuplicatesDeps{}),
		Uninstaller:     uninstaller.NewUninstallerService(uninstaller.UninstallerDeps{})})
	done := make(chan struct{})
	go func() {
		_, _ = svc.RunNow(context.Background())
		close(done)
	}()
	<-q.started
	if _, err := a.RunQuickClean([]string{"user_logs"}); !errors.Is(err, autocleanapp.ErrAutoCleanRunning) {
		t.Errorf("RunQuickClean = %v", err)
	}
	if _, err := a.ApplyRecommendation("package_caches", nil); !errors.Is(err, autocleanapp.ErrAutoCleanRunning) {
		t.Errorf("ApplyRecommendation = %v", err)
	}
	if _, err := a.GetRecommendations(); !errors.Is(err, autocleanapp.ErrAutoCleanRunning) {
		t.Errorf("GetRecommendations = %v", err)
	}
	if err := a.StartScan(); !errors.Is(err, autocleanapp.ErrAutoCleanRunning) {
		t.Errorf("StartScan = %v", err)
	}
	// Emptying the Trash would delete what the automatic cleanup is moving there.
	if err := a.EmptyTrash(); !errors.Is(err, autocleanapp.ErrAutoCleanRunning) {
		t.Errorf("EmptyTrash = %v", err)
	}
	if err := a.MoveToTrash("/nonexistent-home/x"); !errors.Is(err, autocleanapp.ErrAutoCleanRunning) {
		t.Errorf("MoveToTrash = %v", err)
	}
	if _, err := a.TrashDuplicates([]string{"/nonexistent-home/x"}); !errors.Is(err, autocleanapp.ErrAutoCleanRunning) {
		t.Errorf("TrashDuplicates = %v", err)
	}
	if _, err := a.UninstallApp("/Applications/X.app", nil); !errors.Is(err, autocleanapp.ErrAutoCleanRunning) {
		t.Errorf("UninstallApp = %v", err)
	}
	if st, _ := a.GetAutoCleanStatus(); !st.Running {
		t.Error("status is not running")
	}
	close(q.release)
	<-done
}

// otherProcess is a process lock held by another Desahogo process (the CLI).
type otherProcess struct{}

func (otherProcess) TryLock() (func(), error) { return nil, autocleanapp.ErrOperationBusy }

func TestCleanupsAreRefusedWhileTheCommandLineCleans(t *testing.T) {
	guard := &autocleanapp.ActivityGuard{Process: otherProcess{}}
	a := New(Deps{Guard: guard,
		Recommendations: recommendations.NewRecommendationsService(recommendations.RecommendationsDeps{}),
		Clean:           clean.NewQuickCleanService("/nonexistent-home", nil, nil),
		Duplicates:      duplicates.NewDuplicatesService(duplicates.DuplicatesDeps{}),
		Uninstaller:     uninstaller.NewUninstallerService(uninstaller.UninstallerDeps{})})
	if _, err := a.RunQuickClean([]string{"user_logs"}); !errors.Is(err, autocleanapp.ErrOperationBusy) {
		t.Errorf("RunQuickClean = %v", err)
	}
	if _, err := a.ApplyRecommendation("package_caches", nil); !errors.Is(err, autocleanapp.ErrOperationBusy) {
		t.Errorf("ApplyRecommendation = %v", err)
	}
	if err := a.EmptyTrash(); !errors.Is(err, autocleanapp.ErrOperationBusy) {
		t.Errorf("EmptyTrash = %v", err)
	}
	if err := a.MoveToTrash("/nonexistent-home/x"); !errors.Is(err, autocleanapp.ErrOperationBusy) {
		t.Errorf("MoveToTrash = %v", err)
	}
	if _, err := a.TrashDuplicates([]string{"/nonexistent-home/x"}); !errors.Is(err, autocleanapp.ErrOperationBusy) {
		t.Errorf("TrashDuplicates = %v", err)
	}
	if _, err := a.UninstallApp("/Applications/X.app", nil); !errors.Is(err, autocleanapp.ErrOperationBusy) {
		t.Errorf("UninstallApp = %v", err)
	}
	// Read-only analysis is not a cleanup: it still runs.
	end, err := guard.BeginManual()
	if err != nil {
		t.Fatalf("BeginManual = %v", err)
	}
	end()
}

func TestAutoCleanWithoutServiceFailsSafely(t *testing.T) {
	a := New(Deps{})
	if _, err := a.GetAutoCleanStatus(); !errors.Is(err, ErrAutoCleanDisabled) {
		t.Fatalf("GetAutoCleanStatus = %v", err)
	}
	if _, err := a.RunAutoCleanNow(); !errors.Is(err, ErrAutoCleanDisabled) {
		t.Fatalf("RunAutoCleanNow = %v", err)
	}
}
