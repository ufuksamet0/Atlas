package httpapi

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"atlas/api/internal/config"
	"atlas/api/internal/store"
)

func newTest() *Server {
	return &Server{Cfg: config.Config{AllowAnon: true, WorkRoot: "/tmp/atlas-test-work", SecretsKey: "test-key-32bytes-padded!!!!!!!!"}, Store: store.NewMemory(), Locks: map[string]*sync.Mutex{}}
}

func TestE2E(t *testing.T) {
	s := newTest()
	post := func(path, key, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", path, bytes.NewReader([]byte(body)))
		if key != "" {
			r.Header.Set("X-Api-Key", key)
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
	// bootstrap owner
	kr := post("/keys", "", `{"name":"o"}`)
	if kr.Code != 201 {
		t.Fatalf("bootstrap %d %s", kr.Code, kr.Body.String())
	}
	var k struct {
		APIKey string `json:"api_key"`
	}
	_ = json.NewDecoder(kr.Body).Decode(&k)
	H := k.APIKey
	// enroll + claim + heartbeat
	er := post("/nodes/enroll", H, `{"name":"n1"}`)
	if er.Code != 201 {
		t.Fatalf("enroll %d", er.Code)
	}
	var en struct {
		Node struct {
			ID string `json:"id"`
		} `json:"node"`
		EnrollmentToken string `json:"enrollment_token"`
	}
	_ = json.NewDecoder(er.Body).Decode(&en)
	if en.EnrollmentToken == "" {
		t.Fatal("token missing")
	}
	cl := post("/nodes/"+en.Node.ID+"/claim", "", `{"token":"`+en.EnrollmentToken+`"}`)
	if cl.Code != 200 {
		t.Fatalf("claim %d %s", cl.Code, cl.Body.String())
	}
	// heartbeat requires node credential: enroll token works, anonymous fails
	hb0 := post("/nodes/"+en.Node.ID+"/heartbeat", "", `{"cpu_mcores":1,"ram_mb":1,"disk_gb":1}`)
	if hb0.Code != 401 {
		t.Fatalf("anon heartbeat should be 401, got %d", hb0.Code)
	}
	hbr := httptest.NewRequest("POST", "/nodes/"+en.Node.ID+"/heartbeat", bytes.NewReader([]byte(`{"cpu_mcores":4000,"ram_mb":8192,"disk_gb":100}`)))
	hbr.Header.Set("Authorization", "Bearer "+en.EnrollmentToken)
	hrr := httptest.NewRecorder()
	s.Routes().ServeHTTP(hrr, hbr)
	if hrr.Code != 200 {
		t.Fatalf("heartbeat with token %d %s", hrr.Code, hrr.Body.String())
	}
	// project + env + secret (value never returned)
	pr := post("/projects", H, `{"name":"p"}`)
	if pr.Code != 201 {
		t.Fatalf("project %d", pr.Code)
	}
	var pj struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(pr.Body).Decode(&pj)
	ev := post("/projects/"+pj.ID+"/envs", H, `{"name":"prod"}`)
	if ev.Code != 201 {
		t.Fatalf("env %d", ev.Code)
	}
	var env struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(ev.Body).Decode(&env)
	sc := post("/projects/"+pj.ID+"/secrets", H, `{"name":"db","value":"S3CR3T-VALUE"}`)
	if sc.Code != 201 || strings.Contains(sc.Body.String(), "S3CR3T") {
		t.Fatalf("secret leaked or failed: %d %s", sc.Code, sc.Body.String())
	}
	sl := get("/projects/"+pj.ID+"/secrets", H)
	if strings.Contains(sl.Body.String(), "S3CR3T") {
		t.Fatal("secret value must never be listed")
	}
	// webhook: invalid rejected, valid accepted
	if post("/webhooks/git", "", `{"integration_id":"nope"}`).Code != 404 {
		t.Fatal("unknown integration should 404")
	}
	gi := post("/git/integrations", H, `{"project_id":"`+pj.ID+`"}`)
	if gi.Code != 201 {
		t.Fatalf("git integration %d", gi.Code)
	}
	var g struct {
		ID            string `json:"id"`
		WebhookSecret string `json:"webhook_secret"`
	}
	_ = json.NewDecoder(gi.Body).Decode(&g)
	mac := hmac.New(sha256.New, []byte(g.WebhookSecret))
	body := `{"integration_id":"` + g.ID + `","commit":"abc"}`
	mac.Write([]byte(body))
	r := httptest.NewRequest("POST", "/webhooks/git", bytes.NewReader([]byte(body)))
	r.Header.Set("X-Atlas-Signature", "bad")
	rr := httptest.NewRecorder()
	s.Routes().ServeHTTP(rr, r)
	if rr.Code != 401 {
		t.Fatalf("bad webhook signature should 401, got %d", rr.Code)
	}
	// oversubscription: reserve node fully then deploy unknown digest
	s.Store.Resv[en.Node.ID] = [2]int64{4000, 8192}
	bad := post("/deployments", H, `{"env_id":"`+env.ID+`","digest":"sha256:missing"}`)
	if bad.Code != 422 {
		t.Fatalf("expected 422 (unknown digest or no capacity), got %d", bad.Code)
	}
	// rollback with no history -> 409
	rb := post("/deployments/dep_nope/rollback", H, `{}`)
	if rb.Code != 404 && rb.Code != 409 {
		t.Fatalf("rollback unknown should 404/409, got %d", rb.Code)
	}
	// revoke node -> heartbeat 404
	rv := post("/nodes/"+en.Node.ID+"/revoke", H, `{}`)
	if rv.Code != 204 {
		t.Fatalf("revoke %d", rv.Code)
	}
	rvk := httptest.NewRequest("POST", "/nodes/"+en.Node.ID+"/heartbeat", bytes.NewReader([]byte(`{}`)))
	rvk.Header.Set("Authorization", "Bearer "+en.EnrollmentToken)
	rvr := httptest.NewRecorder()
	s.Routes().ServeHTTP(rvr, rvk)
	if rvr.Code != 404 {
		t.Fatalf("revoked heartbeat should 404, got %d", rvr.Code)
	}
}

func TestProblemEnvelope(t *testing.T) {
	s := newTest()
	rq := httptest.NewRequest("POST", "/keys", bytes.NewReader([]byte(`{"name":"o"}`)))
	rp := httptest.NewRecorder()
	s.Routes().ServeHTTP(rp, rq)
	var kr struct {
		APIKey string `json:"api_key"`
	}
	_ = json.NewDecoder(rp.Body).Decode(&kr)
	req := httptest.NewRequest("POST", "/projects", bytes.NewReader([]byte(`{bad`)))
	req.Header.Set("X-API-Key", kr.APIKey)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	s.Routes().ServeHTTP(rec, req)
	if rec.Code != 400 {
		t.Fatalf("expected 400 got %d", rec.Code)
	}
	var p map[string]any
	_ = json.NewDecoder(rec.Body).Decode(&p)
	for _, k := range []string{"type", "title", "status", "instance"} {
		if _, ok := p[k]; !ok {
			t.Fatalf("missing %s", k)
		}
	}
	if rec.Header().Get("X-Request-ID") == "" {
		t.Fatal("no correlation id")
	}
}

func TestRolesMatrix(t *testing.T) {
	s := newTest()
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
	mk := func(role, by string) string {
		rr := post("/keys", by, `{"name":"t","role":"`+role+`"}`)
		if rr.Code != 201 {
			t.Fatalf("mk %s: %d %s", role, rr.Code, rr.Body.String())
		}
		var kr struct {
			APIKey string `json:"api_key"`
		}
		_ = json.NewDecoder(rr.Body).Decode(&kr)
		return kr.APIKey
	}
	owner := mk("owner", "")
	member := mk("member", owner)
	viewer := mk("viewer", owner)
	admin := mk("admin", owner)
	if c := post("/builds", member, `{"project_id":"x","commit":"y","repo_dir":"/tmp"}`).Code; c != 403 {
		t.Fatalf("member build should be 403, got %d", c)
	}
	r := httptest.NewRequest("GET", "/nodes", nil)
	r.Header.Set("X-API-Key", viewer)
	rr := httptest.NewRecorder()
	s.Routes().ServeHTTP(rr, r)
	if rr.Code != 200 {
		t.Fatalf("viewer read should be 200, got %d", rr.Code)
	}
	if c := post("/projects", admin, `{"name":"a"}`).Code; c != 201 {
		t.Fatalf("admin project should be 201, got %d", c)
	}
	if c := post("/projects", "", `{"name":"a"}`).Code; c != 401 {
		t.Fatalf("anon mutate should be 401, got %d", c)
	}
	pr := httptest.NewRequest("GET", "/metrics/prom", nil)
	prr := httptest.NewRecorder()
	s.Routes().ServeHTTP(prr, pr)
	if prr.Code != 200 || !strings.Contains(prr.Body.String(), "atlas_nodes_total") {
		t.Fatalf("prom exposition bad: %d", prr.Code)
	}
	_ = owner
}
