package httpapi

import (
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"atlas/api/internal/auth"
	"atlas/api/internal/config"
	"atlas/api/internal/pki"
	"atlas/api/internal/store"
	"github.com/go-chi/chi/v5"
)

type Server struct {
	Cfg      config.Config
	Store    *store.Memory
	Locks    map[string]*sync.Mutex
	Mu       sync.Mutex
	rlMu     sync.Mutex
	rlBk     map[string]*rlBucket
	portBase map[string]int
}

func NewServer(cfg config.Config) *Server {
	os.MkdirAll(cfg.WorkRoot, 0o755)
	return &Server{Cfg: cfg, Store: store.NewMemory(), Locks: map[string]*sync.Mutex{}}
}

var (
	serverCA   []byte
	serverCAK  []byte
	serverCert tls.Certificate
)

func ensurePKI(workRoot string) {
	if workRoot == "" {
		workRoot, _ = os.MkdirTemp("", "atlas-pki")
	}
	ca, kk, err := pki.EnsureCA(workRoot)
	if err != nil {
		return
	}
	serverCA, serverCAK = ca, kk
	sc, err := pki.ServerCert(ca, kk)
	if err != nil {
		return
	}
	serverCert = sc
}

func (s *Server) issueNodeCert(nodeID string) (cert, key []byte, err error) {
	if len(serverCA) == 0 {
		ensurePKI(s.Cfg.WorkRoot)
	}
	if len(serverCA) == 0 {
		// tests without workdir: ephemeral in-memory CA
		ensurePKI("")
	}
	return pki.SignNode(serverCA, serverCAK, nodeID)
}

// EnsurePKI creates/loads the local CA + server cert (idempotent).
func (s *Server) EnsurePKI() {
	ensurePKI(s.Cfg.WorkRoot)
}

// TLSConfig returns the mTLS server config for the agent plane.
func (s *Server) TLSConfig() *tls.Config { return s.tlsConfig() }

func (s *Server) caPEM() string { return string(serverCA) }

