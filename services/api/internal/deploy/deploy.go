package deploy

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"atlas/api/internal/dockercli"
)

// Candidate lifecycle against real runtimes when available, record-only otherwise.
// Readiness: HTTP probe to candidate; only healthy candidates become active.

// DockerStatus reports how the docker backend resolves (for diagnostics).
func DockerStatus() string { return dockercli.Status() }

// ImagePresent reports whether ref resolves to an image in the daemon.
func ImagePresent(ref string) bool {
	return dockercli.Args("image", "inspect", ref).Run() == nil
}

// StartCandidate runs image (docker) or records intent. Returns endpoint + backend.
func StartCandidate(name, image, port string) (endpoint, backend string, err error) {
	if !dockercli.OK() {
		return "", "recorded", nil
	}
	if !ImagePresent(image) {
		return "", "docker", fmt.Errorf("image %s not present in daemon — build it with the docker backend first", short(image))
	}
	_ = dockercli.Args("rm", "-f", name).Run()
	out, e := dockercli.Args("run", "-d", "--name", name, "-p", port+":8000", image).CombinedOutput()
	if e != nil {
		return "", "docker", fmt.Errorf("docker run: %s: %w", strings.TrimSpace(string(out)), e)
	}
	host := os.Getenv("DEPLOY_DOCKER_HOST")
	if host == "" {
		host = "127.0.0.1"
	}
	return "http://" + host + ":" + port, "docker", nil
}

func StopCandidate(name string) {
	if dockercli.OK() {
		_ = dockercli.Args("rm", "-f", name).Run()
	}
}

func short(s string) string {
	if len(s) > 19 {
		return s[:19]
	}
	return s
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
		resp, err := (&http.Client{Timeout: 2 * time.Second}).Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return true
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	return false
}
