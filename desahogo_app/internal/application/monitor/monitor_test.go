package monitor

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/autoclean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/settings"
)

const gB = settings.BytesPerGB

type fakeDisk struct {
	mu          sync.Mutex
	total, free int64
	err         error
}

func (d *fakeDisk) Usage(string) (int64, int64, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.total, d.free, d.err
}

func (d *fakeDisk) set(free int64) {
	d.mu.Lock()
	d.free = free
	d.mu.Unlock()
}

type sentNotification struct{ title, message string }

type fakeNotifier struct {
	mu   sync.Mutex
	sent []sentNotification
	err  error
}

func (n *fakeNotifier) Notify(_ context.Context, title, message string) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.sent = append(n.sent, sentNotification{title, message})
	return n.err
}

func (n *fakeNotifier) count() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return len(n.sent)
}

type fakePresenter struct {
	mu    sync.Mutex
	views []StatusView
}

func (p *fakePresenter) Present(v StatusView) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.views = append(p.views, v)
}

func (p *fakePresenter) last() StatusView {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.views) == 0 {
		return StatusView{}
	}
	return p.views[len(p.views)-1]
}

type fakeStore struct {
	mu      sync.Mutex
	loaded  settings.Settings
	loadErr error
	saved   []settings.Settings
	saveErr error
}

func (s *fakeStore) Load() (settings.Settings, error) { return s.loaded, s.loadErr }

func (s *fakeStore) Save(v settings.Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saveErr != nil {
		return s.saveErr
	}
	s.saved = append(s.saved, v)
	return nil
}

type fakeTicker struct{ c chan time.Time }

func (t fakeTicker) C() <-chan time.Time { return t.c }
func (t fakeTicker) Stop()               {}

type fakeClock struct {
	mu      sync.Mutex
	tickers map[time.Duration]fakeTicker
	created chan time.Duration
}

func newFakeClock() *fakeClock {
	return &fakeClock{tickers: map[time.Duration]fakeTicker{}, created: make(chan time.Duration, 4)}
}

func (c *fakeClock) NewTicker(d time.Duration) Ticker {
	c.mu.Lock()
	t := fakeTicker{c: make(chan time.Time)}
	c.tickers[d] = t
	c.mu.Unlock()
	c.created <- d
	return t
}

func (c *fakeClock) tick(d time.Duration) {
	c.mu.Lock()
	t := c.tickers[d]
	c.mu.Unlock()
	t.c <- time.Time{}
}

type monitorFixture struct {
	disk      *fakeDisk
	notifier  *fakeNotifier
	presenter *fakePresenter
	store     *fakeStore
	clock     *fakeClock
	monitor   *MonitorService
}

func newMonitorFixture(t *testing.T, loaded settings.Settings, free int64) *monitorFixture {
	t.Helper()
	f := &monitorFixture{
		disk:      &fakeDisk{total: 500 * gB, free: free},
		notifier:  &fakeNotifier{},
		presenter: &fakePresenter{},
		store:     &fakeStore{loaded: loaded},
		clock:     newFakeClock(),
	}
	f.monitor = NewMonitorService(MonitorDeps{
		Disk: f.disk, Path: "/", Notifier: f.notifier, Presenter: f.presenter, Store: f.store,
		NewTicker: f.clock.NewTicker, RefreshEvery: time.Minute, CheckEvery: 5 * time.Minute,
	})
	return f
}

func TestMonitorLoadsSettingsAndFallsBackToDefaults(t *testing.T) {
	f := newMonitorFixture(t, settings.Settings{ThresholdGB: 25, ShowInMenuBar: true}, 50*gB)
	if got := f.monitor.Settings(); got.ThresholdGB != 25 || got.AlertsEnabled {
		t.Fatalf("settings = %+v", got)
	}
	f.store.loadErr = errors.New("permission denied")
	m := NewMonitorService(MonitorDeps{Disk: f.disk, Store: f.store, Notifier: f.notifier, Presenter: f.presenter})
	if got := m.Settings(); !got.Equal(settings.DefaultSettings()) {
		t.Fatalf("settings after a load error = %+v, want defaults", got)
	}
}

