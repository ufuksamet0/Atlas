package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"atlas/api/internal/config"
	"atlas/api/internal/store"
)

// TestRollbackFindsSupersededRelease guards the interaction between capacity
// retirement and rollback: a replaced release is marked superseded, and rollback
// must still treat it as the previous release of that environment. With no
// eligible node the handler answers 422; a failed lookup would answer 409.
func TestRollbackFindsSupersededRelease(t *testing.T) {
	s := &Server{Cfg: config.Config{AllowAnon: true}, Store: store.NewMemory(), Locks: map[string]*sync.Mutex{}}
	const env = "env_1"
	base := time.Now().UTC().Add(-time.Hour)
	s.Store.Deploys["dep_v1"] = store.Deployment{ID: "dep_v1", EnvID: env, Digest: "sha256:v1", Status: "superseded", CreatedAt: base}
	s.Store.Deploys["dep_v2"] = store.Deployment{ID: "dep_v2", EnvID: env, Digest: "sha256:v2", Status: "succeeded", CreatedAt: base.Add(time.Minute)}
	s.Store.Releases[env] = store.Release{EnvID: env, Digest: "sha256:v2"}

	kr := httptest.NewRecorder()
	kq := httptest.NewRequest("POST", "/keys", bytes.NewReader([]byte(`{"name":"owner"}`)))
	kq.Header.Set("Content-Type", "application/json")
	s.Routes().ServeHTTP(kr, kq)
	if kr.Code != 201 && kr.Code != 200 {
		t.Fatalf("bootstrap key: %d %s", kr.Code, kr.Body.String())
	}
	var kb struct {
		APIKey string `json:"api_key"`
	}
	if err := json.NewDecoder(kr.Body).Decode(&kb); err != nil || kb.APIKey == "" {
		t.Fatalf("decode key: %v %s", err, kr.Body.String())
	}
	key := kb.APIKey

	rr := httptest.NewRecorder()
	req := httptest.NewRequest("POST", "/deployments/dep_v2/rollback", nil)
	req.Header.Set("X-API-Key", key)
	s.Routes().ServeHTTP(rr, req)
	if rr.Code == 409 {
		t.Fatalf("rollback did not find the superseded release: %s", rr.Body.String())
	}
	if rr.Code != 422 {
		t.Fatalf("code = %d, want 422 (no eligible node): %s", rr.Code, rr.Body.String())
	}
}
