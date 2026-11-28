package desktop

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
)

// ErrNotificationsNotAllowed is returned when the user has not allowed
// Desahogo to show notifications in System Settings.
var ErrNotificationsNotAllowed = errors.New("notifications are not allowed for Desahogo")

// NotificationCenter is the native notification API of the running app.
type NotificationCenter interface {
	Initialize(ctx context.Context) error
	Authorized(ctx context.Context) (bool, error)
	RequestAuthorization(ctx context.Context) (bool, error)
	Send(ctx context.Context, id, title, body string) error
}

// NativeNotifier shows notifications as Desahogo itself (UNUserNotificationCenter
// through Wails). Notifications posted with osascript are attributed to Script
// Editor and are silently dropped when Script Editor may not notify, so the
// fallback is only used when native notifications are unavailable.
type NativeNotifier struct {
	center   NotificationCenter
	fallback application.Notifier

	mu      sync.Mutex
	ctx     context.Context
	inited  bool
	initErr error
}

var _ application.Notifier = (*NativeNotifier)(nil)

// NewNativeNotifier builds a notifier; call SetContext once the app started.
func NewNativeNotifier(center NotificationCenter, fallback application.Notifier) *NativeNotifier {
	return &NativeNotifier{center: center, fallback: fallback}
}

// SetContext gives the notifier the Wails app context (from OnStartup).
func (n *NativeNotifier) SetContext(ctx context.Context) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.ctx = ctx
}

// Notify sends a notification, asking for permission the first time.
func (n *NativeNotifier) Notify(ctx context.Context, title, message string) error {
	n.mu.Lock()
	appCtx := n.ctx
	if appCtx != nil && !n.inited {
		n.inited = true
		n.initErr = n.center.Initialize(appCtx)
	}
	initErr := n.initErr
	n.mu.Unlock()

	if appCtx == nil || initErr != nil {
		return n.fallback.Notify(ctx, title, message)
	}
	ok, err := n.center.Authorized(appCtx)
	if err != nil {
		return fmt.Errorf("check notification permission: %w", err)
	}
	if !ok {
		ok, err = n.center.RequestAuthorization(appCtx)
		if err != nil || !ok {
			// Unsigned (ad-hoc) apps are often refused by macOS. Still try the
			// osascript fallback, but tell the caller so the UI can explain how
			// to allow notifications instead of pretending it worked.
			_ = n.fallback.Notify(ctx, title, message)
			if err != nil {
				return fmt.Errorf("%w: %v", ErrNotificationsNotAllowed, err)
			}
			return ErrNotificationsNotAllowed
		}
	}
	id := fmt.Sprintf("desahogo-%d", time.Now().UnixNano())
	return n.center.Send(appCtx, id, title, message)
}

// notificationSettingsURL opens System Settings → Notifications.
const notificationSettingsURL = "x-apple.systempreferences:com.apple.Notifications-Settings.extension"

// OpenNotificationSettings opens the Notifications pane of System Settings so
// the user can allow notifications for Desahogo.
func (a *App) OpenNotificationSettings() error {
	if a.deps.OpenURL == nil {
		return errors.New("opening System Settings is not available")
	}
	return a.deps.OpenURL(notificationSettingsURL)
}

// WailsNotifications implements NotificationCenter with the Wails runtime.
type WailsNotifications struct{}

func (WailsNotifications) Initialize(ctx context.Context) error {
	return runtime.InitializeNotifications(ctx)
}

func (WailsNotifications) Authorized(ctx context.Context) (bool, error) {
	return runtime.CheckNotificationAuthorization(ctx)
}

func (WailsNotifications) RequestAuthorization(ctx context.Context) (bool, error) {
	return runtime.RequestNotificationAuthorization(ctx)
}

func (WailsNotifications) Send(ctx context.Context, id, title, body string) error {
	return runtime.SendNotification(ctx, runtime.NotificationOptions{ID: id, Title: title, Body: body})
}
