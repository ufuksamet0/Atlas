package build

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"atlas/api/internal/dockercli"
)

// Result: immutable digest + provenance. Docker when a Dockerfile exists and the
// daemon is reachable; else deterministic sha256(commit | dockerfile-bytes).
type Result struct {
	Digest     string
	Backend    string // docker | deterministic
	Logs       []string
	Provenance map[string]string
}

// Run builds repoDir. On the docker backend the digest is the real image ID,
// which is what `docker run` accepts, and the tag is recorded in provenance.
func Run(workRoot, projectID, commit, repoDir string) Result {
	ts := time.Now().UTC().Format(time.RFC3339)
	df := filepath.Join(repoDir, "Dockerfile")
	dfBytes, _ := os.ReadFile(df)
	if len(dfBytes) > 0 && dockercli.OK() {
		tag := fmt.Sprintf("atlas-local/%s:%s", projectID, shortSHA(commit)[:12])
		out, err := dockercli.Args("build", "-q", "-t", tag, repoDir).CombinedOutput()
		logs := []string{fmt.Sprintf("docker build tag=%s", tag), string(out)}
		if err != nil {
			logs = append(logs, "build failed: "+err.Error())
			return Result{Digest: "", Backend: "docker", Logs: logs,
				Provenance: map[string]string{"commit": commit, "builder": "docker", "at": ts, "ok": "false"}}
		}
		idOut, ierr := dockercli.Args("images", "--no-trunc", "--format", "{{.ID}}", tag).Output()
		imageID := strings.TrimSpace(string(idOut))
		if ierr != nil || !strings.HasPrefix(imageID, "sha256:") {
			logs = append(logs, "image id lookup failed")
			return Result{Digest: "", Backend: "docker", Logs: logs,
				Provenance: map[string]string{"commit": commit, "builder": "docker", "at": ts, "ok": "false"}}
		}
		logs = append(logs, "digest="+imageID)
		return Result{Digest: imageID, Backend: "docker", Logs: logs,
			Provenance: map[string]string{"commit": commit, "builder": "docker", "at": ts, "ok": "true", "tag": tag}}
	}
	if os.Getenv("AI_MODE") == "provider" {
		return Result{Backend: "unavailable", Logs: []string{"A real Docker daemon and Dockerfile are required"}}
	}
	h := sha256.New()
	h.Write([]byte(commit + "\x00" + string(dfBytes)))
	digest := fmt.Sprintf("sha256:%x", h.Sum(nil))
	return Result{Digest: digest, Backend: "deterministic",
		Logs:       []string{"no Dockerfile or no daemon: deterministic digest (not runnable)"},
		Provenance: map[string]string{"commit": commit, "builder": "deterministic", "at": ts, "ok": "false", "runnable": "false"}}
}

func shortSHA(s string) string {
	h := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", h)
}
