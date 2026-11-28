//go:build darwin

package filecopy

/*
#include <copyfile.h>
#include <errno.h>
#include <stdlib.h>
#include <sys/acl.h>

// dh_copy_acl copies the extended ACL of src to dst without following symlinks.
static int dh_copy_acl(const char *src, const char *dst) {
	return copyfile(src, dst, NULL, COPYFILE_ACL | COPYFILE_NOFOLLOW) == 0 ? 0 : errno;
}

// dh_acl_text returns the extended ACL of path as text, or NULL with *err set.
// ENOENT means the path has no ACL. The text is freed with acl_free.
static char *dh_acl_text(const char *path, int *err) {
	acl_t acl = acl_get_link_np(path, ACL_TYPE_EXTENDED);
	if (acl == NULL) {
		*err = errno;
		return NULL;
	}
	ssize_t n = 0;
	char *text = acl_to_text(acl, &n);
	*err = text == NULL ? errno : 0;
	acl_free(acl);
	return text;
}

static void dh_acl_free(char *text) { acl_free(text); }
*/
import "C"

import (
	"errors"
	"os"
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

// copyACL copies the extended ACL (Get Info's sharing and permissions entries).
func copyACL(src, dst string) error {
	cs, cd := C.CString(src), C.CString(dst)
	defer C.free(unsafe.Pointer(cs))
	defer C.free(unsafe.Pointer(cd))
	if errno := C.dh_copy_acl(cs, cd); errno != 0 {
		return syscall.Errno(errno)
	}
	return nil
}

// aclText returns the extended ACL of path as text; "" when it has none.
func aclText(path string) (string, error) {
	cp := C.CString(path)
	defer C.free(unsafe.Pointer(cp))
	var errno C.int
	text := C.dh_acl_text(cp, &errno)
	if text == nil {
		if syscall.Errno(errno) == syscall.ENOENT {
			return "", nil
		}
		return "", syscall.Errno(errno)
	}
	defer C.dh_acl_free(text)
	return C.GoString(text), nil
}

// xattrNames lists the extended attributes of path without following symlinks.
func xattrNames(path string) ([]string, error) {
	for {
		n, err := unix.Llistxattr(path, nil)
		if err != nil || n == 0 {
			return nil, unsupportedIsEmpty(err)
		}
		buf := make([]byte, n)
		n, err = unix.Llistxattr(path, buf)
		if errors.Is(err, unix.ERANGE) {
			continue // grew in between
		}
		if err != nil {
			return nil, unsupportedIsEmpty(err)
		}
		var names []string
		start := 0
		for i, b := range buf[:n] {
			if b == 0 {
				if i > start {
					names = append(names, string(buf[start:i]))
				}
				start = i + 1
			}
		}
		return names, nil
	}
}

func unsupportedIsEmpty(err error) error {
	if errors.Is(err, unix.ENOTSUP) {
		return nil
	}
	return err
}

// xattrValue reads one extended attribute without following symlinks.
func xattrValue(path, name string) ([]byte, error) {
	for {
		n, err := unix.Lgetxattr(path, name, nil)
		if err != nil {
			return nil, err
		}
		buf := make([]byte, n)
		if n == 0 {
			return buf, nil
		}
		n, err = unix.Lgetxattr(path, name, buf)
		if errors.Is(err, unix.ERANGE) {
			continue
		}
		if err != nil {
			return nil, err
		}
		return buf[:n], nil
	}
}

// setXattr writes one extended attribute without following symlinks.
func setXattr(path, name string, value []byte) error {
	return unix.Lsetxattr(path, name, value, 0)
}

// flagsOf returns the BSD flags (chflags) of a file.
func flagsOf(info os.FileInfo) uint32 {
	if st, ok := info.Sys().(*syscall.Stat_t); ok {
		return st.Flags
	}
	return 0
}

// setFileFlags sets the BSD flags of a file or folder.
func setFileFlags(path string, flags uint32) error { return unix.Chflags(path, int(flags)) }

// fsTypeOf names the file system holding dir, such as "apfs" or "exfat".
func fsTypeOf(dir string) string {
	var st unix.Statfs_t
	if err := unix.Statfs(dir, &st); err != nil {
		return ""
	}
	return unix.ByteSliceToString(st.Fstypename[:])
}
