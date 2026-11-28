//go:build darwin

package statusitem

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

// desahogoString converts a C string to an NSString, never returning nil:
// stringWithUTF8String: returns nil for NULL or invalid UTF-8, and nil titles
// raise exceptions in AppKit.
static NSString *desahogoString(const char *s) {
	if (s == NULL) {
		return @"";
	}
	NSString *str = [NSString stringWithUTF8String:s];
	return str != nil ? str : @"";
}

static NSMenuItem *desahogoMenuItem(NSString *title, SEL action) {
	NSMenuItem *item = [[NSMenuItem alloc] initWithTitle:(title != nil ? title : @"") action:action keyEquivalent:@""];
	item.target = desahogoStatusTarget;
	return item;
}

// presentStatusItem creates, updates or removes the menu bar item on the main
// thread. Wails already runs the application loop; this only queues work on it.
static void presentStatusItem(int visible, const char *title, int warning, const char *info,
		const char *open, const char *quickClean, const char *scan, const char *quit) {
	@autoreleasepool {
	NSString *titleText = desahogoString(title);
	NSString *infoText = desahogoString(info);
	NSString *openText = desahogoString(open);
	NSString *quickText = desahogoString(quickClean);
	NSString *scanText = desahogoString(scan);
	NSString *quitText = desahogoString(quit);
	dispatch_async(dispatch_get_main_queue(), ^{
	@autoreleasepool {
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
	}
	});
	}
}
*/
import "C"

import (
	"strings"
	"sync"
	"unsafe"

	"github.com/P0ND4/desahogo/desahogo_app/internal/application/monitor"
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

// StatusItem implements monitor.StatusPresenter with an NSStatusItem.
type StatusItem struct{}

var _ monitor.StatusPresenter = StatusItem{}

// Present shows, updates or removes the menu bar item. It does not block.
func (StatusItem) Present(v monitor.StatusView) {
	strs := []string{v.Title, v.Info, v.Open, v.QuickClean, v.Scan, v.Quit}
	cs := make([]*C.char, len(strs))
	for i, s := range strs {
		cs[i] = C.CString(statusText(s))
		defer C.free(unsafe.Pointer(cs[i]))
	}
	C.presentStatusItem(cbool(v.Visible), cs[0], cbool(v.Warning), cs[1], cs[2], cs[3], cs[4], cs[5])
}

// statusText makes a string safe to hand to AppKit: valid UTF-8 (invalid
// bytes become U+FFFD) and no NUL, which would silently cut the C string.
func statusText(s string) string {
	return strings.ReplaceAll(strings.ToValidUTF8(s, "\uFFFD"), "\x00", "")
}

func cbool(b bool) C.int {
	if b {
		return 1
	}
	return 0
}
