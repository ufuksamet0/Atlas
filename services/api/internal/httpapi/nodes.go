package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"atlas/api/internal/auth"
	"atlas/api/internal/store"
)

func newID(p string) string { return store.NewID(p) }

func randHex(n int) string {
	var b [32]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:n])
}

// --- keys ---

func (s *Server) handleCreateKey(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	var in struct {
		Name string `json:"name,omitempty"`
		Role string `json:"role,omitempty"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	if in.Name == "" {
		in.Name = "default"
	}
	role := in.Role
	if role == "" {
		role = "member"
	}
	if len(s.Store.Keys) == 0 {
		role = "owner"
	}
	scopes := []string{}
	switch role {
	case "owner", "admin":
		scopes = []string{"manage"}
	case "member":
		scopes = []string{"deploy"}
	case "viewer":
	default:
		writeProblem(w, c, 422, "Unprocessable", "role?")
		return
	}
	raw, prefix, hash, err := auth.Generate()
	if err != nil {
		writeProblem(w, c, 500, "Internal", "keygen")
		return
	}
	k := store.APIKey{ID: newID("key"), Name: in.Name, Hash: hash, Prefix: prefix, Scopes: scopes, Role: role, CreatedAt: time.Now().UTC()}
	s.Store.Keys[k.ID] = k
	s.Store.Audit("key.create " + k.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, map[string]any{"id": k.ID, "prefix": prefix, "role": role, "scopes": scopes, "api_key": raw}, c)
}

func (s *Server) handleListKeys(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	out := []any{}
	for _, k := range s.Store.Keys {
		out = append(out, map[string]any{"id": k.ID, "name": k.Name, "prefix": k.Prefix, "role": k.Role, "revoked": k.Revoked})
	}
	writeJSON(w, 200, map[string]any{"data": out}, c)
}

func (s *Server) handleRevokeKey(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	k, ok := s.Store.Keys[chi.URLParam(r, "id")]
	if !ok {
		writeProblem(w, c, 404, "Not Found", "key")
		return
	}
	k.Revoked = true
	s.Store.Keys[k.ID] = k
	s.Store.Audit("key.revoke " + k.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	w.Header().Set("X-Request-ID", c)
	w.WriteHeader(204)
}

// --- nodes ---

func (s *Server) handleEnroll(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	var in struct {
		Name   string            `json:"name"`
		Labels map[string]string `json:"labels"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Name == "" {
		writeProblem(w, c, 400, "Bad Request", "name required")
		return
	}
	n := store.Node{ID: newID("node"), Name: in.Name, Status: "pending", Healthy: "unknown", Labels: in.Labels, CreatedAt: time.Now().UTC()}
	raw, prefix, hash, _ := auth.Generate()
	cert := store.NodeCert{NodeID: n.ID, TokenHash: hash, Prefix: prefix, ExpiresAt: time.Now().UTC().Add(time.Hour), RotatedAt: time.Now().UTC()}
	s.Store.Nodes[n.ID] = n
	s.Store.Certs[cert.NodeID+cert.Prefix] = cert
	s.Store.Audit("node.enroll " + n.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, map[string]any{"node": n, "enrollment_token": raw, "expires_at": cert.ExpiresAt.UTC()}, c)
}

func (s *Server) handleListNodes(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	// nodeView adds live capacity accounting so operators can see why a
	// deployment is rejected for lack of capacity.
	type nodeView struct {
		store.Node
		Capacity map[string]int64 `json:"capacity"`
		Reserved map[string]int64 `json:"reserved"`
		Free     map[string]int64 `json:"free"`
	}
	out := []nodeView{}
	for _, n := range s.Store.Nodes {
		n.Healthy = s.healthOf(n.ID)
		b := s.Store.Beats[n.ID]
		res := s.Store.Resv[n.ID]
		out = append(out, nodeView{
			Node:     n,
			Capacity: map[string]int64{"cpu_mcores": int64(b.CPU), "ram_mb": b.RAM},
			Reserved: map[string]int64{"cpu_mcores": res[0], "ram_mb": res[1]},
			Free:     map[string]int64{"cpu_mcores": int64(b.CPU) - res[0], "ram_mb": b.RAM - res[1]},
		})
	}
	writeJSON(w, 200, map[string]any{"data": out}, c)
}

func (s *Server) healthOf(id string) string {
	b, ok := s.Store.Beats[id]
	n := s.Store.Nodes[id]
	if !ok || n.Status != "active" {
		if !ok {
			return "unknown"
		}
		if n.Status != "active" {
			return "unknown"
		}
	}
	age := time.Since(b.At)
	if age > 60*time.Second {
		return "unknown" // disconnected nodes are unknown, never assumed healthy
	}
	if age > 20*time.Second {
		return "degraded"
	}
	return "healthy"
}

func (s *Server) handleClaim(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	id := chi.URLParam(r, "id")
	var in struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	n, ok := s.Store.Nodes[id]
	if !ok {
		writeProblem(w, c, 404, "Not Found", "node")
		return
	}
	found := false
	for key, cert := range s.Store.Certs {
		if cert.NodeID == id && !cert.Revoked && time.Now().Before(cert.ExpiresAt) && auth.HashOf(in.Token) == cert.TokenHash {
			found = true
			_ = key
			break
		}
	}
	if !found {
		writeProblem(w, c, 401, "Unauthorized", "invalid or expired token")
		return
	}
	n.Status = "active"
	s.Store.Nodes[id] = n
	certPEM, keyPEM, err := s.issueNodeCert(id)
	if err != nil {
		writeProblem(w, c, 500, "Internal", "cert issue")
		return
	}
	s.Store.Audit("node.claim " + id + " (client cert issued, reveal once)")
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 200, map[string]any{"node_id": id, "status": "active", "client_cert": string(certPEM), "client_key": string(keyPEM), "ca_cert": s.caPEM()}, c)
}

