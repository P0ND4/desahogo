package desktop

import (
	"context"
	"errors"
	"testing"

	monitorapp "github.com/P0ND4/desahogo/desahogo_app/internal/application/monitor"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/settings"
)

type fakeLoginItem struct {
	calls []bool
	err   error
}

func (f *fakeLoginItem) SetEnabled(on bool) error {
	f.calls = append(f.calls, on)
	return f.err
}

func newBackgroundFixture(loaded settings.Settings) (*App, *memStore, *fakeLoginItem, *[]string) {
	store := &memStore{loaded: &loaded}
	login := &fakeLoginItem{}
	var steps []string
	monitor := monitorapp.NewMonitorService(monitorapp.MonitorDeps{
		Disk: stubDisk{free: 50 * settings.BytesPerGB}, Notifier: &countingNotifier{}, Presenter: &lastView{}, Store: store,
	})
	app := New(Deps{
		Monitor:        monitor,
		LoginItem:      login,
		SetHideOnClose: func(bool) {},
		Foreground:     func() { steps = append(steps, "foreground") },
		Background:     func() { steps = append(steps, "background") },
		ShowWindow:     func() { steps = append(steps, "show") },
		Emit:           func(string, ...interface{}) {},
	})
	return app, store, login, &steps
}

func TestSaveSettingsRegistersAndUnregistersTheLoginItem(t *testing.T) {
	app, store, login, _ := newBackgroundFixture(settings.DefaultSettings())
	on := settings.DefaultSettings()
	on.OpenAtLogin = true
	if _, err := app.SaveSettings(on); err != nil {
		t.Fatal(err)
	}
	// Saving other changes leaves the login item alone.
	on.ThresholdGB = 30
	if _, err := app.SaveSettings(on); err != nil {
		t.Fatal(err)
	}
	off := on
	off.OpenAtLogin = false
	if _, err := app.SaveSettings(off); err != nil {
		t.Fatal(err)
	}
	if len(login.calls) != 2 || !login.calls[0] || login.calls[1] {
		t.Fatalf("login item calls = %v, want [true false]", login.calls)
	}
	if !store.saved.Equal(off) {
		t.Fatalf("store has %+v", store.saved)
	}
}

func TestSaveSettingsKeepsTheOldSettingsWhenTheLoginItemFails(t *testing.T) {
	app, store, login, _ := newBackgroundFixture(settings.DefaultSettings())
	login.err = errors.New("read-only LaunchAgents")
	on := settings.DefaultSettings()
	on.OpenAtLogin = true
	on.ThresholdGB = 40
	got, err := app.SaveSettings(on)
	if err == nil {
		t.Fatal("want the login item error")
	}
	if !got.Equal(settings.DefaultSettings()) || !store.saved.Equal(settings.Settings{}) {
		t.Fatalf("returned %+v, store %+v; want nothing saved", got, store.saved)
	}
}

func TestStartupRefreshesTheLoginItemPath(t *testing.T) {
	for _, on := range []bool{true, false} {
		s := settings.DefaultSettings()
		s.OpenAtLogin = on
		app, _, login, _ := newBackgroundFixture(s)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		app.Startup(ctx)
		if len(login.calls) != 1 || login.calls[0] != on {
			t.Fatalf("open at login %v: calls = %v", on, login.calls)
		}
	}
}

func TestShowingTheWindowBringsBackTheDockIconFirst(t *testing.T) {
	app, _, _, steps := newBackgroundFixture(settings.DefaultSettings())
	StatusActionHandler(app)(StatusActionOpen)
	if len(*steps) != 2 || (*steps)[0] != "foreground" || (*steps)[1] != "show" {
		t.Fatalf("steps = %v, want [foreground show]", *steps)
	}
}

func TestDomReadyStartsInTheBackgroundOnlyWhenAsked(t *testing.T) {
	app, _, _, steps := newBackgroundFixture(settings.DefaultSettings())
	app.DomReady(context.Background())
	if len(*steps) != 0 {
		t.Fatalf("steps = %v, want none", *steps)
	}
	app.deps.StartInBackground = true
	app.DomReady(context.Background())
	if len(*steps) != 1 || (*steps)[0] != "background" {
		t.Fatalf("steps = %v, want [background]", *steps)
	}
}

func TestStartsInBackground(t *testing.T) {
	visible := settings.DefaultSettings()
	noItem := settings.DefaultSettings()
	noItem.KeepInMenuBar, noItem.ShowInMenuBar = false, false
	cases := []struct {
		args []string
		s    settings.Settings
		want bool
	}{
		{nil, visible, false},
		{[]string{"--background"}, visible, true},
		{[]string{"-psn_0_123", "--background"}, visible, true},
		{[]string{"--backgrounds"}, visible, false},
		{[]string{"background"}, visible, false},
		// Without the menu bar item a hidden start could not be reopened.
		{[]string{"--background"}, noItem, false},
	}
	for _, c := range cases {
		if got := StartsInBackground(c.args, c.s); got != c.want {
			t.Errorf("StartsInBackground(%v, show=%v keep=%v) = %v, want %v",
				c.args, c.s.ShowInMenuBar, c.s.KeepInMenuBar, got, c.want)
		}
	}
}
