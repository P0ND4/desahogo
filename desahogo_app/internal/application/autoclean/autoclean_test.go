package autoclean

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/clean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/application/recommendations"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/autoclean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/recommendation"
)

type fakeQuick struct {
	mu    sync.Mutex
	calls [][]string
	bytes map[string]int64
	fail  map[string]bool
	// started, when set, is closed once Run is called and Run waits for release.
	started, release chan struct{}
}

func (q *fakeQuick) Run(_ context.Context, ids []string) (clean.CleanResult, error) {
	q.mu.Lock()
	q.calls = append(q.calls, append([]string(nil), ids...))
	started, release := q.started, q.release
	q.started = nil
	q.mu.Unlock()
	if started != nil {
		close(started)
		<-release
	}
	res := clean.CleanResult{Failures: []ports.CleanFailure{}}
	for _, id := range ids {
		if q.fail[id] {
			return clean.CleanResult{}, errors.New("boom")
		}
		res.MovedBytes += q.bytes[id]
		res.MovedItems++
	}
	return res, nil
}

func (q *fakeQuick) ids() []string {
	q.mu.Lock()
	defer q.mu.Unlock()
	var out []string
	for _, c := range q.calls {
		out = append(out, c...)
	}
	return out
}

type appliedTrash struct {
	id    string
	paths []string
}

// fakeRecs returns canned recommendations, even ones it was not asked for,
// so tests prove the pipeline itself never applies a command recommendation.
type fakeRecs struct {
	mu       sync.Mutex
	recs     []recommendations.Recommendation
	asked    []recommendation.RecommendationID
	applied  []appliedTrash
	applyErr error
}

func (r *fakeRecs) AnalyzeTrash(_ context.Context, ids []recommendation.RecommendationID) ([]recommendations.Recommendation, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.asked = append(r.asked, ids...)
	return r.recs, nil
}

func (r *fakeRecs) ApplyAnalyzedTrash(_ context.Context, id string, paths []string) (recommendations.RecommendationResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.applied = append(r.applied, appliedTrash{id, paths})
	if r.applyErr != nil {
		return recommendations.RecommendationResult{}, r.applyErr
	}
	res := recommendations.RecommendationResult{Failures: []ports.CleanFailure{}}
	for _, rec := range r.recs {
		if string(rec.ID) != id {
			continue
		}
		for _, it := range rec.Items {
			if slices.Contains(paths, it.Path) {
				res.FreedBytes += it.Bytes
				res.Items++
			}
		}
	}
	return res, nil
}

type memAutoCleanStore struct {
	mu    sync.Mutex
	log   autoclean.AutoCleanLog
	saves int
}

func (s *memAutoCleanStore) Load() (autoclean.AutoCleanLog, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.log, nil
}

func (s *memAutoCleanStore) Save(l autoclean.AutoCleanLog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.log = l
	s.saves++
	return nil
}

type autoFixture struct {
	settings autoclean.AutoCleanSettings
	now      time.Time
	quick    *fakeQuick
	recs     *fakeRecs
	store    *memAutoCleanStore
	guard    *ActivityGuard
	notifier *fakeNotifier
	lang     string
	refresh  int
	svc      *AutoCleanService
	mu       sync.Mutex
}

// 2026-11-29 is a Sunday.
var sunday10 = time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)

