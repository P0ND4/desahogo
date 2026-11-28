//go:build darwin

package macos

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>
#include <stdlib.h>

extern void desahogoStatusAction(int action);

// DesahogoStatusTarget forwards menu clicks to Go.
@interface DesahogoStatusTarget : NSObject
@end

@implementation DesahogoStatusTarget
- (void)openApp:(id)sender { desahogoStatusAction(0); }
- (void)quickClean:(id)sender { desahogoStatusAction(1); }
- (void)scanNow:(id)sender { desahogoStatusAction(2); }
- (void)quitApp:(id)sender { desahogoStatusAction(3); }
@end

static NSStatusItem *desahogoStatusItem = nil;
static DesahogoStatusTarget *desahogoStatusTarget = nil;

static NSMenuItem *desahogoMenuItem(NSString *title, SEL action) {
	NSMenuItem *item = [[NSMenuItem alloc] initWithTitle:title action:action keyEquivalent:@""];
	item.target = desahogoStatusTarget;
	return item;
}

// presentStatusItem creates, updates or removes the menu bar item on the main
// thread. Wails already runs the application loop; this only queues work on it.
static void presentStatusItem(int visible, const char *title, int warning, const char *info,
		const char *open, const char *quickClean, const char *scan, const char *quit) {
	NSString *titleText = [NSString stringWithUTF8String:title];
	NSString *infoText = [NSString stringWithUTF8String:info];
	NSString *openText = [NSString stringWithUTF8String:open];
	NSString *quickText = [NSString stringWithUTF8String:quickClean];
	NSString *scanText = [NSString stringWithUTF8String:scan];
	NSString *quitText = [NSString stringWithUTF8String:quit];
	dispatch_async(dispatch_get_main_queue(), ^{
		if (!visible) {
			if (desahogoStatusItem != nil) {
				[[NSStatusBar systemStatusBar] removeStatusItem:desahogoStatusItem];
				desahogoStatusItem = nil;
			}
			return;
		}
		if (desahogoStatusTarget == nil) {
			desahogoStatusTarget = [DesahogoStatusTarget new];
		}
		if (desahogoStatusItem == nil) {
			desahogoStatusItem = [[NSStatusBar systemStatusBar] statusItemWithLength:NSVariableStatusItemLength];
			NSImage *image = nil;
			if (@available(macOS 11.0, *)) {
				image = [NSImage imageWithSystemSymbolName:@"internaldrive" accessibilityDescription:@"Desahogo"];
			}
			if (image != nil) {
				image.template = YES;
				desahogoStatusItem.button.image = image;
				desahogoStatusItem.button.imagePosition = NSImageLeading;
			}
		}
		NSStatusBarButton *button = desahogoStatusItem.button;
		button.title = titleText.length > 0 ? [@" " stringByAppendingString:titleText] : @"";
		button.contentTintColor = warning ? [NSColor systemOrangeColor] : nil;
		button.toolTip = infoText;

		NSMenu *menu = [NSMenu new];
		menu.autoenablesItems = NO;
		if (infoText.length > 0) {
			NSMenuItem *infoItem = [[NSMenuItem alloc] initWithTitle:infoText action:nil keyEquivalent:@""];
			infoItem.enabled = NO;
			[menu addItem:infoItem];
			[menu addItem:[NSMenuItem separatorItem]];
		}
		[menu addItem:desahogoMenuItem(openText, @selector(openApp:))];
		[menu addItem:desahogoMenuItem(quickText, @selector(quickClean:))];
		[menu addItem:desahogoMenuItem(scanText, @selector(scanNow:))];
		[menu addItem:[NSMenuItem separatorItem]];
		[menu addItem:desahogoMenuItem(quitText, @selector(quitApp:))];
		desahogoStatusItem.menu = menu;
	});
}
*/
import "C"

import (
	"sync"
	"unsafe"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application"
)

// Actions of the menu bar item, passed to the handler set with SetStatusActionHandler.
const (
	StatusActionOpen       = "open"
	StatusActionQuickClean = "quickClean"
	StatusActionScan       = "scan"
	StatusActionQuit       = "quit"
)

var statusActionNames = [...]string{StatusActionOpen, StatusActionQuickClean, StatusActionScan, StatusActionQuit}

var (
	statusMu      sync.Mutex
	statusHandler func(action string)
)

// SetStatusActionHandler sets what runs when a menu bar item entry is clicked.
// The handler runs on its own goroutine, never on the main thread.
func SetStatusActionHandler(h func(action string)) {
	statusMu.Lock()
	statusHandler = h
	statusMu.Unlock()
}

func dispatchStatusAction(index int) {
	if index < 0 || index >= len(statusActionNames) {
		return
	}
	statusMu.Lock()
	h := statusHandler
	statusMu.Unlock()
	if h != nil {
		go h(statusActionNames[index])
	}
}

// StatusItem implements application.StatusPresenter with an NSStatusItem.
type StatusItem struct{}

var _ application.StatusPresenter = StatusItem{}

// Present shows, updates or removes the menu bar item. It does not block.
func (StatusItem) Present(v application.StatusView) {
	strs := []string{v.Title, v.Info, v.Open, v.QuickClean, v.Scan, v.Quit}
	cs := make([]*C.char, len(strs))
	for i, s := range strs {
		cs[i] = C.CString(s)
		defer C.free(unsafe.Pointer(cs[i]))
	}
	C.presentStatusItem(cbool(v.Visible), cs[0], cbool(v.Warning), cs[1], cs[2], cs[3], cs[4], cs[5])
}

func cbool(b bool) C.int {
	if b {
		return 1
	}
	return 0
}
