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
*/
import "C"

// EnableNativeFullScreen makes the app windows full-screen capable.
func EnableNativeFullScreen() { C.enableFullScreen() }