func newAutoFixture() *autoFixture {
	f := &autoFixture{
		settings: autoclean.AutoCleanSettings{Enabled: true, Frequency: autoclean.AutoCleanWeekly, Weekday: 0, Hour: 10,
			Sources: []string{"user_caches", "user_logs"}},
		now:      sunday10.Add(time.Minute),
		quick:    &fakeQuick{bytes: map[string]int64{"user_caches": 2_000_000_000, "user_logs": 1_200_000_000}, fail: map[string]bool{}},
		recs:     &fakeRecs{},
		store:    &memAutoCleanStore{log: autoclean.AutoCleanLog{ArmedAtMs: sunday10.AddDate(0, 0, -30).UnixMilli()}},
		guard:    &ActivityGuard{},
		notifier: &fakeNotifier{},
		lang:     "en",
	}
	f.svc = NewAutoCleanService(AutoCleanDeps{
		Settings: func() autoclean.AutoCleanSettings { f.mu.Lock(); defer f.mu.Unlock(); return f.settings },
		Store:    f.store,
		Quick:    f.quick,
		Recs:     f.recs,
		Guard:    f.guard,
		Notifier: f.notifier,
		Language: func() string { return f.lang },
		Refresh:  func() { f.mu.Lock(); f.refresh++; f.mu.Unlock() },
		Now:      func() time.Time { f.mu.Lock(); defer f.mu.Unlock(); return f.now },
	})
	return f
}

func (f *autoFixture) setNow(t time.Time) {
	f.mu.Lock()
	f.now = t
	f.mu.Unlock()
}

func TestTickRunsWhenDueAndNotifiesTheFreedSpace(t *testing.T) {
	f := newAutoFixture()
	f.svc.Tick(context.Background())
	if got := f.quick.ids(); !slices.Equal(got, []string{"user_caches", "user_logs"}) {
		t.Fatalf("quick clean ran %v", got)
	}
	if f.notifier.count() != 1 || f.notifier.sent[0].message != "Desahogo freed 3.2 GB" {
		t.Fatalf("notifications = %+v", f.notifier.sent)
	}
	if f.refresh != 1 {
		t.Fatalf("menu bar refreshed %d times", f.refresh)
	}
	l := f.store.log
	if len(l.Runs) != 1 || l.LastRunMs != f.now.UnixMilli() {
		t.Fatalf("log = %+v", l)
	}
	r := l.Runs[0]
	if r.Trigger != autoclean.TriggerScheduled || r.FreedBytes != 3_200_000_000 || r.Items != 2 || r.Failures != 0 ||
		len(r.Sources) != 2 || r.Sources[0].ID != "user_caches" || r.Sources[0].FreedBytes != 2_000_000_000 {
		t.Fatalf("run = %+v", r)
	}
}

func TestNotificationUsesSpanishFormatting(t *testing.T) {
	f := newAutoFixture()
	f.lang = "es"
	f.svc.Tick(context.Background())
	if f.notifier.count() != 1 || f.notifier.sent[0].message != "Desahogo liberó 3,2 GB" || f.notifier.sent[0].title != "Desahogo" {
		t.Fatalf("notifications = %+v", f.notifier.sent)
	}
}

func TestNothingFreedSendsNoNotification(t *testing.T) {
	f := newAutoFixture()
	f.quick.bytes = map[string]int64{}
	f.svc.Tick(context.Background())
	if f.notifier.count() != 0 {
		t.Fatalf("notifications = %+v", f.notifier.sent)
	}
	if len(f.store.log.Runs) != 1 {
		t.Fatalf("run not recorded: %+v", f.store.log)
	}
}

func TestTickRunsOncePerPeriod(t *testing.T) {
	f := newAutoFixture()
	ctx := context.Background()
	f.svc.Tick(ctx)
	for _, d := range []time.Duration{5 * time.Minute, time.Hour, 6 * 24 * time.Hour} {
		f.setNow(sunday10.Add(d))
		f.svc.Tick(ctx)
	}
	if n := len(f.store.log.Runs); n != 1 {
		t.Fatalf("ran %d times in one period", n)
	}
	f.setNow(sunday10.AddDate(0, 0, 7).Add(time.Minute))
	f.svc.Tick(ctx)
	if n := len(f.store.log.Runs); n != 2 {
		t.Fatalf("next period ran %d times in total", n)
	}
}

