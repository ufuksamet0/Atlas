package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpsAssistValidation(t *testing.T) {
	s := newTest()
	h := s.Routes()
	// bootstrap owner for auth
	kr := httptest.NewRecorder()
	br := httptest.NewRequest("POST", "/keys", strings.NewReader(`{"name":"o"}`))
	h.ServeHTTP(kr, br)
	if kr.Code != 201 {
		t.Fatalf("bootstrap %d", kr.Code)
	}
	var ko struct {
		APIKey string `json:"api_key"`
	}
	if err := json.NewDecoder(strings.NewReader(kr.Body.String())).Decode(&ko); err != nil || ko.APIKey == "" {
		t.Fatalf("no key in %s", kr.Body.String())
	}
	key := ko.APIKey
	do := func(body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/ops/assist", strings.NewReader(body))
		r.Header.Set("X-API-Key", key)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := do(`{}`); w.Code != 422 {
		t.Fatalf("empty prompt should 422, got %d %s", w.Code, w.Body.String())
	}
	long := strings.Repeat("x", 4001)
	if w := do(`{"prompt":"` + long + `"}`); w.Code != 422 {
		t.Fatalf("oversized prompt should 422, got %d", w.Code)
	}
}
