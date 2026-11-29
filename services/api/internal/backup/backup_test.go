package backup

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSnapshotRestore(t *testing.T) {
	src := t.TempDir()
	_ = os.WriteFile(filepath.Join(src, "release.txt"), []byte("sha256:abc"), 0o644)
	arc := filepath.Join(t.TempDir(), "b.tgz")
	sum, err := Snapshot(src, arc)
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(t.TempDir(), "restore")
	if err := Restore(arc, sum, dst, src); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dst, ".atlas-restored")); err != nil {
		t.Fatal("marker missing")
	}
}

func TestSameTargetRejected(t *testing.T) {
	src := t.TempDir()
	arc := filepath.Join(t.TempDir(), "b.tgz")
	sum, err := Snapshot(src, arc)
	if err != nil {
		t.Fatal(err)
	}
	if err := Restore(arc, sum, src, src); err == nil {
		t.Fatal("same-target restore must be rejected")
	}
}

func TestChecksumMismatch(t *testing.T) {
	src := t.TempDir()
	arc := filepath.Join(t.TempDir(), "b.tgz")
	if _, err := Snapshot(src, arc); err != nil {
		t.Fatal(err)
	}
	if err := Restore(arc, "sha256:dead", filepath.Join(t.TempDir(), "x"), src); err == nil {
		t.Fatal("tampered checksum must be rejected")
	}
}
