package httpapi

import (
	"fmt"
	"strconv"
	"sync"
	"testing"

	"atlas/api/internal/config"
	"atlas/api/internal/store"
)

// TestSlotPortsUnique guards against two environments claiming the same host
// port pair: allocation must hand out distinct bases, stay stable per env, and
// record the pair through the release endpoint.
func TestSlotPortsUnique(t *testing.T) {
	s := &Server{Cfg: config.Config{AllowAnon: true}, Store: store.NewMemory(), Locks: map[string]*sync.Mutex{}}
	seen := map[string]string{}
	first := map[string][2]string{}
	for i := 0; i < 60; i++ {
		env := fmt.Sprintf("env_%04d", i)
		_, ports := s.slotPorts(env)
		first[env] = ports
		for _, p := range ports {
			if prev, ok := seen[p]; ok {
				t.Fatalf("port %s handed to both %s and %s", p, prev, env)
			}
			seen[p] = env
		}
		s.Store.Releases[env] = store.Release{EnvID: env, Digest: "sha256:x", Endpoint: "http://127.0.0.1:" + ports[0]}
	}
	for env, want := range first {
		_, got := s.slotPorts(env)
		if got != want {
			t.Fatalf("%s ports changed: %v -> %v", env, want, got)
		}
		for _, p := range got {
			n, err := strconv.Atoi(p)
			if err != nil || n < 18000 || n > 19000 {
				t.Fatalf("port %q outside the allocated range", p)
			}
		}
	}
}

// TestSlotPortsRecoversFromRelease proves a restarted server reuses the port pair
// recorded in the persisted release endpoint instead of allocating a new one.
func TestSlotPortsRecoversFromRelease(t *testing.T) {
	s := &Server{Cfg: config.Config{AllowAnon: true}, Store: store.NewMemory(), Locks: map[string]*sync.Mutex{}}
	const env = "env_restart"
	s.Store.Releases[env] = store.Release{EnvID: env, Digest: "sha256:x", Endpoint: "http://127.0.0.1:18555"}
	_, ports := s.slotPorts(env)
	if ports[0] != "18554" || ports[1] != "18555" {
		t.Fatalf("ports = %v, want [18554 18555] derived from the live endpoint", ports)
	}
	if got := idleSlot(ports, "http://127.0.0.1:18555"); got != 0 {
		t.Fatalf("idle slot = %d, want 0 (18554 is free)", got)
	}
}
