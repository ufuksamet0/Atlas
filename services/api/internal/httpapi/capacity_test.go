package httpapi

import (
	"sync"
	"testing"

	"atlas/api/internal/config"
	"atlas/api/internal/store"
)

// TestRetirePreviousReleasesCapacity is the regression guard for the rolling
// deploy capacity leak: replacing a release must free the old reservation and
// mark the old deployment superseded, exactly once.
func TestRetirePreviousReleasesCapacity(t *testing.T) {
	s := &Server{Cfg: config.Config{AllowAnon: true}, Store: store.NewMemory(), Locks: map[string]*sync.Mutex{}}
	const node, env = "nd_1", "env_1"
	s.Store.Resv[node] = [2]int64{1000, 1024} // two slots reserved
	s.Store.Deploys["dep_old"] = store.Deployment{ID: "dep_old", EnvID: env, NodeID: node, Status: "succeeded"}
	s.Store.Deploys["dep_new"] = store.Deployment{ID: "dep_new", EnvID: env, NodeID: node, Status: "succeeded"}
	s.Store.Deploys["dep_other"] = store.Deployment{ID: "dep_other", EnvID: "env_2", NodeID: node, Status: "succeeded"}

	s.retirePrevious(env, "dep_new")

	if got := s.Store.Deploys["dep_old"].Status; got != "superseded" {
		t.Fatalf("old deployment status = %q, want superseded", got)
	}
	if got := s.Store.Deploys["dep_new"].Status; got != "succeeded" {
		t.Fatalf("current deployment status = %q, want succeeded", got)
	}
	if got := s.Store.Deploys["dep_other"].Status; got != "succeeded" {
		t.Fatalf("other env deployment status = %q, want succeeded", got)
	}
	res := s.Store.Resv[node]
	if res[0] != 500 || res[1] != 512 {
		t.Fatalf("reserved = %v, want [500 512] after releasing one slot", res)
	}

	// Idempotent: a second pass must not release again (old is superseded).
	s.retirePrevious(env, "dep_new")
	if res := s.Store.Resv[node]; res[0] != 500 || res[1] != 512 {
		t.Fatalf("reserved after second pass = %v, want [500 512]", res)
	}
}
