package application

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain"
)

// Errors of the automatic cleanup.
var (
	// ErrAutoCleanBusy: a scan, a manual cleanup or another automatic run is in progress.
	ErrAutoCleanBusy = errors.New("a scan or cleanup is in progress")
	// ErrAutoCleanRunning: a manual operation was refused while the automatic cleanup runs.
	ErrAutoCleanRunning = errors.New("the automatic cleanup is running")
	// ErrNoAutoCleanSources: nothing allowed is selected.
	ErrNoAutoCleanSources = errors.New("no automatic cleanup sources selected")
)

// Skip codes of a source that did not run, besides the recommendation Reason* codes.
const (
	// SkipNotTrash: the source did not report a plain Trash action, so it never runs.
	SkipNotTrash = "not_trash"
	// SkipUnavailable: the analysis did not return the source.
	SkipUnavailable = "unavailable"
)

// ErrOperationBusy: another Desahogo process (the app or the command line)
// is cleaning right now.
var ErrOperationBusy = errors.New("Desahogo is busy with another cleanup")

// ProcessLock is an advisory lock shared by every Desahogo process, so the
// app and the command line never clean at the same time.
type ProcessLock interface {
	// TryLock takes the lock without waiting. It returns ErrOperationBusy
	// when another process holds it.
	TryLock() (release func(), err error)
}

// ActivityGuard keeps the automatic cleanup and manual operations apart: the
// automatic cleanup never starts while a manual scan or cleanup runs, and
// manual operations are refused while it runs. Cleanups (destructive
// operations) and the automatic cleanup also hold Process, when set, so they
// are refused while another Desahogo process cleans. A nil guard allows
// everything.
type ActivityGuard struct {
	Process ProcessLock

	mu     sync.Mutex
	manual int
	auto   bool
	// holders counts the operations of this process sharing the process lock.
	holders int
	release func()
}