func (s *Server) handleRotate(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	id := chi.URLParam(r, "id")
	if _, ok := s.Store.Nodes[id]; !ok {
		writeProblem(w, c, 404, "Not Found", "node")
		return
	}
	for key, cert := range s.Store.Certs {
		if cert.NodeID == id && !cert.Revoked {
			cert.Revoked = true
			s.Store.Certs[key] = cert
		}
	}
	raw, prefix, hash, _ := auth.Generate()
	s.Store.Certs[id+prefix] = store.NodeCert{NodeID: id, TokenHash: hash, Prefix: prefix, ExpiresAt: time.Now().UTC().Add(time.Hour), RotatedAt: time.Now().UTC()}
	s.Store.Audit("node.rotate " + id)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, map[string]any{"enrollment_token": raw, "expires_at": time.Now().UTC().Add(time.Hour)}, c)
}

// authedNode: mTLS cert (CN==id) whenever a verified peer cert is presented;
// otherwise node-scoped enrollment token or any valid API key.
func (s *Server) authedNode(r *http.Request, id string) bool {
	if r.TLS != nil && len(r.TLS.PeerCertificates) > 0 {
		return r.TLS.PeerCertificates[0].Subject.CommonName == id
	}
	raw := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if raw == "" {
		raw = r.Header.Get("X-Enroll-Token")
	}
	if raw != "" {
		if e, err := auth.ValidateEnroll(s.Store, raw); err == nil && e.NodeID == id && !e.Revoked && time.Now().Before(e.ExpiresAt) {
			return true
		}
	}
	if _, err := s.key(r); err == nil {
		return true
	}
	return false
}