func TestMonitorClampsLoadedSettings(t *testing.T) {
	f := newMonitorFixture(t, settings.Settings{ThresholdGB: 900}, 50*gB)
	if got := f.monitor.Settings().ThresholdGB; got != settings.MaxThresholdGB {
		t.Fatalf("threshold = %d", got)
	}
}

func TestRefreshPresentsLocalizedFreeSpace(t *testing.T) {
	f := newMonitorFixture(t, settings.DefaultSettings(), 18_400_000_000)
	f.monitor.Refresh()
	v := f.presenter.last()
	if !v.Visible || v.Title != "18.4 GB" || v.Warning {
		t.Fatalf("english view = %+v", v)
	}
	if v.Info != "Free: 18.4 GB of 500 GB" || v.Open != "Open Desahogo" || v.QuickClean != "Quick clean…" ||
		v.Scan != "Scan now" || v.Quit != "Quit Desahogo" {
		t.Fatalf("english labels = %+v", v)
	}
	f.monitor.SetLanguage("es")
	v = f.presenter.last()
	if v.Title != "18,4 GB" || v.Info != "Libre: 18,4 GB de 500 GB" || v.Open != "Abrir Desahogo" ||
		v.QuickClean != "Limpieza rápida…" || v.Scan != "Analizar ahora" || v.Quit != "Salir de Desahogo" {
		t.Fatalf("spanish view = %+v", v)
	}
}

func TestRefreshWarnsBelowThreshold(t *testing.T) {
	f := newMonitorFixture(t, settings.DefaultSettings(), 8*gB)
	f.monitor.Refresh()
	v := f.presenter.last()
	if !v.Warning || v.Title != "⚠︎ 8 GB" {
		t.Fatalf("view below threshold = %+v", v)
	}
	if f.notifier.count() != 0 {
		t.Fatal("refresh must not notify; only checks do")
	}
}

func TestRefreshHidesTheItemWhenTurnedOff(t *testing.T) {
	f := newMonitorFixture(t, settings.Settings{ThresholdGB: 10, ShowInMenuBar: false}, 50*gB)
	f.monitor.Refresh()
	if f.presenter.last().Visible {
		t.Fatal("status item must be hidden")
	}
}

func TestRefreshKeepsLastValuesWhenDiskStatsFail(t *testing.T) {
	f := newMonitorFixture(t, settings.DefaultSettings(), 50*gB)
	f.monitor.Refresh()
	f.disk.err = errors.New("statfs failed")
	f.monitor.Refresh()
	if v := f.presenter.last(); v.Title != "50 GB" {
		t.Fatalf("view after a failed read = %+v", v)
	}
}

func TestCheckNotifiesOncePerCrossing(t *testing.T) {
	f := newMonitorFixture(t, settings.DefaultSettings(), 50*gB)
	ctx := context.Background()
	f.monitor.Check(ctx)
	f.disk.set(9_500_000_000)
	f.monitor.Check(ctx)
	f.monitor.Check(ctx)
	if f.notifier.count() != 1 {
		t.Fatalf("sent %d notifications, want 1", f.notifier.count())
	}
	n := f.notifier.sent[0]
	if n.title != "Low disk space" || n.message != "Only 9.5 GB free on your Mac. Open Desahogo to free up space." {
		t.Fatalf("notification = %+v", n)
	}
	f.disk.set(11 * gB)
	f.monitor.Check(ctx)
	f.disk.set(9 * gB)
	f.monitor.Check(ctx)
	if f.notifier.count() != 1 {
		t.Fatal("must not re-arm inside the 2 GB margin")
	}
	f.disk.set(12 * gB)
	f.monitor.Check(ctx)
	f.disk.set(9 * gB)
	f.monitor.SetLanguage("es")
	f.monitor.Check(ctx)
	if f.notifier.count() != 2 {
		t.Fatalf("sent %d notifications, want 2 after re-arming", f.notifier.count())
	}
	if n := f.notifier.sent[1]; n.title != "Poco espacio en disco" ||
		n.message != "Solo quedan 9 GB libres en tu Mac. Abre Desahogo para liberar espacio." {
		t.Fatalf("spanish notification = %+v", n)
	}
}