// BeginManual marks a manual operation as running until end is called.
func (g *ActivityGuard) BeginManual() (end func(), err error) {
	if g == nil {
		return func() {}, nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.auto {
		return nil, ErrAutoCleanRunning
	}
	g.manual++
	var once sync.Once
	return func() {
		once.Do(func() {
			g.mu.Lock()
			g.manual--
			g.mu.Unlock()
		})
	}, nil
}

// BeginDestructive marks a manual cleanup as running until end is called. It
// also holds the process lock; cleanups of this same process share it.
func (g *ActivityGuard) BeginDestructive() (end func(), err error) {
	if g == nil {
		return func() {}, nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.auto {
		return nil, ErrAutoCleanRunning
	}
	if err := g.holdLocked(); err != nil {
		return nil, err
	}
	g.manual++
	var once sync.Once
	return func() {
		once.Do(func() {
			g.mu.Lock()
			g.manual--
			g.letGoLocked()
			g.mu.Unlock()
		})
	}, nil
}

// holdLocked takes the process lock for one more operation. g.mu is held.
func (g *ActivityGuard) holdLocked() error {
	if g.Process == nil {
		return nil
	}
	if g.holders == 0 {
		release, err := g.Process.TryLock()
		if err != nil {
			return err
		}
		g.release = release
	}
	g.holders++
	return nil
}

// letGoLocked releases the process lock after the last operation. g.mu is held.
func (g *ActivityGuard) letGoLocked() {
	if g.Process == nil || g.holders == 0 {
		return
	}
	if g.holders--; g.holders == 0 && g.release != nil {
		g.release()
		g.release = nil
	}
}

// tryAuto starts the automatic cleanup when nothing else runs, in this
// process or in another one.
func (g *ActivityGuard) tryAuto() (end func(), ok bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.auto || g.manual > 0 {
		return nil, false
	}
	if err := g.holdLocked(); err != nil {
		return nil, false
	}
	g.auto = true
	return func() {
		g.mu.Lock()
		g.auto = false
		g.letGoLocked()
		g.mu.Unlock()
	}, true
}

func (g *ActivityGuard) autoRunning() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.auto
}

// QuickCleaner moves quick clean targets to the Trash.
type QuickCleaner interface {
	Run(ctx context.Context, targetIDs []string) (CleanResult, error)
}

// TrashRecommender analyzes and applies Trash recommendations only. It has no
// way to run a command recommendation.
type TrashRecommender interface {
	AnalyzeTrash(ctx context.Context, ids []domain.RecommendationID) ([]Recommendation, error)
	ApplyAnalyzedTrash(ctx context.Context, id string, paths []string) (RecommendationResult, error)
}

// AutoCleanStore persists the automatic cleanup state and run log.
type AutoCleanStore interface {
	Load() (domain.AutoCleanLog, error)
	Save(domain.AutoCleanLog) error
}

// AutoCleanDeps groups the collaborators of AutoCleanService.
type AutoCleanDeps struct {
	// Settings returns the current automatic cleanup settings.
	Settings func() domain.AutoCleanSettings
	Store    AutoCleanStore
	Quick    QuickCleaner
	Recs     TrashRecommender
	Guard    *ActivityGuard
	Notifier Notifier
	// Language returns the UI language for the notification. Optional.
	Language func() string
	// Refresh updates the menu bar item after a run. Optional.
	Refresh func()
	Now     func() time.Time
}

// AutoCleanStatus is what the settings page shows about the automatic cleanup.
type AutoCleanStatus struct {
	Enabled bool `json:"enabled"`
	Running bool `json:"running"`
	// NextRunMs is 0 while disabled.
	NextRunMs int64 `json:"nextRunMs"`
	LastRunMs int64 `json:"lastRunMs"`
	// Runs are the recorded runs, newest first.
	Runs    []domain.AutoCleanRun    `json:"runs"`
	Sources []domain.AutoCleanSource `json:"sources"`
}

// AutoCleanService runs the selected safe sources on the user's schedule.
// Every source moves items to the Trash; permanent actions never run.
type AutoCleanService struct {
	deps AutoCleanDeps
	// mu serializes reads and writes of the run log.
	mu sync.Mutex
}

// NewAutoCleanService wires the automatic cleanup.
func NewAutoCleanService(d AutoCleanDeps) *AutoCleanService {
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.Guard == nil {
		d.Guard = &ActivityGuard{}
	}
	if d.Language == nil {
		d.Language = func() string { return "en" }
	}
	if d.Refresh == nil {
		d.Refresh = func() {}
	}
	return &AutoCleanService{deps: d}
}

func (s *AutoCleanService) load() domain.AutoCleanLog {
	l, err := s.deps.Store.Load()
	if err != nil {
		return domain.AutoCleanLog{}
	}
	return l
}

// SettingsChanged arms a new or changed schedule at the current time, so
// scheduled times before the change never run.
func (s *AutoCleanService) SettingsChanged(old, next domain.AutoCleanSettings) {
	if !next.Enabled || old.SameSchedule(next) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.load()
	l.ArmedAtMs = s.deps.Now().UnixMilli()
	_ = s.deps.Store.Save(l)
}

// Tick runs the automatic cleanup when it is due. Called periodically.
func (s *AutoCleanService) Tick(ctx context.Context) {
	set := s.deps.Settings()
	if !set.Enabled {
		return
	}
	s.mu.Lock()
	l := s.load()
	if l.ArmedAtMs == 0 && l.LastRunMs == 0 {
		// No state (first launch or a lost file): start counting from now.
		l.ArmedAtMs = s.deps.Now().UnixMilli()
		_ = s.deps.Store.Save(l)
		s.mu.Unlock()
		return
	}
	s.mu.Unlock()
	if !s.due(set, l) {
		return
	}
	_, _ = s.run(ctx, domain.TriggerScheduled)
}

func (s *AutoCleanService) due(set domain.AutoCleanSettings, l domain.AutoCleanLog) bool {
	return domain.AutoCleanDue(set, time.UnixMilli(l.LastRunMs), time.UnixMilli(l.ArmedAtMs), s.deps.Now())
}

// RunNow runs the same safe pipeline right away, whatever the schedule.
func (s *AutoCleanService) RunNow(ctx context.Context) (domain.AutoCleanRun, error) {
	return s.run(ctx, domain.TriggerManual)
}

// Status reports the schedule and the recorded runs.
func (s *AutoCleanService) Status() (AutoCleanStatus, error) {
	set := s.deps.Settings()
	s.mu.Lock()
	l, err := s.deps.Store.Load()
	s.mu.Unlock()
	if err != nil {
		return AutoCleanStatus{}, err
	}
	st := AutoCleanStatus{Enabled: set.Enabled, Running: s.deps.Guard.autoRunning(), LastRunMs: l.LastRunMs,
		Runs: make([]domain.AutoCleanRun, 0, len(l.Runs)), Sources: domain.AutoCleanSources()}
	for i := len(l.Runs) - 1; i >= 0; i-- {
		st.Runs = append(st.Runs, l.Runs[i])
	}
	if set.Enabled {
		st.NextRunMs = set.NextRun(s.deps.Now()).UnixMilli()
	}
	return st, nil
}

func (s *AutoCleanService) run(ctx context.Context, trigger domain.AutoCleanTrigger) (domain.AutoCleanRun, error) {
	end, ok := s.deps.Guard.tryAuto()
	if !ok {
		return domain.AutoCleanRun{}, ErrAutoCleanBusy
	}
	defer end()
	set := s.deps.Settings()
	if trigger == domain.TriggerScheduled {
		// Another run may have finished since the tick looked: check again.
		s.mu.Lock()
		l := s.load()
		s.mu.Unlock()
		if !s.due(set, l) {
			return domain.AutoCleanRun{}, ErrAutoCleanBusy
		}
	}

	var quick []string
	var recIDs []domain.RecommendationID
	for _, id := range domain.SafeAutoCleanSources(set.Sources) {
		src, _ := domain.AutoCleanSourceByID(id)
		if src.Kind == domain.SourceQuickClean {
			quick = append(quick, id)
		} else {
			recIDs = append(recIDs, domain.RecommendationID(id))
		}
	}
	if len(quick)+len(recIDs) == 0 {
		return domain.AutoCleanRun{}, ErrNoAutoCleanSources
	}

	run := domain.AutoCleanRun{Trigger: trigger, Sources: []domain.AutoCleanSourceResult{}}
	for _, id := range quick {
		r := domain.AutoCleanSourceResult{ID: id}
		res, err := s.deps.Quick.Run(ctx, []string{id})
		if err != nil {
			r.Skipped, r.Failures = ReasonFailed, 1
		} else {
			r.FreedBytes, r.Items, r.Failures = res.MovedBytes, res.MovedItems, len(res.Failures)
		}
		run.Sources = append(run.Sources, r)
	}
	if len(recIDs) > 0 {
		run.Sources = append(run.Sources, s.runRecommendations(ctx, recIDs)...)
	}
	for _, r := range run.Sources {
		run.FreedBytes += r.FreedBytes
		run.Items += r.Items
		run.Failures += r.Failures
	}
	now := s.deps.Now()
	run.AtMs = now.UnixMilli()

	s.mu.Lock()
	l := s.load()
	l.LastRunMs = run.AtMs
	l = l.Append(run)
	_ = s.deps.Store.Save(l)
	s.mu.Unlock()

	if run.FreedBytes > 0 && s.deps.Notifier != nil {
		lang := s.deps.Language()
		txt := monitorTexts(lang)
		msg := strings.ReplaceAll(txt.AutoCleanBody, "{freed}", domain.FormatBytes(run.FreedBytes, lang))
		_ = s.deps.Notifier.Notify(ctx, txt.AutoCleanTitle, msg)
	}
	s.deps.Refresh()
	return run, nil
}

// runRecommendations analyzes the selected Trash recommendations and moves
// their plain, preselected items to the Trash. Apply re-checks every item and
// the safety guard before it moves.
func (s *AutoCleanService) runRecommendations(ctx context.Context, ids []domain.RecommendationID) []domain.AutoCleanSourceResult {
	out := make([]domain.AutoCleanSourceResult, 0, len(ids))
	recs, err := s.deps.Recs.AnalyzeTrash(ctx, ids)
	for _, id := range ids {
		r := domain.AutoCleanSourceResult{ID: string(id)}
		var rec *Recommendation
		for i := range recs {
			if recs[i].ID == id {
				rec = &recs[i]
			}
		}
		switch {
		case err != nil:
			r.Skipped, r.Failures = ReasonFailed, 1
		case rec == nil:
			r.Skipped = SkipUnavailable
		case rec.Kind != domain.KindTrash || rec.Permanent || domain.KindOf(id) != domain.KindTrash:
			r.Skipped = SkipNotTrash
		case !rec.Available || !rec.Actionable:
			r.Skipped = cmp.Or(rec.Reason, SkipUnavailable)
		default:
			paths := []string{}
			for _, it := range rec.Items {
				if !it.Deselected && it.Command == "" && !slices.Contains(paths, it.Path) {
					paths = append(paths, it.Path)
				}
			}
			if len(paths) == 0 {
				r.Skipped = ReasonNothingToClean
				break
			}
			res, err := s.deps.Recs.ApplyAnalyzedTrash(ctx, string(id), paths)
			if err != nil {
				r.Skipped, r.Failures = ReasonFailed, 1
				break
			}
			r.FreedBytes, r.Items, r.Failures = res.FreedBytes, res.Items, len(res.Failures)
		}
		out = append(out, r)
	}
	return out
}