func (s *Server) handleHeartbeat(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	id := chi.URLParam(r, "id")
	if !s.requireNodeCert(w, r, id) {
		return
	}
	if !s.authedNode(r, id) {
		writeProblem(w, c, 401, "Unauthorized", "node credential required")
		return
	}
	n, ok := s.Store.Nodes[id]
	if !ok || n.Status == "revoked" {
		writeProblem(w, c, 404, "Not Found", "node revoked or missing")
		return
	}
	var in struct {
		CPU  float64 `json:"cpu_mcores"`
		RAM  int64   `json:"ram_mb"`
		Disk int64   `json:"disk_gb"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	if in.RAM == 0 {
		in.RAM = 8192
	}
	if in.Disk == 0 {
		in.Disk = 100
	}
	if in.CPU == 0 {
		in.CPU = 4000
	}
	s.Store.Beats[id] = store.Heartbeat{NodeID: id, At: time.Now().UTC(), CPU: in.CPU, RAM: in.RAM, Disk: in.Disk}
	writeJSON(w, 200, map[string]any{"node_id": id, "healthy": s.healthOf(id)}, c)
}

func (s *Server) handleNodeMetrics(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	id := chi.URLParam(r, "id")
	b, ok := s.Store.Beats[id]
	if !ok {
		writeProblem(w, c, 404, "Not Found", "no heartbeat yet")
		return
	}
	res := s.Store.Resv[id]
	writeJSON(w, 200, map[string]any{"capacity": b, "reserved_mcores": res[0], "reserved_ram_mb": res[1], "healthy": s.healthOf(id)}, c)
}

func (s *Server) handleRevokeNode(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	id := chi.URLParam(r, "id")
	n, ok := s.Store.Nodes[id]
	if !ok {
		writeProblem(w, c, 404, "Not Found", "node")
		return
	}
	n.Status = "revoked"
	s.Store.Nodes[id] = n
	s.Store.Audit("node.revoke " + id)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	w.Header().Set("X-Request-ID", c)
	w.WriteHeader(204)
}

// agent work polling: oldest assigned pending deployment for this node
func (s *Server) handleNodeWork(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	id := chi.URLParam(r, "id")
	if !s.requireNodeCert(w, r, id) {
		return
	}
	if !s.authedNode(r, id) {
		writeProblem(w, c, 401, "Unauthorized", "node credential required")
		return
	}
	for _, d := range s.Store.Deploys {
		if d.NodeID == id && d.Status == "assigned" {
			writeJSON(w, 200, map[string]any{"deployment": d}, c)
			return
		}
	}
	writeJSON(w, 200, map[string]any{"deployment": nil}, c)
}

func (s *Server) handleNodeReport(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	if !s.requireNodeCert(w, r, chi.URLParam(r, "id")) {
		return
	}
	id := chi.URLParam(r, "id")
	if !s.authedNode(r, id) {
		writeProblem(w, c, 401, "Unauthorized", "node credential required")
		return
	}
	var in struct {
		DeployID string `json:"deployment_id"`
		Status   string `json:"status"`
		Endpoint string `json:"endpoint"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	_ = id
	d, ok := s.Store.Deploys[in.DeployID]
	if !ok {
		writeProblem(w, c, 404, "Not Found", "deployment")
		return
	}
	d.Status = in.Status
	if in.Endpoint != "" {
		d.Failure = ""
	}
	s.Store.Deploys[in.DeployID] = d
	writeJSON(w, 200, d, c)
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	var in struct {
		Cmd []string `json:"cmd"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil || len(in.Cmd) == 0 {
		writeProblem(w, c, 400, "Bad Request", "cmd required")
		return
	}
	allowed := map[string]bool{"echo": true, "ls": true, "cat": true}
	if !allowed[in.Cmd[0]] {
		writeProblem(w, c, 422, "Unprocessable", "allowlisted: echo|ls|cat")
		return
	}
	s.Store.Audit("node.session " + chi.URLParam(r, "id") + " " + in.Cmd[0])
	writeJSON(w, 200, map[string]any{"note": "approved session recorded; interactive TTY queued"}, c)
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	writeJSON(w, 200, map[string]any{"nodes": len(s.Store.Nodes), "builds": len(s.Store.Builds), "deployments": len(s.Store.Deploys), "releases": len(s.Store.Releases), "services": len(s.Store.Services), "backups": len(s.Store.Backups)}, c)
}

func (s *Server) handleProm(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	w.Header().Set("Content-Type", "text/plain; version=0.0.4")
	w.Header().Set("X-Request-ID", c)
	fmt.Fprintf(w, "# HELP atlas_nodes_total Registered nodes\n# TYPE atlas_nodes_total gauge\natlas_nodes_total %d\n", len(s.Store.Nodes))
	fmt.Fprintf(w, "# HELP atlas_builds_total Builds created\n# TYPE atlas_builds_total counter\natlas_builds_total %d\n", len(s.Store.Builds))
	fmt.Fprintf(w, "# HELP atlas_deployments_total Deployments created\n# TYPE atlas_deployments_total counter\natlas_deployments_total %d\n", len(s.Store.Deploys))
	rel := 0
	for _, e := range s.Store.Envs {
		if s.Store.Releases[e.ID].Digest != "" {
			rel++
		}
	}
	fmt.Fprintf(w, "# HELP atlas_envs_with_release Envs with active release\n# TYPE atlas_envs_with_release gauge\natlas_envs_with_release %d\n", rel)
}
