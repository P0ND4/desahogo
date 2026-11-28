//go:build darwin

package system

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestClonesReportsSharedBlocks(t *testing.T) {
	dir := t.TempDir()
	orig := filepath.Join(dir, "orig.bin")
	data := make([]byte, 2<<20)
	for i := range data {
		data[i] = byte(i % 251)
	}
	if err := os.WriteFile(orig, data, 0o644); err != nil {
		t.Fatal(err)
	}
	copyPath := filepath.Join(dir, "copy.bin")
	if err := os.WriteFile(copyPath, data, 0o644); err != nil {
		t.Fatal(err)
	}

	private, ok := Clones{}.PrivateSize(copyPath)
	if !ok {
		t.Skip("private size not supported on this volume")
	}
	if private < int64(len(data)) {
		t.Fatalf("a plain copy shares blocks: private = %d", private)
	}

	clone := filepath.Join(dir, "clone.bin")
	if out, err := exec.Command("/bin/cp", "-c", orig, clone).CombinedOutput(); err != nil {
		t.Skipf("cp -c unavailable: %v %s", err, out)
	}
	private, ok = Clones{}.PrivateSize(clone)
	if !ok || private >= int64(len(data)) {
		t.Fatalf("clone private size = %d ok=%v, want less than %d", private, ok, len(data))
	}
	if _, ok := (Clones{}).PrivateSize(filepath.Join(dir, "missing")); ok {
		t.Fatal("missing file reported a size")
	}
}
