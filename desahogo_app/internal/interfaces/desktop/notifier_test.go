package desktop

import (
	"context"
	"errors"
	"testing"
)

type fakeCenter struct {
	initErr    error
	authorized bool
	grant      bool
	requested  int
	sent       []string
	sendErr    error
	reqErr     error
}

func (f *fakeCenter) Initialize(context.Context) error { return f.initErr }
func (f *fakeCenter) Authorized(context.Context) (bool, error) {
	return f.authorized, nil
}
func (f *fakeCenter) RequestAuthorization(context.Context) (bool, error) {
	f.requested++
	if f.reqErr != nil {
		return false, f.reqErr
	}
	f.authorized = f.grant
	return f.grant, nil
}
func (f *fakeCenter) Send(_ context.Context, id, title, body string) error {
	if f.sendErr != nil {
		return f.sendErr
	}
	f.sent = append(f.sent, title+"|"+body)
	return nil
}

type fakeFallback struct{ sent int }

func (f *fakeFallback) Notify(context.Context, string, string) error { f.sent++; return nil }

func TestNativeNotifierAsksOnceAndSendsAsDesahogo(t *testing.T) {
	c := &fakeCenter{grant: true}
	fb := &fakeFallback{}
	n := NewNativeNotifier(c, fb)
	n.SetContext(context.Background())
	for i := 0; i < 2; i++ {
		if err := n.Notify(context.Background(), "Low disk space", "9.4 GB left"); err != nil {
			t.Fatalf("Notify: %v", err)
		}
	}
	if c.requested != 1 || len(c.sent) != 2 || fb.sent != 0 {
		t.Fatalf("requested=%d sent=%d fallback=%d", c.requested, len(c.sent), fb.sent)
	}
}

func TestNativeNotifierReportsDeniedPermissionInsteadOfPretending(t *testing.T) {
	c := &fakeCenter{grant: false}
	fb := &fakeFallback{}
	n := NewNativeNotifier(c, fb)
	n.SetContext(context.Background())
	err := n.Notify(context.Background(), "t", "b")
	if !errors.Is(err, ErrNotificationsNotAllowed) {
		t.Fatalf("err = %v, want ErrNotificationsNotAllowed", err)
	}
	if len(c.sent) != 0 {
		t.Fatalf("no native notification may be sent without permission")
	}
	if fb.sent != 1 {
		t.Fatalf("the fallback must still try once, sent = %d", fb.sent)
	}
}

func TestNativeNotifierFallsBackWhenNativeNotificationsAreUnavailable(t *testing.T) {
	c := &fakeCenter{initErr: errors.New("notifications are not available on this system")}
	fb := &fakeFallback{}
	n := NewNativeNotifier(c, fb)
	n.SetContext(context.Background())
	if err := n.Notify(context.Background(), "t", "b"); err != nil {
		t.Fatalf("Notify: %v", err)
	}
	if fb.sent != 1 {
		t.Fatalf("fallback sent = %d, want 1", fb.sent)
	}
}

func TestNativeNotifierWithoutAppContextUsesTheFallback(t *testing.T) {
	c := &fakeCenter{grant: true}
	fb := &fakeFallback{}
	n := NewNativeNotifier(c, fb)
	if err := n.Notify(context.Background(), "t", "b"); err != nil || fb.sent != 1 || len(c.sent) != 0 {
		t.Fatalf("err=%v fallback=%d native=%d", err, fb.sent, len(c.sent))
	}
}

func TestOpenNotificationSettingsOpensTheNotificationsPane(t *testing.T) {
	var opened []string
	a := New(Deps{OpenURL: func(u string) error { opened = append(opened, u); return nil }})
	if err := a.OpenNotificationSettings(); err != nil {
		t.Fatal(err)
	}
	if len(opened) != 1 || opened[0] != notificationSettingsURL {
		t.Fatalf("opened = %v", opened)
	}
}

// Real macOS answer for an ad-hoc signed app: the permission request itself
// fails with "Notifications are not allowed for this application".
func TestNativeNotifierTreatsARefusedPermissionRequestAsNotAllowed(t *testing.T) {
	c := &fakeCenter{reqErr: errors.New("Error: Notifications are not allowed for this application")}
	fb := &fakeFallback{}
	n := NewNativeNotifier(c, fb)
	n.SetContext(context.Background())
	err := n.Notify(context.Background(), "t", "b")
	if !errors.Is(err, ErrNotificationsNotAllowed) {
		t.Fatalf("err = %v, want ErrNotificationsNotAllowed", err)
	}
	if fb.sent != 1 || len(c.sent) != 0 {
		t.Fatalf("fallback=%d native=%d", fb.sent, len(c.sent))
	}
}
