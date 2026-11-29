package build

import (
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// Result: immutable digest + provenance. Docker when a Dockerfile exists and the
// daemon is reachable; else deterministic sha256(commit | dockerfile-bytes).
type Result struct {
	Digest     string
	Backend    string // docker | deterministic
	Logs       []string
	Provenance map[string]string
}

func dockerOK() bool {
	r := exec.Command("docker", "info")
	r.Env = os.Environ()
	return r.Run() == nil
}

func Run(workRoot, projectID, commit, repoDir string) Result {
	ts := time.Now().UTC().Format(time.RFC3339)
	df := filepath.Join(repoDir, "Dockerfile")
	dfBytes, _ := os.ReadFile(df)
	if len(dfBytes) > 0 && dockerOK() {
		tag := fmt.Sprintf("atlas-local/%s:%s", projectID, shortSHA(commit)[:12])
		cmd := exec.Command("docker", "build", "-q", "-t", tag, repoDir)
		out, err := cmd.CombinedOutput()
		logs := []string{fmt.Sprintf("docker build tag=%s", tag), string(out)}
		if err != nil {
			logs = append(logs, "build failed: "+err.Error())
			return Result{Digest: "", Backend: "docker", Logs: logs,
				Provenance: map[string]string{"commit": commit, "builder": "docker", "at": ts, "ok": "false"}}
		}
		iq := exec.Command("docker", "images", "--no-trunc", "--format", "{{.ID}}", tag)
		idOut, _ := iq.Output()
		digest := "sha256:" + shortSHA(string(idOut)+commit)
		logs = append(logs, "digest="+digest)
		return Result{Digest: digest, Backend: "docker", Logs: logs,
			Provenance: map[string]string{"commit": commit, "builder": "docker", "at": ts, "ok": "true", "tag": tag}}
	}
	h := sha256.New()
	h.Write([]byte(commit + "\x00" + string(dfBytes)))
	digest := fmt.Sprintf("sha256:%x", h.Sum(nil))
	return Result{Digest: digest, Backend: "deterministic",
		Logs:       []string{"no Dockerfile or no daemon: deterministic digest"},
		Provenance: map[string]string{"commit": commit, "builder": "deterministic", "at": ts, "ok": "true"}}
}

func shortSHA(s string) string {
	h := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", h)
}
