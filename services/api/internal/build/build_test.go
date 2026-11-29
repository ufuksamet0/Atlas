package build

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDeterministicDigest(t *testing.T) {
	dir := t.TempDir()
	r1 := Run("/tmp", "p", "abc123", dir)
	r2 := Run("/tmp", "p", "abc123", dir)
	if r1.Digest == "" || r1.Digest != r2.Digest {
		t.Fatalf("deterministic digest unstable: %+v %+v", r1, r2)
	}
	r3 := Run("/tmp", "p", "def456", dir)
	if r3.Digest == r1.Digest {
		t.Fatal("different commit must differ")
	}
	_ = os.WriteFile(filepath.Join(dir, "Dockerfile"), []byte("FROM x"), 0o644)
	t.Logf("backend=%s", r1.Backend) // docker if daemon+Dockerfile else deterministic
}
