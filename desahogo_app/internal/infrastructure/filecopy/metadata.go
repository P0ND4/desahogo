package filecopy

import (
	"bytes"
	"fmt"
	"slices"
	"strings"
)

// Extended attributes, ACLs and BSD flags are copied after each file's data:
// Finder tags, comments, resource forks, Finder info, custom attributes and
// the Get Info permission entries.
//
// On APFS and HFS+ drives, which store them natively, a copy whose attributes
// or ACL do not match the original fails, so the original is never moved to
// the Trash. On other file systems (exFAT, FAT, NTFS, network shares) macOS
// keeps attributes in hidden AppleDouble "._" files, or cannot keep them at
// all: what does not survive is reported as a warning instead.

// systemAttrs are set by macOS itself on new or downloaded files; they are
// neither copied nor compared.
var systemAttrs = []string{"com.apple.provenance", "com.apple.quarantine", "com.apple.rootless"}

// BSD flags (chflags).
const (
	flagNoDump    = 0x00000001
	flagImmutable = 0x00000002 // Finder's "Locked"
	flagAppend    = 0x00000004
	flagOpaque    = 0x00000008
	flagHidden    = 0x00008000
	// keptFlags are restored on the copy. Locked and append-only are not: the
	// copy must stay removable if the move fails.
	keptFlags = flagNoDump | flagOpaque | flagHidden
)

// nativeMetadata reports whether a file system stores extended attributes
// and ACLs natively.
func nativeMetadata(fsType string) bool { return fsType == "apfs" || fsType == "hfs" }

// copyXattrs copies src's extended attributes to dst. Failures are found by
// verifyMeta.
func copyXattrs(src, dst string) {
	names, _ := xattrNames(src)
	for _, n := range names {
		if slices.Contains(systemAttrs, n) {
			continue
		}
		if v, err := xattrValue(src, n); err == nil {
			_ = setXattr(dst, n, v)
		}
	}
}

// copyMeta copies the extended attributes and the ACL of src to dst and
// verifies them.
func (j *job) copyMeta(src, dst string) error {
	copyXattrs(src, dst)
	_ = copyACL(src, dst)
	if j.afterMeta != nil {
		j.afterMeta(dst)
	}
	return j.verifyMeta(src, dst)
}

// verifyMeta compares the extended attributes (names and values) and the ACL
// of the copy with the original.
func (j *job) verifyMeta(src, dst string) error {
	names, err := xattrNames(src)
	if err != nil {
		return fmt.Errorf("%w: %s: cannot read extended attributes: %v", ErrVerification, src, err)
	}
	var lost []string
	for _, n := range names {
		if slices.Contains(systemAttrs, n) {
			continue
		}
		want, err := xattrValue(src, n)
		if err != nil {
			return fmt.Errorf("%w: %s: cannot read extended attribute %s: %v", ErrVerification, src, n, err)
		}
		got, err := xattrValue(dst, n)
		if err != nil || !bytes.Equal(got, want) {
			lost = append(lost, n)
		}
	}
	srcACL, err := aclText(src)
	if err != nil {
		return fmt.Errorf("%w: %s: cannot read the ACL: %v", ErrVerification, src, err)
	}
	if dstACL, err := aclText(dst); err != nil || dstACL != srcACL {
		lost = append(lost, "ACL")
	}
	if len(lost) == 0 {
		return nil
	}
	if j.strictMeta {
		return fmt.Errorf("%w: %s: extended attributes not kept: %s", ErrVerification, dst, strings.Join(lost, ", "))
	}
	j.warn(src, fmt.Sprintf("extended attributes not kept on this %s drive: %s", j.fsType, strings.Join(lost, ", ")))
	return nil
}

// restoreFlags gives the copy the original's kept BSD flags.
func (j *job) restoreFlags(src, dst string, flags uint32) {
	if flags&(flagImmutable|flagAppend) != 0 {
		j.warn(src, "the locked flag was not kept")
	}
	if keep := flags & keptFlags; keep != 0 {
		if err := setFileFlags(dst, keep); err != nil {
			j.warn(src, "flags not kept: "+err.Error())
		}
	}
}
