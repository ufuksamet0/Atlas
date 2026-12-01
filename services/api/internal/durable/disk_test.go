package durable

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestRestartPreservesHiddenCredentialAndRejectsCorruptState(t *testing.T) {
	type Key struct {
		Hash    string `json:"-"`
		Revoked bool
	}
	type State struct {
		Keys   map[string]Key
		Nested map[string]any
	}
	state := State{Keys: map[string]Key{}, Nested: map[string]any{"count": float64(2)}}
	path := filepath.Join(t.TempDir(), "state.gob")
	disk, err := Open(path, Fields("state", &state))
	if err != nil {
		t.Fatal(err)
	}
	handler := disk.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		state.Keys["id"] = Key{"secret-hash", true}
		w.WriteHeader(201)
	}))
	res := httptest.NewRecorder()
	handler.ServeHTTP(res, httptest.NewRequest("POST", "/keys", nil))
	if res.Code != 201 {
		t.Fatalf("commit failed %d %s", res.Code, res.Body.String())
	}
	next := State{}
	if _, err = Open(path, Fields("state", &next)); err != nil {
		t.Fatal(err)
	}
	if next.Keys["id"].Hash != "secret-hash" || !next.Keys["id"].Revoked {
		t.Fatal("credential lost on restart")
	}
	if err = os.WriteFile(path, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Open(path, Fields("state", &next)); err == nil {
		t.Fatal("corrupt state must stop startup")
	}
}
func TestFailedCommitDoesNotAcknowledgeOrKeepMutation(t *testing.T) {
	value := 0
	dir := t.TempDir()
	path := filepath.Join(dir, "state.gob")
	disk, err := Open(path, map[string]any{"value": &value})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	h := disk.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { value = 1; w.Write([]byte("success")) }))
	out := httptest.NewRecorder()
	h.ServeHTTP(out, httptest.NewRequest("POST", "/", nil))
	if out.Code != 503 || value != 0 {
		t.Fatalf("uncommitted success: code=%d value=%d", out.Code, value)
	}
}
