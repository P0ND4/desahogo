package desktop

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/clean"
	monitorapp "github.com/P0ND4/desahogo/desahogo_app/internal/application/monitor"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/settings"
)

type memStore struct {
	saved  settings.Settings
	loaded *settings.Settings
}

func (m *memStore) Load() (settings.Settings, error) {
	if m.loaded != nil {
		return *m.loaded, nil
	}
	return settings.DefaultSettings(), nil
}
func (m *memStore) Save(s settings.Settings) error { m.saved = s; return nil }

type stubDisk struct{ free int64 }

func (d stubDisk) Usage(string) (int64, int64, error) { return 500 * settings.BytesPerGB, d.free, nil }

type countingNotifier struct {
	mu  sync.Mutex
	n   int
	err error
}

func (c *countingNotifier) Notify(context.Context, string, string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
	return c.err
}

type lastView struct {
	mu sync.Mutex
	v  monitorapp.StatusView
	n  int
}

func (l *lastView) Present(v monitorapp.StatusView) {
	l.mu.Lock()
	l.v = v
	l.n++
	l.mu.Unlock()
}

type settingsFixture struct {
	app      *App
	store    *memStore
	notifier *countingNotifier
	view     *lastView
	hide     []bool
	events   []string
	shown    int
	quit     int
}

func newSettingsFixture() *settingsFixture {
	f := &settingsFixture{store: &memStore{}, notifier: &countingNotifier{}, view: &lastView{}}
	monitor := monitorapp.NewMonitorService(monitorapp.MonitorDeps{
		Disk: stubDisk{free: 50 * settings.BytesPerGB}, Notifier: f.notifier, Presenter: f.view, Store: f.store,
	})
	f.app = New(Deps{
		Monitor:        monitor,
		SetHideOnClose: func(h bool) { f.hide = append(f.hide, h) },
		Emit:           func(name string, _ ...interface{}) { f.events = append(f.events, name) },
		ShowWindow:     func() { f.shown++ },
		Quit:           func() { f.quit++ },
	})
	return f
}

func TestGetAndSaveSettings(t *testing.T) {
	f := newSettingsFixture()
	got, err := f.app.GetSettings()
	if err != nil || !got.Equal(settings.DefaultSettings()) {
		t.Fatalf("GetSettings = %+v, %v", got, err)
	}
	saved, err := f.app.SaveSettings(settings.Settings{ThresholdGB: 0, AlertsEnabled: true, KeepInMenuBar: true})
	if err != nil {
		t.Fatal(err)
	}
	if saved.ThresholdGB != 1 || !f.store.saved.Equal(saved) {
		t.Fatalf("saved %+v, store has %+v", saved, f.store.saved)
	}
	if len(f.hide) != 1 || !f.hide[0] {
		t.Fatalf("hide on close = %v, want [true]", f.hide)
	}
}

func TestSettingsWithoutMonitorFail(t *testing.T) {
	a := New(Deps{})
	if _, err := a.GetSettings(); !errors.Is(err, ErrSettingsDisabled) {
		t.Fatalf("GetSettings err = %v", err)
	}
	if _, err := a.SaveSettings(settings.DefaultSettings()); !errors.Is(err, ErrSettingsDisabled) {
		t.Fatalf("SaveSettings err = %v", err)
	}
	if err := a.TestAlert(); !errors.Is(err, ErrSettingsDisabled) {
		t.Fatalf("TestAlert err = %v", err)
	}
}

func TestTestAlertSendsOneNotification(t *testing.T) {
	f := newSettingsFixture()
	if err := f.app.TestAlert(); err != nil || f.notifier.n != 1 {
		t.Fatalf("TestAlert err=%v sent=%d", err, f.notifier.n)
	}
}

func TestStatusActions(t *testing.T) {
	f := newSettingsFixture()
	handle := StatusActionHandler(f.app)
	handle(StatusActionOpen)
	if f.shown != 1 || len(f.events) != 0 {
		t.Fatalf("open: shown=%d events=%v", f.shown, f.events)
	}
	handle(StatusActionQuickClean)
	handle(StatusActionScan)
	if f.shown != 3 || len(f.events) != 2 || f.events[0] != EventTrayQuickClean || f.events[1] != EventTrayScan {
		t.Fatalf("shown=%d events=%v", f.shown, f.events)
	}
	handle(StatusActionQuit)
	if f.quit != 1 {
		t.Fatalf("quit = %d", f.quit)
	}
	handle("rm -rf")
	if f.shown != 3 || f.quit != 1 || len(f.events) != 2 {
		t.Fatal("unknown actions must do nothing")
	}
}

func TestSetLanguageLocalizesTheStatusItem(t *testing.T) {
	f := newSettingsFixture()
	f.app.SetLanguage("es")
	if f.view.v.Open != "Abrir Desahogo" {
		t.Fatalf("status view = %+v", f.view.v)
	}
}

func TestEmptyTrashRefreshesTheStatusItem(t *testing.T) {
	f := newSettingsFixture()
	f.app.deps.Clean = clean.NewQuickCleanService("/nonexistent-home", noopBin{}, nil)
	before := f.view.n
	_ = f.app.EmptyTrash()
	if f.view.n != before+1 {
		t.Fatalf("presented %d times after emptying the Trash, want %d", f.view.n, before+1)
	}
}

type noopBin struct{}

func (noopBin) Trash(string) error { return nil }
func (noopBin) Empty() error       { return nil }
