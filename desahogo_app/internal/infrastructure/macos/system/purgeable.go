//go:build darwin

package system

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Foundation
#import <Foundation/Foundation.h>
#include <stdlib.h>

// volumeCapacities reads the free space of the volume holding path, with and
// without the purgeable data macOS frees on demand. Returns 0 on success.
static int volumeCapacities(const char* path, long long* important, long long* available) {
	@autoreleasepool {
		NSURL *url = [NSURL fileURLWithPath:[NSString stringWithUTF8String:path]];
		NSError *error = nil;
		NSDictionary *values = [url resourceValuesForKeys:@[NSURLVolumeAvailableCapacityForImportantUsageKey,
		                                                     NSURLVolumeAvailableCapacityKey] error:&error];
		if (values == nil) {
			return 1;
		}
		NSNumber *imp = values[NSURLVolumeAvailableCapacityForImportantUsageKey];
		NSNumber *avail = values[NSURLVolumeAvailableCapacityKey];
		if (imp == nil || avail == nil) {
			return 2;
		}
		*important = [imp longLongValue];
		*available = [avail longLongValue];
		return 0;
	}
}
*/
import "C"

import (
	"fmt"
	"unsafe"
)

// Purgeable implements application.PurgeableSpace with NSURL volume keys:
// purgeable = available for important usage − available. It includes local
// Time Machine snapshots and iCloud caches macOS can drop.
type Purgeable struct{}

// Purgeable returns the purgeable bytes of the volume holding path.
func (Purgeable) Purgeable(path string) (int64, error) {
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	var important, available C.longlong
	if rc := C.volumeCapacities(cpath, &important, &available); rc != 0 {
		return 0, fmt.Errorf("volume capacity unavailable (%d)", int(rc))
	}
	if d := int64(important) - int64(available); d > 0 {
		return d, nil
	}
	return 0, nil
}
