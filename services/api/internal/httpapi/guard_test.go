package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"atlas/api/internal/config"
	"atlas/api/internal/store"
)

func TestGuardrails(t *testing.T) {
	newS := func(rpm int) *Server {
		return &Server{Cfg: config.Config{AllowAnon: true, RateLimitRPM: rpm, WorkRoot: t.TempDir()}, Store: store.NewMemory(), Locks: map[string]*sync.Mutex{}}
	}
	_ = newS
	s := &Server{Cfg: config.Config{AllowAnon: true, RateLimitRPM: 300}, Store: store.NewMemory(), Locks: map[string]*sync.Mutex{}}
	r := httptest.NewRequest("GET", "/healthz", nil)
	w := httptest.NewRecorder()
	s.Routes().ServeHTTP(w, r)
	for _, h := range []string{"X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy", "Content-Security-Policy", "Permissions-Policy", "X-Request-Id", "X-Request-ID"} {
		_ = h
	}
	for _, h := range []string{"X-Content-Type-Options", "X-Frame-Options", "Referrer-Policy", "Content-Security-Policy", "Permissions-Policy"} {
		if w.Header().Get(h) == "" {
			t.Fatalf("missing header %s", h)
		}
	}
	// body cap
	big := bytes.Repeat([]byte("x"), 6<<20)
	rq := httptest.NewRequest("POST", "/projects", bytes.NewReader(big))
	rq.Header.Set("Content-Type", "application/json")
	rq.Header.Set("X-Api-Key", "x")
	rp := httptest.NewRecorder()
	s.Routes().ServeHTTP(rp, rq)
	if rp.Code != 413 {
		t.Fatalf("expected 413, got %d", rp.Code)
	}
	// rate limit trips
	s2 := &Server{Cfg: config.Config{AllowAnon: true, RateLimitRPM: 1}, Store: store.NewMemory(), Locks: map[string]*sync.Mutex{}}
	seen429 := false
	for i := 0; i < 60; i++ {
		r := httptest.NewRequest("GET", "/healthz", nil)
		r.RemoteAddr = "9.9.9.9:1"
		w := httptest.NewRecorder()
		s2.Routes().ServeHTTP(w, r)
		if w.Code == 429 {
			seen429 = true
			if w.Header().Get("Retry-After") == "" {
				t.Fatal("missing Retry-After")
			}
			break
		}
	}
	if !seen429 {
		t.Fatal("expected 429")
	}
}

func TestSecretsNeverLeak(t *testing.T) {
	s := &Server{Cfg: config.Config{AllowAnon: true}, Store: store.NewMemory(), Locks: map[string]*sync.Mutex{}}
	post := func(path, key, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", path, bytes.NewReader([]byte(body)))
		if key != "" {
			r.Header.Set("X-API-Key", key)
		}
		r.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()
		s.Routes().ServeHTTP(rr, r)
		return rr
	}
	get := func(path, key string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		if key != "" {
			r.Header.Set("X-API-Key", key)
		}
		rr := httptest.NewRecorder()
		s.Routes().ServeHTTP(rr, r)
		return rr
	}
	var kr struct {
		APIKey string `json:"api_key"`
	}
	_ = json.NewDecoder(post("/keys", "", `{"name":"o"}`).Body).Decode(&kr)
	const secret = "S3CR3T-VALUE-XYZ"
	pr := post("/projects", kr.APIKey, `{"name":"p"}`)
	var pj struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(pr.Body).Decode(&pj)
	sc := post("/projects/"+pj.ID+"/secrets", kr.APIKey, `{"name":"db","value":"`+secret+`"}`)
	if sc.Code != 201 {
		t.Fatalf("secret create %d", sc.Code)
	}
	if strings.Contains(sc.Body.String(), secret) {
		t.Fatal("secret value echoed in create response")
	}
	ls := get("/projects/"+pj.ID+"/secrets", kr.APIKey)
	if strings.Contains(ls.Body.String(), secret) {
		t.Fatal("secret value leaked in list")
	}
	au := get("/audit", kr.APIKey)
	if strings.Contains(au.Body.String(), secret) {
		t.Fatal("secret value leaked in audit")
	}
}