func TestTickBeforeTheTimeOrDisabledDoesNothing(t *testing.T) {
	f := newAutoFixture()
	f.setNow(sunday10.Add(-time.Minute))
	f.store.log.LastRunMs = sunday10.AddDate(0, 0, -7).UnixMilli()
	f.svc.Tick(context.Background())
	f.settings.Enabled = false
	f.setNow(sunday10.Add(time.Minute))
	f.svc.Tick(context.Background())
	if calls := f.quick.ids(); len(calls) != 0 || len(f.store.log.Runs) != 0 {
		t.Fatalf("ran: %v", calls)
	}
}

func TestCatchUpOnLaunchOnlyWithinSevenDays(t *testing.T) {
	f := newAutoFixture()
	f.settings = autoclean.AutoCleanSettings{Enabled: true, Frequency: autoclean.AutoCleanMonthly, Day: 1, Hour: 10,
		Sources: []string{"user_logs"}}
	f.store.log = autoclean.AutoCleanLog{ArmedAtMs: time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC).UnixMilli(),
		LastRunMs: time.Date(2026, 10, 1, 10, 0, 0, 0, time.UTC).UnixMilli()}
	// Closed on 1 November; opened 8 days later: too late.
	f.setNow(time.Date(2026, 11, 9, 10, 1, 0, 0, time.UTC))
	f.svc.Tick(context.Background())
	if len(f.quick.ids()) != 0 {
		t.Fatal("caught up a run more than 7 days late")
	}
	// Opened 6 days later: catch up once.
	f.setNow(time.Date(2026, 11, 7, 9, 0, 0, 0, time.UTC))
	f.svc.Tick(context.Background())
	f.setNow(time.Date(2026, 11, 7, 9, 10, 0, 0, time.UTC))
	f.svc.Tick(context.Background())
	if n := len(f.quick.ids()); n != 1 {
		t.Fatalf("caught up %d times", n)
	}
}

func TestFirstTickWithoutStateArmsInsteadOfRunning(t *testing.T) {
	f := newAutoFixture()
	f.store.log = autoclean.AutoCleanLog{}
	f.svc.Tick(context.Background())
	if len(f.quick.ids()) != 0 {
		t.Fatal("ran on the first tick without an armed schedule")
	}
	if f.store.log.ArmedAtMs != f.now.UnixMilli() {
		t.Fatalf("armed at %d", f.store.log.ArmedAtMs)
	}
}

func TestChangingTheScheduleArmsItWithoutAnImmediateRun(t *testing.T) {
	f := newAutoFixture()
	f.store.log.LastRunMs = sunday10.AddDate(0, 0, -7).Add(time.Minute).UnixMilli()
	// On Thursday the user moves the run to Wednesday: no catch-up for yesterday.
	thursday := sunday10.AddDate(0, 0, 4)
	f.setNow(thursday)
	old := f.settings
	f.settings.Weekday = 3
	f.svc.SettingsChanged(old, f.settings)
	f.svc.Tick(context.Background())
	if len(f.quick.ids()) != 0 {
		t.Fatal("changing the schedule ran right away")
	}
	f.setNow(sunday10.AddDate(0, 0, 10).Add(time.Minute))
	f.svc.Tick(context.Background())
	if len(f.quick.ids()) != 2 {
		t.Fatalf("next Wednesday did not run: %v", f.quick.ids())
	}
}