func TestCheckNeverNotifiesWithAlertsOff(t *testing.T) {
	s := settings.DefaultSettings()
	s.AlertsEnabled = false
	f := newMonitorFixture(t, s, 2*gB)
	f.monitor.Check(context.Background())
	if f.notifier.count() != 0 {
		t.Fatal("alerts off must never notify")
	}
	if !f.presenter.last().Warning {
		t.Fatal("the menu bar still warns below the threshold")
	}
}

func TestSaveSettingsPersistsClampsAndAppliesNow(t *testing.T) {
	f := newMonitorFixture(t, settings.DefaultSettings(), 15*gB)
	ctx := context.Background()
	f.monitor.Check(ctx)
	got, err := f.monitor.SaveSettings(ctx, settings.Settings{ThresholdGB: 250, AlertsEnabled: true, ShowInMenuBar: true})
	if err != nil {
		t.Fatal(err)
	}
	if got.ThresholdGB != 100 || len(f.store.saved) != 1 || f.store.saved[0].ThresholdGB != 100 {
		t.Fatalf("saved = %+v, returned %+v", f.store.saved, got)
	}
	if f.notifier.count() != 1 || !f.presenter.last().Warning {
		t.Fatal("raising the threshold above free space must alert and warn right away")
	}
	if _, err := f.monitor.SaveSettings(ctx, settings.Settings{ThresholdGB: 5, ShowInMenuBar: false}); err != nil {
		t.Fatal(err)
	}
	if f.presenter.last().Visible {
		t.Fatal("hiding the menu bar item must apply right away")
	}
}

func TestSaveSettingsKeepsPreviousOnStoreError(t *testing.T) {
	f := newMonitorFixture(t, settings.DefaultSettings(), 50*gB)
	f.store.saveErr = errors.New("disk full")
	if _, err := f.monitor.SaveSettings(context.Background(), settings.Settings{ThresholdGB: 40}); err == nil {
		t.Fatal("want the store error")
	}
	if got := f.monitor.Settings(); !got.Equal(settings.DefaultSettings()) {
		t.Fatalf("settings changed after a failed save: %+v", got)
	}
}

func TestTestAlertSendsSampleNotification(t *testing.T) {
	f := newMonitorFixture(t, settings.DefaultSettings(), 50*gB)
	f.monitor.SetLanguage("es")
	if err := f.monitor.TestAlert(context.Background()); err != nil {
		t.Fatal(err)
	}
	if f.notifier.count() != 1 {
		t.Fatal("want one notification")
	}
	n := f.notifier.sent[0]
	if n.title != "Poco espacio en disco" || n.message != "Esta es una alerta de prueba. Tienes 50 GB libres." {
		t.Fatalf("test alert = %+v", n)
	}
	f.notifier.err = errors.New("osascript failed")
	if err := f.monitor.TestAlert(context.Background()); err == nil {
		t.Fatal("want the notifier error")
	}
}

func TestRunChecksAtStartupAndOnEachTick(t *testing.T) {
	f := newMonitorFixture(t, settings.DefaultSettings(), 3*gB)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { f.monitor.Run(ctx); close(done) }()
	<-f.clock.created
	<-f.clock.created
	if f.notifier.count() != 1 {
		t.Fatalf("startup check sent %d notifications, want 1", f.notifier.count())
	}
	f.disk.set(40 * gB)
	f.clock.tick(time.Minute)
	f.clock.tick(time.Minute) // the second send returns only after the first tick was handled
	if v := f.presenter.last(); v.Warning || v.Title != "40 GB" {
		t.Fatalf("refresh tick view = %+v", v)
	}
	f.clock.tick(5 * time.Minute) // a check above threshold + 2 GB re-arms the alarm
	f.clock.tick(time.Minute)
	f.disk.set(4 * gB)
	f.clock.tick(5 * time.Minute)
	f.clock.tick(time.Minute)
	if f.notifier.count() != 2 {
		t.Fatalf("after re-arming and a new crossing: %d notifications, want 2", f.notifier.count())
	}
	cancel()
	<-done
}

