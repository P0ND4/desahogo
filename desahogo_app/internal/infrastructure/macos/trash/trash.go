//go:build darwin

// Package macos contains adapters for macOS system services.
package trash

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation
#import <Foundation/Foundation.h>
#include <stdlib.h>

// trashItem moves a path to the Trash with the same API Finder uses.
// Returns NULL on success or a malloc'ed error message.
static char* trashItem(const char* path) {
	@autoreleasepool {
		NSURL *url = [NSURL fileURLWithPath:[NSString stringWithUTF8String:path]];
		NSError *error = nil;
		BOOL ok = [[NSFileManager defaultManager] trashItemAtURL:url resultingItemURL:nil error:&error];
		if (ok) {
			return NULL;
		}
		return strdup([[error localizedDescription] UTF8String]);
	}
}
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unsafe"

	"github.com/P0ND4/desahogo/desahogo_app/internal/infrastructure/macos/syscmd"
)

// TrashBin implements application.TrashBin with native macOS APIs.
type TrashBin struct{}

// Trash moves a file or folder to the user's Trash. It never deletes.
func (TrashBin) Trash(path string) error {
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	if msg := C.trashItem(cpath); msg != nil {
		defer C.free(unsafe.Pointer(msg))
		return errors.New(C.GoString(msg))
	}
	return nil
}

// Empty asks Finder to empty the Trash. macOS shows an Automation permission
// prompt the first time.
func (TrashBin) Empty() error {
	out, err := syscmd.Command(context.Background(), "osascript", "-e", `tell application "Finder" to empty trash`).CombinedOutput()
	if err != nil {
		return fmt.Errorf("empty trash: %s", strings.TrimSpace(string(out)))
	}
	return nil
}
