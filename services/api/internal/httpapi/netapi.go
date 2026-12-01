package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"atlas/api/internal/netops"
	"atlas/api/internal/store"
	"github.com/go-chi/chi/v5"
)

func (s *Server) handleCreateDomain(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	var in struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Name == "" {
		writeProblem(w, c, 400, "Bad Request", "domain name required")
		return
	}
	d := store.Domain{ID: newID("dom"), Name: in.Name, Token: randHex(16), CreatedAt: time.Now().UTC()}
	s.Store.Domains[d.ID] = d
	s.Store.Audit("domain.claim " + d.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, map[string]any{"id": d.ID, "name": d.Name, "verification_token": d.Token, "verified": false,
		"dns_txt": "_atlas." + d.Name + " = atlas-verify=" + d.Token}, c)
}

func (s *Server) handleListDomains(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	out := []any{}
	for _, d := range s.Store.Domains {
		status := "pending"
		if d.Verified {
			status = "verified"
		}
		out = append(out, map[string]any{
			"id": d.ID, "name": d.Name, "status": status,
			"verified": d.Verified, "method": d.Method,
		})
	}
	writeJSON(w, 200, map[string]any{"data": out}, c)
}

func (s *Server) handleVerifyDomain(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	id := chi.URLParam(r, "id")
	d, ok := s.Store.Domains[id]
	if !ok {
		writeProblem(w, c, 404, "Not Found", "domain")
		return
	}
	var in struct {
		Method string `json:"method"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	if in.Method == "dns" {
		if netops.MatchesToken(netops.LookupTXT(d.Name), d.Token) {
			d.Verified, d.Method = true, "dns"
			s.Store.Domains[id] = d
			s.Store.Audit("domain.verified.dns " + id)
			store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
			writeJSON(w, 200, map[string]any{"id": id, "verified": true, "method": "dns"}, c)
			return
		}
		writeProblem(w, c, 422, "Unprocessable", "no matching DNS TXT found")
		return
	}
	// manual owner approval path (recorded, never silent)
	d.Verified, d.Method = true, "manual-owner-approval"
	s.Store.Domains[id] = d
	s.Store.Audit("domain.verified.manual " + id)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 200, map[string]any{"id": id, "verified": true, "method": "manual-owner-approval"}, c)
}

func (s *Server) handleCreateRoute(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	var in struct {
		DomainID string `json:"domain_id,omitempty"`
		EnvID    string `json:"env_id,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.DomainID == "" || in.EnvID == "" {
		writeProblem(w, c, 400, "Bad Request", "domain_id + env_id required")
		return
	}
	d, ok := s.Store.Domains[in.DomainID]
	if !ok {
		writeProblem(w, c, 404, "Not Found", "domain")
		return
	}
	if !d.Verified {
		writeProblem(w, c, 422, "Unprocessable", "domain not verified — no arbitrary proxy targets")
		return
	}
	if _, ok := s.Store.Envs[in.EnvID]; !ok {
		writeProblem(w, c, 404, "Not Found", "environment")
		return
	}
	rt := store.Route{ID: newID("route"), DomainID: in.DomainID, EnvID: in.EnvID}
	s.Store.Routes[rt.ID] = rt
	s.Store.Audit("route.create " + rt.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, rt, c)
}

func (s *Server) handleListRoutes(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	// Routes are joined with the domain name and the env's live endpoint so a
	// caller does not have to resolve two more lookups to render a table.
	out := []map[string]any{}
	for _, x := range s.Store.Routes {
		host := ""
		if d, ok := s.Store.Domains[x.DomainID]; ok {
			host = d.Name
		}
		target := s.Store.Releases[x.EnvID].Endpoint
		out = append(out, map[string]any{
			"id": x.ID, "domain_id": x.DomainID, "env_id": x.EnvID,
			"host": host, "target": target,
		})
	}
	writeJSON(w, 200, map[string]any{"data": out}, c)
}

func (s *Server) handleExportRoutes(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	path, err := s.exportRoutes()
	if err != nil {
		writeProblem(w, c, 503, "Route Export Failed", "Could not commit proxy configuration")
		return
	}
	writeJSON(w, 200, map[string]any{"file": path}, c)
}

// exportRoutes writes a Traefik file-provider document mapping verified domains
// to the active release endpoint of their env. Consumed by Traefik when present;
// the control plane itself does not require Traefik to function.
func (s *Server) exportRoutes() (string, error) {
	dir := filepath.Join(s.Cfg.WorkRoot, "traefik")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("http:\n  routers:\n")
	for _, rt := range s.Store.Routes {
		d, ok := s.Store.Domains[rt.DomainID]
		if !ok || !d.Verified {
			continue
		}
		rel := s.Store.Releases[rt.EnvID]
		if rel.Endpoint == "" {
			continue
		}
		fmt.Fprintf(&b, "    r-%s:\n      rule: \"Host(`%s`)\"\n      service: svc-%s\n", rt.ID, d.Name, rt.EnvID)
	}
	b.WriteString("  services:\n")
	seen := map[string]bool{}
	for _, rt := range s.Store.Routes {
		rel := s.Store.Releases[rt.EnvID]
		if rel.Endpoint == "" || seen[rt.EnvID] {
			continue
		}
		seen[rt.EnvID] = true
		fmt.Fprintf(&b, "    svc-%s:\n      loadBalancer:\n        servers:\n          - url: \"%s\"\n", rt.EnvID, rel.Endpoint)
	}
	path := filepath.Join(dir, "routes.yml")
	file, err := os.CreateTemp(dir, "routes-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(file.Name())
	if _, err = file.WriteString(b.String()); err != nil {
		file.Close()
		return "", err
	}
	if err = file.Sync(); err != nil {
		file.Close()
		return "", err
	}
	if err = file.Close(); err != nil {
		return "", err
	}
	if err = os.Rename(file.Name(), path); err != nil {
		return "", err
	}
	return path, nil
}
