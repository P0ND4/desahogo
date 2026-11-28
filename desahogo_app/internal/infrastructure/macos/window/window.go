//go:build darwin

package window

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>
#import <objc/runtime.h>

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

// Main-thread state of the background mode.
static BOOL desahogoKeepOnClose = NO;
static IMP desahogoWailsShouldClose = NULL;

// desahogoToBackground hides the app and removes its Dock icon and app
// switcher entry; the menu bar item stays.
static void desahogoToBackground(void) {
	[NSApp hide:nil];
	[NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];
}

// desahogoToForeground brings the Dock icon back.
static void desahogoToForeground(void) {
	if ([NSApp activationPolicy] != NSApplicationActivationPolicyRegular) {
		[NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];
	}
}

// desahogoShowApp shows the window again with its Dock icon.
static void desahogoShowApp(void) {
	desahogoToForeground();
	[NSApp unhide:nil];
	for (NSWindow *window in [NSApp windows]) {
		if ([window canBecomeMainWindow]) {
			[window makeKeyAndOrderFront:nil];
		}
	}
	[NSApp activateIgnoringOtherApps:YES];
}

// Replaces windowShouldClose: of the Wails window delegate: while the app is
// kept in the menu bar, closing hides it without a Dock icon. Otherwise the
// Wails behavior (quit) runs.
static BOOL desahogoWindowShouldClose(id self, SEL cmd, id sender) {
	if (desahogoKeepOnClose) {
		desahogoToBackground();
		return NO;
	}
	if (desahogoWailsShouldClose != NULL) {
		return ((BOOL (*)(id, SEL, id))desahogoWailsShouldClose)(self, cmd, sender);
	}
	return YES;
}

// Added to the Wails app delegate: opening Desahogo again (Finder, Spotlight,
// Dock, `open -a`) while it is hidden shows the window.
static BOOL desahogoShouldHandleReopen(id self, SEL cmd, NSApplication *app, BOOL visible) {
	desahogoShowApp();
	return NO;
}

// installBackgroundMode hooks the window delegate and the app delegate once.
// Runs on the main thread.
static void installBackgroundMode(void) {
	static BOOL windowHooked = NO;
	if (!windowHooked) {
		for (NSWindow *window in [NSApp windows]) {
			id delegate = [window delegate];
			SEL sel = @selector(windowShouldClose:);
			if (delegate == nil || ![delegate respondsToSelector:sel]) {
				continue;
			}
			Method m = class_getInstanceMethod([delegate class], sel);
			if (m == NULL) {
				continue;
			}
			desahogoWailsShouldClose = method_setImplementation(m, (IMP)desahogoWindowShouldClose);
			windowHooked = YES;
			break;
		}
	}
	static dispatch_once_t once;
	dispatch_once(&once, ^{
		id appDelegate = [NSApp delegate];
		SEL reopen = @selector(applicationShouldHandleReopen:hasVisibleWindows:);
		if (appDelegate != nil && ![appDelegate respondsToSelector:reopen]) {
			struct objc_method_description d =
				protocol_getMethodDescription(@protocol(NSApplicationDelegate), reopen, NO, YES);
			class_addMethod([appDelegate class], reopen, (IMP)desahogoShouldHandleReopen, d.types);
		}
		// Unhiding by any other way (⌘-Tab is impossible without a Dock icon,
		// but AppKit may unhide on activation) also brings the Dock icon back.
		[[NSNotificationCenter defaultCenter] addObserverForName:NSApplicationDidUnhideNotification
			object:nil queue:[NSOperationQueue mainQueue] usingBlock:^(NSNotification *note) {
				desahogoToForeground();
			}];
	});
}

// setHideOnClose changes, at runtime, whether closing the window hides the
// app to the menu bar instead of quitting it.
static void setHideOnClose(int hide) {
	dispatch_async(dispatch_get_main_queue(), ^{
		installBackgroundMode();
		desahogoKeepOnClose = hide != 0;
		for (NSWindow *window in [NSApp windows]) {
			id delegate = [window delegate];
			if ([delegate respondsToSelector:@selector(setHideOnClose:)]) {
				[(id<DesahogoHideOnClose>)delegate setHideOnClose:hide != 0];
			}
		}
	});
}

static void moveToBackground(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		installBackgroundMode();
		desahogoToBackground();
	});
}

static void moveToForeground(void) {
	dispatch_async(dispatch_get_main_queue(), ^{
		desahogoToForeground();
	});
}
*/
import "C"

// EnableNativeFullScreen makes the app windows full-screen capable.
func EnableNativeFullScreen() { C.enableFullScreen() }

// SetHideOnClose makes closing the window hide the app to the menu bar,
// without a Dock icon (true), or quit it (false).
func SetHideOnClose(hide bool) {
	v := 0
	if hide {
		v = 1
	}
	C.setHideOnClose(C.int(v))
}

// MoveToBackground hides the app and its Dock icon; the menu bar item stays.
func MoveToBackground() { C.moveToBackground() }

// MoveToForeground brings the Dock icon back before the window is shown. It
// is queued on the main thread ahead of the Wails show calls that follow it.
func MoveToForeground() { C.moveToForeground() }
