//go:build darwin

package filecopy

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const tagsAttr = "com.apple.metadata:_kMDItemUserTags"

func xattrWrite(t *testing.T, path, name, value string) {
	t.Helper()
	if out, err := exec.Command("/usr/bin/xattr", "-w", name, value, path).CombinedOutput(); err != nil {
		t.Fatalf("xattr -w %s: %s", name, out)
	}
}

func xattrRead(path, name string) (string, bool) {
	out, err := exec.Command("/usr/bin/xattr", "-p", name, path).Output()
	if err != nil {
		return "", false
	}
	return strings.TrimSuffix(string(out), "\n"), true
}

func aclOf(t *testing.T, path string) string {
	t.Helper()
	out, err := exec.Command("/bin/ls", "-led", path).Output()
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.SplitN(string(out), "\n", 2)
	if len(lines) < 2 {
		return ""
	}
	return strings.TrimSpace(lines[1])
}

// taggedTree builds a folder with Finder tags, a resource fork, Finder info,
// a custom attribute and an ACL.
func taggedTree(t *testing.T) string {
	t.Helper()
	src := filepath.Join(t.TempDir(), "Photos")
	f := filepath.Join(src, "a.jpg")
	write(t, f, bytes.Repeat([]byte("a"), 4096), 0o644)
	xattrWrite(t, f, tagsAttr, "Red")
	xattrWrite(t, f, "com.apple.ResourceFork", strings.Repeat("rsrc", 1000))
	// Finder info is 32 binary bytes: type TEXT, creator ttxt.
	if out, err := exec.Command("/usr/bin/xattr", "-wx", "com.apple.FinderInfo",
		"5445585474747874"+strings.Repeat("00", 24), f).CombinedOutput(); err != nil {
		t.Fatalf("xattr -wx: %s", out)
	}
	xattrWrite(t, f, "org.example.note", "keep me")
	xattrWrite(t, src, tagsAttr, "Blue")
	if out, err := exec.Command("/bin/chmod", "+a", "everyone allow read", f).CombinedOutput(); err != nil {
		t.Fatalf("chmod +a: %s", out)
	}
	return src
}

func TestCopyKeepsExtendedAttributesAndACLs(t *testing.T) {
	src := taggedTree(t)
	dst := filepath.Join(t.TempDir(), "Photos")
	rep, err := Copier{}.Copy(context.Background(), src, dst, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(rep.Warnings) != 0 {
		t.Fatalf("warnings = %+v", rep.Warnings)
	}
	for _, c := range []struct{ path, name string }{
		{"a.jpg", tagsAttr}, {"a.jpg", "com.apple.ResourceFork"}, {"a.jpg", "com.apple.FinderInfo"},
		{"a.jpg", "org.example.note"}, {"", tagsAttr},
	} {
		want, _ := xattrRead(filepath.Join(src, c.path), c.name)
		got, ok := xattrRead(filepath.Join(dst, c.path), c.name)
		if !ok || got != want || want == "" {
			t.Errorf("%s %s not kept: got %d bytes, want %d", c.path, c.name, len(got), len(want))
		}
	}
	if got, want := aclOf(t, filepath.Join(dst, "a.jpg")), aclOf(t, filepath.Join(src, "a.jpg")); got != want || want == "" {
		t.Fatalf("ACL = %q, want %q", got, want)
	}
}

func TestMissingAttributeOnTheCopyFailsAndKeepsTheOriginal(t *testing.T) {
	src := taggedTree(t)
	dst := filepath.Join(t.TempDir(), "Photos")
	c := Copier{afterMeta: func(path string) {
		if filepath.Base(path) == "a.jpg" {
			_ = exec.Command("/usr/bin/xattr", "-d", tagsAttr, path).Run()
		}
	}}
	_, err := c.Copy(context.Background(), src, dst, nil)
	if !errors.Is(err, ErrVerification) || !strings.Contains(err.Error(), tagsAttr) {
		t.Fatalf("err = %v, want ErrVerification naming the attribute", err)
	}
	if _, err := os.Lstat(dst); !os.IsNotExist(err) {
		t.Fatalf("the partial copy was left on the drive: %v", err)
	}
	if v, ok := xattrRead(filepath.Join(src, "a.jpg"), tagsAttr); !ok || v == "" {
		t.Fatal("the original lost its tag")
	}
}

func TestChangedAttributeValueFails(t *testing.T) {
	src := taggedTree(t)
	dst := filepath.Join(t.TempDir(), "Photos")
	c := Copier{afterMeta: func(path string) {
		if filepath.Base(path) == "a.jpg" {
			_ = exec.Command("/usr/bin/xattr", "-w", "com.apple.ResourceFork", "other", path).Run()
		}
	}}
	if _, err := c.Copy(context.Background(), src, dst, nil); !errors.Is(err, ErrVerification) {
		t.Fatalf("err = %v, want ErrVerification", err)
	}
}

func TestSystemAttributesAreNotCompared(t *testing.T) {
	src := taggedTree(t)
	xattrWrite(t, filepath.Join(src, "a.jpg"), "com.apple.quarantine", "0081;00000000;Safari;")
	dst := filepath.Join(t.TempDir(), "Photos")
	c := Copier{afterMeta: func(path string) {
		_ = exec.Command("/usr/bin/xattr", "-d", "com.apple.quarantine", path).Run()
		_ = exec.Command("/usr/bin/xattr", "-d", "com.apple.provenance", path).Run()
	}}
	if _, err := c.Copy(context.Background(), src, dst, nil); err != nil {
		t.Fatal(err)
	}
}

func TestDrivesWithoutNativeAttributesOnlyWarn(t *testing.T) {
	src := taggedTree(t)
	dst := filepath.Join(t.TempDir(), "Photos")
	c := Copier{fsType: func(string) string { return "exfat" }, afterMeta: func(path string) {
		_ = exec.Command("/usr/bin/xattr", "-c", path).Run()
	}}
	rep, err := c.Copy(context.Background(), src, dst, nil)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, w := range rep.Warnings {
		found = found || (strings.Contains(w.Reason, "extended attributes not kept") && strings.Contains(w.Reason, "exfat"))
	}
	if !found {
		t.Fatalf("warnings = %+v", rep.Warnings)
	}
}
