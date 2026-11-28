package monitor

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/ports"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/autoclean"
	"github.com/P0ND4/desahogo/desahogo_app/internal/domain/settings"
)

// Notifier shows a system notification built from fixed texts.
type Notifier interface {
	Notify(ctx context.Context, title, message string) error
}

// StatusView is what the menu bar item shows. Labels are already localized.
type StatusView struct {
	Visible bool
	// Title is the free space shown next to the icon.
	Title string
	// Warning is true while free space is below the alert threshold.
	Warning    bool
	Info       string
	Open       string
	QuickClean string
	Scan       string
	Quit       string
}

// StatusPresenter draws the menu bar item. Present must not block.
type StatusPresenter interface {
	Present(StatusView)
}

// SettingsStore persists the user's settings.
type SettingsStore interface {
	// Load returns the saved settings, or defaults when there are none.
	Load() (settings.Settings, error)
	Save(settings.Settings) error
}

// Ticker delivers ticks until stopped.
type Ticker interface {
	C() <-chan time.Time
	Stop()
}

// NewRealTicker adapts time.Ticker to the Ticker port.
func NewRealTicker(d time.Duration) Ticker { return realTicker{time.NewTicker(d)} }

type realTicker struct{ t *time.Ticker }

func (r realTicker) C() <-chan time.Time { return r.t.C }
func (r realTicker) Stop()               { r.t.Stop() }

// FreeSampler records free space readings over time. ObserveFree must not block long.
type FreeSampler interface {
	ObserveFree(total, free int64)
}

// AutoCleanScheduler runs the automatic cleanup when it is due. Tick may take
// long; the monitor never waits for it.
type AutoCleanScheduler interface {
	Tick(ctx context.Context)
	SettingsChanged(old, next autoclean.AutoCleanSettings)
}

// MonitorDeps groups the collaborators of MonitorService.
type MonitorDeps struct {
	Disk      ports.DiskStats
	Path      string
	Notifier  Notifier
	Presenter StatusPresenter
	Store     SettingsStore
	NewTicker func(time.Duration) Ticker
	// RefreshEvery updates the menu bar; CheckEvery evaluates low-space alerts.
	RefreshEvery time.Duration
	CheckEvery   time.Duration
	// Sampler receives every successful check reading. Optional.
	Sampler FreeSampler
	// AutoClean is ticked on every check and told about settings changes. Optional.
	AutoClean AutoCleanScheduler
}

// MonitorService keeps the menu bar item current and alerts when free space
// drops below the user's threshold.
type MonitorService struct {
	deps MonitorDeps

	mu          sync.Mutex
	settings    settings.Settings
	lang        string
	alarm       settings.LowSpaceAlarm
	total, free int64
	known       bool
}

// NewMonitorService loads the saved settings, falling back to defaults.
func NewMonitorService(d MonitorDeps) *MonitorService {
	if d.Path == "" {
		d.Path = "/"
	}
	if d.NewTicker == nil {
		d.NewTicker = NewRealTicker
	}
	if d.RefreshEvery <= 0 {
		d.RefreshEvery = time.Minute
	}
	if d.CheckEvery <= 0 {
		d.CheckEvery = 5 * time.Minute
	}
	s, err := d.Store.Load()
	if err != nil {
		s = settings.DefaultSettings()
	}
	return &MonitorService{deps: d, settings: s.Normalized(), lang: "en"}
}

// Settings returns the current settings.
func (m *MonitorService) Settings() settings.Settings {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.settings
}

// SaveSettings clamps, persists and applies new settings right away. On a
// store error the previous settings stay in effect.
func (m *MonitorService) SaveSettings(ctx context.Context, s settings.Settings) (settings.Settings, error) {
	s = s.Normalized()
	if err := m.deps.Store.Save(s); err != nil {
		return m.Settings(), err
	}
	m.mu.Lock()
	old := m.settings
	m.settings = s
	m.mu.Unlock()
	if m.deps.AutoClean != nil {
		m.deps.AutoClean.SettingsChanged(old.AutoClean, s.AutoClean)
	}
	m.Check(ctx)
	return s, nil
}

// SetLanguage localizes the menu bar item and future alerts.
func (m *MonitorService) SetLanguage(lang string) {
	m.mu.Lock()
	m.lang = lang
	m.mu.Unlock()
	m.present()
}

// Language is the current UI language.
func (m *MonitorService) Language() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.lang
}

// Refresh reads free space and updates the menu bar item.
func (m *MonitorService) Refresh() {
	m.read()
	m.present()
}

// Check reads free space, alerts on a new crossing below the threshold,
// updates the menu bar item and lets the automatic cleanup run when due.
func (m *MonitorService) Check(ctx context.Context) {
	if m.deps.AutoClean != nil {
		go m.deps.AutoClean.Tick(ctx)
	}
	if total, free, ok := m.read(); ok && m.deps.Sampler != nil {
		m.deps.Sampler.ObserveFree(total, free)
	}
	m.mu.Lock()
	notify := m.known && m.alarm.Observe(m.free, m.settings)
	free, lang := m.free, m.lang
	m.mu.Unlock()
	if notify {
		txt := Texts(lang)
		_ = m.deps.Notifier.Notify(ctx, txt.AlertTitle, fill(txt.AlertBody, free, 0, lang))
	}
	m.present()
}

// TestAlert sends a sample notification so the user can see what alerts look like.
func (m *MonitorService) TestAlert(ctx context.Context) error {
	m.read()
	m.mu.Lock()
	free, lang := m.free, m.lang
	m.mu.Unlock()
	txt := Texts(lang)
	return m.deps.Notifier.Notify(ctx, txt.AlertTitle, fill(txt.TestBody, free, 0, lang))
}

// Run checks at startup, then refreshes and checks on their intervals until ctx ends.
func (m *MonitorService) Run(ctx context.Context) {
	m.Check(ctx)
	refresh := m.deps.NewTicker(m.deps.RefreshEvery)
	defer refresh.Stop()
	check := m.deps.NewTicker(m.deps.CheckEvery)
	defer check.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-refresh.C():
			m.Refresh()
		case <-check.C():
			m.Check(ctx)
		}
	}
}

// read stores the latest disk usage; a failed read keeps the previous values
// and reports false.
func (m *MonitorService) read() (total, free int64, ok bool) {
	total, free, err := m.deps.Disk.Usage(m.deps.Path)
	if err != nil {
		return 0, 0, false
	}
	m.mu.Lock()
	m.total, m.free, m.known = total, free, true
	m.mu.Unlock()
	return total, free, true
}

func (m *MonitorService) present() {
	m.mu.Lock()
	s, lang, total, free, known := m.settings, m.lang, m.total, m.free, m.known
	m.mu.Unlock()
	txt := Texts(lang)
	v := StatusView{
		Visible: s.StatusItemVisible(), Open: txt.Open, QuickClean: txt.QuickClean, Scan: txt.Scan, Quit: txt.Quit,
	}
	if known {
		v.Title = settings.FormatBytes(free, lang)
		v.Info = fill(txt.FreeOf, free, total, lang)
		if settings.IsLowSpace(free, s) {
			v.Warning = true
			v.Title = warningGlyph + " " + v.Title
		}
	}
	m.deps.Presenter.Present(v)
}

// warningGlyph marks the menu bar title while space is low (text presentation).
const warningGlyph = "⚠︎"

// fill replaces {free} and {total} in a fixed template with formatted sizes.
func fill(template string, free, total int64, lang string) string {
	return strings.NewReplacer(
		"{free}", settings.FormatBytes(free, lang),
		"{total}", settings.FormatBytes(total, lang),
	).Replace(template)
}
