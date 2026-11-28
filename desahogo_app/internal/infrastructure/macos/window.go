//go:build darwin

package macos

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

// enableFullScreen lets the green window button enter native full screen,
// which Wails only enables when an app starts in full screen.
static void enableFullScreen(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		for (NSWindow *window in [NSApp windows]) {
			NSWindowCollectionBehavior behavior = [window collectionBehavior];
			behavior |= NSWindowCollectionBehaviorFullScreenPrimary;
			behavior &= ~NSWindowCollectionBehaviorFullScreenAuxiliary;
			[window setCollectionBehavior:behavior];
		}
	});
}

// DesahogoHideOnClose is the setter of the Wails window delegate behind the
// HideWindowOnClose option.
@protocol DesahogoHideOnClose
- (void)setHideOnClose:(bool)hide;
@end

// setHideOnClose changes, at runtime, whether closing the window hides the
// app instead of quitting it.
static void setHideOnClose(int hide) {
	dispatch_async(dispatch_get_main_queue(), ^{
		for (NSWindow *window in [NSApp windows]) {
			id delegate = [window delegate];
			if ([delegate respondsToSelector:@selector(setHideOnClose:)]) {
				[(id<DesahogoHideOnClose>)delegate setHideOnClose:hide != 0];
			}
		}
	});
}
*/
import "C"

// EnableNativeFullScreen makes the app windows full-screen capable.
func EnableNativeFullScreen() { C.enableFullScreen() }

// SetHideOnClose makes closing the window hide the app (true) or quit it (false).
func SetHideOnClose(hide bool) {
	v := 0
	if hide {
		v = 1
	}
	C.setHideOnClose(C.int(v))
}