type fakeSampler struct {
	mu    sync.Mutex
	calls [][2]int64
}

func (s *fakeSampler) ObserveFree(total, free int64) {
	s.mu.Lock()
	s.calls = append(s.calls, [2]int64{total, free})
	s.mu.Unlock()
}

func TestCheckFeedsTheFreeSpaceSampler(t *testing.T) {
	f := newMonitorFixture(t, settings.DefaultSettings(), 42*gB)
	s := &fakeSampler{}
	m := NewMonitorService(MonitorDeps{Disk: f.disk, Store: f.store, Notifier: f.notifier, Presenter: f.presenter, Sampler: s})
	m.Check(context.Background())
	m.Refresh()
	if len(s.calls) != 1 || s.calls[0] != [2]int64{500 * gB, 42 * gB} {
		t.Fatalf("sampler calls = %v", s.calls)
	}
	f.disk.mu.Lock()
	f.disk.err = errors.New("unavailable")
	f.disk.mu.Unlock()
	m.Check(context.Background())
	if len(s.calls) != 1 {
		t.Fatalf("a failed read must not be sampled: calls = %v", s.calls)
	}
}

type fakeScheduler struct {
	ticks   chan struct{}
	mu      sync.Mutex
	changes [][2]autoclean.AutoCleanSettings
}

func (s *fakeScheduler) Tick(context.Context) { s.ticks <- struct{}{} }

func (s *fakeScheduler) SettingsChanged(old, next autoclean.AutoCleanSettings) {
	s.mu.Lock()
	s.changes = append(s.changes, [2]autoclean.AutoCleanSettings{old, next})
	s.mu.Unlock()
}

func TestCheckTicksTheAutomaticCleanupWithoutBlocking(t *testing.T) {
	f := newMonitorFixture(t, settings.DefaultSettings(), 50*gB)
	sched := &fakeScheduler{ticks: make(chan struct{})}
	f.monitor.deps.AutoClean = sched
	f.monitor.Check(context.Background()) // returns although nobody reads the tick yet
	select {
	case <-sched.ticks:
	case <-time.After(2 * time.Second):
		t.Fatal("the automatic cleanup was not ticked")
	}
}

func TestSaveSettingsTellsTheAutomaticCleanupWhatChanged(t *testing.T) {
	f := newMonitorFixture(t, settings.DefaultSettings(), 50*gB)
	sched := &fakeScheduler{ticks: make(chan struct{}, 4)}
	f.monitor.deps.AutoClean = sched
	next := settings.DefaultSettings()
	next.AutoClean.Enabled = true
	next.AutoClean.Sources = []string{"docker_prune", "user_logs"}
	saved, err := f.monitor.SaveSettings(context.Background(), next)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.AutoClean.Sources) != 1 || saved.AutoClean.Sources[0] != "user_logs" {
		t.Fatalf("saved sources = %v", saved.AutoClean.Sources)
	}
	sched.mu.Lock()
	defer sched.mu.Unlock()
	if len(sched.changes) != 1 || sched.changes[0][0].Enabled || !sched.changes[0][1].Enabled {
		t.Fatalf("changes = %+v", sched.changes)
	}
}

func TestLanguageReportsTheCurrentLanguage(t *testing.T) {
	f := newMonitorFixture(t, settings.DefaultSettings(), 50*gB)
	if f.monitor.Language() != "en" {
		t.Fatal("default language")
	}
	f.monitor.SetLanguage("es")
	if f.monitor.Language() != "es" {
		t.Fatal("language not updated")
	}
}
