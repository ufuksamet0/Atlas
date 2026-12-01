package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

// Stub-safety: with an unreachable AI base URL the endpoint must fail fast
// with 503 and never mutate state (no live key needed).
func TestOpsAssistUnavailable(t *testing.T) {
	t.Setenv("AI_BASE_URL", "http://127.0.0.1:9")
	t.Setenv("AI_API_KEY", "test-only")
	t.Setenv("AI_MODEL", "Muse Spark 1.2 Contributor")
	s := newTest()
	kr := httptest.NewRecorder()
	br := httptest.NewRequest("POST", "/keys", strings.NewReader(`{"name":"o"}`))
	s.Routes().ServeHTTP(kr, br)
	if kr.Code != 201 {
		t.Fatalf("bootstrap %d", kr.Code)
	}
	var key struct {
		APIKey string `json:"api_key"`
	}
	_ = json.NewDecoder(kr.Body).Decode(&key)
	r := httptest.NewRequest("POST", "/ops/assist", strings.NewReader(`{"prompt":"summarize capacity"}`))
	r.Header.Set("X-API-Key", key.APIKey)
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	s.Routes().ServeHTTP(w, r)
	if w.Code != 503 {
		t.Fatalf("expected 503, got %d %s", w.Code, w.Body.String()[:120])
	}
}
