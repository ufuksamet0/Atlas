// Package dockercli centralises docker invocation so every caller honours
// DOCKER_BIN (e.g. "colima ssh -- docker") and reports the same diagnostics.
package dockercli

import (
	"os"
	"os/exec"
	"strings"
)

// Bin returns the docker command words: DOCKER_BIN when set, else "docker".
func Bin() []string {
	if v := strings.TrimSpace(os.Getenv("DOCKER_BIN")); v != "" {
		return strings.Fields(v)
	}
	return []string{"docker"}
}

// Args builds an exec.Cmd for `docker <args...>` with the configured binary.
func Args(args ...string) *exec.Cmd {
	b := Bin()
	cmd := exec.Command(b[0], append(append([]string{}, b[1:]...), args...)...)
	cmd.Env = os.Environ()
	return cmd
}

// OK reports whether the daemon answers `docker info`.
func OK() bool {
	if _, err := exec.LookPath(Bin()[0]); err != nil {
		return false
	}
	return Args("info").Run() == nil
}

// Status is a one-line diagnostic used in the startup log.
func Status() string {
	b := Bin()
	if _, err := exec.LookPath(b[0]); err != nil {
		return "unavailable: " + b[0] + " not in PATH"
	}
	if !OK() {
		return "unavailable: " + strings.Join(b, " ") + " info failed"
	}
	return "ok: " + strings.Join(b, " ")
}