func (s *Server) tlsConfig() *tls.Config {
	pool := x509.NewCertPool()
	pool.AppendCertsFromPEM(serverCA)
	return &tls.Config{
		Certificates: []tls.Certificate{serverCert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    pool,
		MinVersion:   tls.VersionTLS12,
	}
}

// requireNodeCert gates the agent plane. With TLS on, agent endpoints are ONLY
// reachable over mTLS with a CN-matching client certificate; the plain HTTP
// listener rejects them (bootstrap/claim stays token-based for enrollment).
func (s *Server) requireNodeCert(w http.ResponseWriter, r *http.Request, id string) bool {
	if r.TLS != nil {
		if len(r.TLS.PeerCertificates) == 0 {
			writeProblem(w, cid(r), 401, "Unauthorized", "client certificate required")
			return false
		}
		if r.TLS.PeerCertificates[0].Subject.CommonName != id {
			writeProblem(w, cid(r), 403, "Forbidden", "certificate identity mismatch")
			return false
		}
		return true
	}
	if s.Cfg.TLSAddr != "" {
		writeProblem(w, cid(r), 401, "Unauthorized", "agent plane requires mTLS (use TLS port with client cert)")
		return false
	}
	return true
}

type rlBucket struct {
	tokens float64
	last   float64
}

func (s *Server) guardrails(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		if r.Method == "POST" || r.Method == "PUT" || r.Method == "PATCH" {
			if r.ContentLength > 5<<20 {
				writeProblem(w, cid(r), 413, "Too Large", "body max 5MB")
				return
			}
		}
		rpm := s.Cfg.RateLimitRPM
		if rpm > 0 {
			id := r.Header.Get("X-API-Key")
			if id == "" {
				id = "ip:" + r.RemoteAddr
			}
			if len(id) > 8 {
				id = id[:8]
			}
			now := float64(time.Now().UnixNano()) / 1e9 / 60.0
			s.rlMu.Lock()
			if s.rlBk == nil {
				s.rlBk = map[string]*rlBucket{}
			}
			b, ok := s.rlBk[id]
			if !ok {
				b = &rlBucket{tokens: 40, last: now}
				s.rlBk[id] = b
			}
			b.tokens += (now - b.last) * float64(rpm)
			if b.tokens > 40 {
				b.tokens = 40
			}
			b.last = now
			if b.tokens < 1 {
				s.rlMu.Unlock()
				w.Header().Set("Retry-After", "1")
				writeProblem(w, cid(r), 429, "Rate Limited", "per-identity rate limit")
				return
			}
			b.tokens--
			s.rlMu.Unlock()
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) lockFor(env string) *sync.Mutex {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	if l, ok := s.Locks[env]; ok {
		return l
	}
	l := &sync.Mutex{}
	s.Locks[env] = l
	return l
}

type Problem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
}

func cid(r *http.Request) string {
	if v := r.Header.Get("X-Request-ID"); v != "" {
		return v
	}
	var b [8]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func writeJSON(w http.ResponseWriter, code int, v any, c string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("X-Request-ID", c)
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeProblem(w http.ResponseWriter, c string, code int, title, detail string) {
	writeJSON(w, code, Problem{Type: "https://atlas.local/problems/" + strings.ReplaceAll(strings.ToLower(title), " ", "-"), Title: title, Status: code, Detail: detail, Instance: c}, c)
}

func (s *Server) key(r *http.Request) (store.APIKey, error) {
	raw := r.Header.Get("X-API-Key")
	if raw == "" {
		raw = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	}
	if s.Cfg.AdminToken != "" && raw == s.Cfg.AdminToken {
		return store.APIKey{ID: "admin", Role: "owner", Scopes: []string{"manage"}}, nil
	}
	return auth.Validate(s.Store, raw)
}

func hasScope(have []string, need []string) bool {
	set := map[string]bool{}
	for _, x := range have {
		set[x] = true
	}
	return set[need[0]]
}

func (s *Server) require(next http.HandlerFunc, scopes ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		c := cid(r)
		if len(s.Store.Keys) == 0 && r.URL.Path == "/keys" && r.Method == "POST" {
			next(w, r)
			return
		}
		k, err := s.key(r)
		if err != nil {
			if s.Cfg.AllowAnon && isPublic(r.URL.Path, r.Method) {
				next(w, r)
				return
			}
			writeProblem(w, c, 401, "Unauthorized", "valid X-API-Key required")
			return
		}
		for _, need := range scopes {
			if !hasScope(k.Scopes, []string{need}) {
				writeProblem(w, c, 403, "Forbidden", "need scope "+need)
				return
			}
		}
		next(w, r)
	}
}

func isPublic(p, m string) bool {
	if p == "/healthz" || p == "/readyz" || p == "/metrics" {
		return true
	}
	if m == "GET" {
		switch p {
		case "/nodes", "/projects", "/domains", "/routes", "/services", "/backups", "/operations":
			return true
		}
	}
	return false
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(s.guardrails)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if s.Cfg.AllowAnon || r.Method == "OPTIONS" || r.URL.Path == "/healthz" || r.URL.Path == "/readyz" || (r.URL.Path == "/keys" && r.Method == "POST") || r.URL.Path == "/webhooks/git" || (strings.HasPrefix(r.URL.Path, "/nodes/") && (strings.HasSuffix(r.URL.Path, "/claim") || strings.HasSuffix(r.URL.Path, "/heartbeat") || strings.HasSuffix(r.URL.Path, "/work") || strings.HasSuffix(r.URL.Path, "/report"))) {
				next.ServeHTTP(w, r)
				return
			}
			s.require(next.ServeHTTP)(w, r)
		})
	})
	// CORS for local demo UI (prod must restrict origins).
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-API-Key, Authorization, X-Request-ID")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			if r.Method == "OPTIONS" {
				w.WriteHeader(204)
				return
			}
			next.ServeHTTP(w, r)
		})
	})
	r.Get("/healthz", func(w http.ResponseWriter, rq *http.Request) {
		writeJSON(w, 200, map[string]string{"status": "ok"}, cid(rq))
	})
	r.Get("/readyz", func(w http.ResponseWriter, rq *http.Request) {
		writeJSON(w, 200, map[string]any{"ready": true, "db": s.Cfg.DatabaseURL != ""}, cid(rq))
	})
	r.Get("/metrics", s.handleMetrics)
	r.Get("/metrics/prom", s.handleProm)

	r.Post("/keys", s.require(s.handleCreateKey, "manage"))
	r.Get("/keys", s.require(s.handleListKeys, "manage"))
	r.Delete("/keys/{id}", s.require(s.handleRevokeKey, "manage"))

	r.Post("/nodes/enroll", s.require(s.handleEnroll, "manage"))
	r.Get("/nodes", s.handleListNodes)
	r.Post("/nodes/{id}/claim", s.handleClaim)
	r.Post("/nodes/{id}/rotate", s.require(s.handleRotate, "manage"))
	r.Post("/nodes/{id}/heartbeat", s.handleHeartbeat)
	r.Get("/nodes/{id}/metrics", s.handleNodeMetrics)
	r.Post("/nodes/{id}/revoke", s.require(s.handleRevokeNode, "manage"))
	r.Get("/nodes/{id}/work", s.handleNodeWork)
	r.Post("/nodes/{id}/report", s.handleNodeReport)
	r.Post("/nodes/{id}/sessions", s.require(s.handleSession, "manage"))

	r.Get("/projects", s.handleListProjects)
	r.Post("/projects", s.require(s.handleCreateProject, "manage"))
	r.Get("/projects/{id}", s.handleGetProject)
	r.Get("/projects/{id}/envs", s.handleListEnvs)
	r.Post("/projects/{id}/envs", s.require(s.handleCreateEnv, "manage"))
	r.Get("/projects/{id}/secrets", s.require(s.handleListSecrets, "manage"))
	r.Post("/projects/{id}/secrets", s.require(s.handleCreateSecret, "manage"))
	r.Post("/git/integrations", s.require(s.handleCreateGit, "manage"))
	r.Post("/webhooks/git", s.handleWebhook)

	r.Post("/builds", s.require(s.handleBuild, "manage"))
	r.Get("/builds/{id}", s.handleGetBuild)
	r.Get("/builds/{id}/logs", s.handleBuildLogs)

	r.Post("/deployments", s.require(s.handleDeploy, "manage"))
	r.Get("/deployments", s.require(s.handleListDeploys, "manage"))
	r.Get("/deployments/{id}", s.handleGetDeploy)
	r.Post("/deployments/{id}/rollback", s.require(s.handleRollback, "manage"))

	r.Post("/domains", s.require(s.handleCreateDomain, "manage"))
	r.Get("/domains", s.handleListDomains)
	r.Post("/domains/{id}/verify", s.require(s.handleVerifyDomain, "manage"))
	r.Post("/routes", s.require(s.handleCreateRoute, "manage"))
	r.Get("/routes", s.handleListRoutes)
	r.Get("/routes/export", s.require(s.handleExportRoutes, "manage"))

	r.Post("/services", s.require(s.handleCreateService, "manage"))
	r.Get("/services", s.handleListServices)

	r.Post("/backups", s.require(s.handleBackup, "manage"))
	r.Get("/backups", s.handleListBackups)
	r.Post("/restores", s.require(s.handleRestore, "manage"))

	r.Get("/operations", s.require(s.handleOps, "manage"))
	r.Post("/ops/assist", s.require(s.handleOpsAssist, "manage"))
	return r
}
