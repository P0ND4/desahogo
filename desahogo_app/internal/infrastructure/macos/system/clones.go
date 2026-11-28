//go:build darwin

package system

/*
#include <stdint.h>
#include <stdlib.h>
#include <string.h>
#include <sys/attr.h>
#include <unistd.h>

struct privateSizeBuf {
	uint32_t length;
	attribute_set_t returned;
	off_t privateSize;
} __attribute__((aligned(4), packed));

// privateSize asks APFS how many bytes of a file are not shared with clones.
// Returns 0 on success, -1 when unknown (error or attribute unsupported).
static int privateSize(const char *path, long long *out) {
	struct attrlist al;
	memset(&al, 0, sizeof(al));
	al.bitmapcount = ATTR_BIT_MAP_COUNT;
	al.commonattr = ATTR_CMN_RETURNED_ATTRS;
	al.forkattr = ATTR_CMNEXT_PRIVATESIZE;
	struct privateSizeBuf buf;
	memset(&buf, 0, sizeof(buf));
	if (getattrlist(path, &al, &buf, sizeof(buf), FSOPT_ATTR_CMN_EXTENDED | FSOPT_NOFOLLOW) != 0) {
		return -1;
	}
	if ((buf.returned.forkattr & ATTR_CMNEXT_PRIVATESIZE) == 0) {
		return -1;
	}
	*out = (long long)buf.privateSize;
	return 0;
}
*/
import "C"

import "unsafe"

// Clones implements application.CloneInspector with getattrlist(2). APFS
// clones (for example, made by Finder's Duplicate or `cp -c`) share blocks, so
// moving one of them to the Trash frees only its private size.
type Clones struct{}

// PrivateSize returns the bytes used only by this file.
func (Clones) PrivateSize(path string) (int64, bool) {
	cpath := C.CString(path)
	defer C.free(unsafe.Pointer(cpath))
	var out C.longlong
	if C.privateSize(cpath, &out) != 0 {
		return 0, false
	}
	return int64(out), true
}