func TestSourcesOutsideTheAllowlistNeverRun(t *testing.T) {
	f := newAutoFixture()
	// Settings that bypassed normalization ask for permanent actions.
	f.settings.Sources = []string{"docker_prune", "brew_cleanup", "time_machine_snapshots", "simulator_runtimes",
		"ollama_models", "conda_clean", "simulators_unavailable", "old_downloads", "package_caches"}
	f.recs.recs = []recommendations.Recommendation{
		{ID: recommendation.RecDocker, Kind: recommendation.KindCommand, Permanent: true, Available: true, Actionable: true, Bytes: 9e9,
			Items: []recommendations.RecommendationItem{{Path: "docker"}}},
		{ID: recommendation.RecSimRuntimes, Kind: recommendation.KindCommand, Permanent: true, Available: true, Actionable: true,
			Items: []recommendations.RecommendationItem{{Path: "ios-17", Command: "xcrun simctl runtime delete ios-17", Bytes: 7e9}}},
		{ID: recommendation.RecPackageCaches, Kind: recommendation.KindTrash, Available: true, Actionable: true,
			Items: []recommendations.RecommendationItem{{Path: "/h/.nuget/packages", Bytes: 500}}},
	}
	run, err := f.svc.RunNow(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(f.recs.asked, []recommendation.RecommendationID{recommendation.RecPackageCaches}) {
		t.Fatalf("analyzed %v", f.recs.asked)
	}
	if len(f.recs.applied) != 1 || f.recs.applied[0].id != "package_caches" {
		t.Fatalf("applied %+v", f.recs.applied)
	}
	if len(f.quick.ids()) != 0 || run.FreedBytes != 500 || run.Trigger != autoclean.TriggerManual {
		t.Fatalf("run = %+v, quick = %v", run, f.quick.ids())
	}
}

func TestRecommendationSourcesApplyOnlyPlainSelectedItems(t *testing.T) {
	f := newAutoFixture()
	f.settings.Sources = []string{"app_caches", "package_caches", "forgotten_projects", "xcode_device_support"}
	f.recs.recs = []recommendations.Recommendation{
		{ID: recommendation.RecAppCaches, Kind: recommendation.KindTrash, Available: true, Actionable: true, Items: []recommendations.RecommendationItem{
			{Path: "/h/Library/Caches/Slack", Bytes: 100},
			{Path: "/h/Library/Caches/Spotify", Bytes: 50, Deselected: true, Note: recommendations.NoteAppRunning},
		}},
		{ID: recommendation.RecPackageCaches, Kind: recommendation.KindTrash, Available: true, Reason: recommendations.ReasonNothingToClean},
		{ID: recommendation.RecForgottenProjects, Kind: recommendation.KindTrash, Available: false, Reason: recommendations.ReasonNoPermission},
		// A Trash recommendation that somehow reports a command item is skipped, not run.
		{ID: recommendation.RecDeviceSupport, Kind: recommendation.KindTrash, Available: true, Actionable: true, Permanent: true,
			Items: []recommendations.RecommendationItem{{Path: "/h/x", Bytes: 1}}},
	}
	run, err := f.svc.RunNow(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(f.recs.applied) != 1 || !slices.Equal(f.recs.applied[0].paths, []string{"/h/Library/Caches/Slack"}) {
		t.Fatalf("applied %+v", f.recs.applied)
	}
	skipped := map[string]string{}
	for _, s := range run.Sources {
		skipped[s.ID] = s.Skipped
	}
	if skipped["package_caches"] != recommendations.ReasonNothingToClean || skipped["forgotten_projects"] != recommendations.ReasonNoPermission ||
		skipped["xcode_device_support"] != SkipNotTrash || skipped["app_caches"] != "" {
		t.Fatalf("sources = %+v", run.Sources)
	}
}

func TestFailuresAreCountedAndRecorded(t *testing.T) {
	f := newAutoFixture()
	f.settings.Sources = []string{"user_caches", "user_logs", "app_caches"}
	f.quick.fail["user_logs"] = true
	f.recs.recs = []recommendations.Recommendation{{ID: recommendation.RecAppCaches, Kind: recommendation.KindTrash, Available: true, Actionable: true,
		Items: []recommendations.RecommendationItem{{Path: "/h/Library/Caches/Slack", Bytes: 100}}}}
	f.recs.applyErr = recommendations.ErrApplyRunning
	run, err := f.svc.RunNow(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if run.Failures != 2 || run.FreedBytes != 2_000_000_000 || run.Items != 1 {
		t.Fatalf("run = %+v", run)
	}
}

func TestNeverRunsDuringAManualOperation(t *testing.T) {
	f := newAutoFixture()
	end, err := f.guard.BeginManual()
	if err != nil {
		t.Fatal(err)
	}
	f.svc.Tick(context.Background())
	if _, err := f.svc.RunNow(context.Background()); !errors.Is(err, ErrAutoCleanBusy) {
		t.Fatalf("RunNow during a scan = %v", err)
	}
	if len(f.quick.ids()) != 0 || len(f.store.log.Runs) != 0 {
		t.Fatal("ran during a manual operation")
	}
	end()
	f.svc.Tick(context.Background())
	if len(f.store.log.Runs) != 1 {
		t.Fatal("did not run once the manual operation ended")
	}
}

func TestManualOperationsWaitForARunningCleanup(t *testing.T) {
	f := newAutoFixture()
	f.quick.started, f.quick.release = make(chan struct{}), make(chan struct{})
	started := f.quick.started
	done := make(chan struct{})
	go func() {
		f.svc.Tick(context.Background())
		close(done)
	}()
	<-started
	if _, err := f.guard.BeginManual(); !errors.Is(err, ErrAutoCleanRunning) {
		t.Fatalf("BeginManual during a cleanup = %v", err)
	}
	if st, _ := f.svc.Status(); !st.Running {
		t.Fatal("status does not report the running cleanup")
	}
	if _, err := f.svc.RunNow(context.Background()); !errors.Is(err, ErrAutoCleanBusy) {
		t.Fatalf("second run = %v", err)
	}
	close(f.quick.release)
	<-done
	end, err := f.guard.BeginManual()
	if err != nil {
		t.Fatal(err)
	}
	end()
}

func TestRunNowWithoutSourcesFails(t *testing.T) {
	f := newAutoFixture()
	f.settings.Sources = []string{"docker_prune"}
	if _, err := f.svc.RunNow(context.Background()); !errors.Is(err, ErrNoAutoCleanSources) {
		t.Fatalf("RunNow = %v", err)
	}
}

func TestStatusReportsNextRunAndNewestRunsFirst(t *testing.T) {
	f := newAutoFixture()
	f.setNow(sunday10.Add(-time.Hour))
	f.store.log.Runs = []autoclean.AutoCleanRun{{AtMs: 1}, {AtMs: 2}}
	f.store.log.LastRunMs = 2
	st, err := f.svc.Status()
	if err != nil {
		t.Fatal(err)
	}
	if !st.Enabled || st.NextRunMs != sunday10.UnixMilli() || st.LastRunMs != 2 || st.Running {
		t.Fatalf("status = %+v", st)
	}
	if len(st.Runs) != 2 || st.Runs[0].AtMs != 2 {
		t.Fatalf("runs = %+v", st.Runs)
	}
	if len(st.Sources) != len(autoclean.AutoCleanSources()) {
		t.Fatalf("sources = %+v", st.Sources)
	}
	f.settings.Enabled = false
	if st, _ := f.svc.Status(); st.NextRunMs != 0 || st.Enabled {
		t.Fatalf("disabled status = %+v", st)
	}
}

func TestActivityGuardAllowsConcurrentManualOperations(t *testing.T) {
	var g ActivityGuard
	end1, err1 := g.BeginManual()
	end2, err2 := g.BeginManual()
	if err1 != nil || err2 != nil {
		t.Fatal(err1, err2)
	}
	end1()
	if _, ok := g.tryAuto(); ok {
		t.Fatal("auto started while a manual operation runs")
	}
	end2()
	end2() // ending twice is harmless
	endAuto, ok := g.tryAuto()
	if !ok {
		t.Fatal("auto blocked after manual operations ended")
	}
	endAuto()
	var nilGuard *ActivityGuard
	end, err := nilGuard.BeginManual()
	if err != nil {
		t.Fatal(err)
	}
	end()
}
