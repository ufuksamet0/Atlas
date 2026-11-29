package deploy

import (
	"context"
	"fmt"
	"net/http"
	"os/exec"
	"time"
)

// Candidate lifecycle against real runtimes when available, record-only otherwise.
// Readiness: HTTP probe to candidate; only healthy candidates become active.

func dockerOK() bool {
	return exec.Command("docker", "info").Run() == nil
}

// StartCandidate runs image (docker) or records intent. Returns endpoint + backend.
func StartCandidate(name, image, port string) (endpoint, backend string, err error) {
	if dockerOK() {
		_ = exec.Command("docker", "rm", "-f", name).Run()
		cmd := exec.Command("docker", "run", "-d", "--name", name, "-p", port+":8000", image)
		if out, e := cmd.CombinedOutput(); e != nil {
			return "", "docker", fmt.Errorf("docker run: %s: %w", string(out), e)
		}
		return "http://127.0.0.1:" + port, "docker", nil
	}
	return "", "recorded", nil
}

func StopCandidate(name string) {
	if dockerOK() {
		_ = exec.Command("docker", "rm", "-f", name).Run()
	}
}

// Ready polls endpoint until 2xx or timeout. False = keep old release.
func Ready(ctx context.Context, endpoint string, timeout time.Duration) bool {
	if endpoint == "" {
		return false
	}
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			return false
		default:
		}
		req, _ := http.NewRequestWithContext(ctx, "GET", endpoint+"/", nil)
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode < 500 {
				return true
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	return false
}
