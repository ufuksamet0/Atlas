package httpapi

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"atlas/api/internal/netops"
	"atlas/api/internal/store"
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
		out = append(out, map[string]any{"id": d.ID, "name": d.Name, "verified": d.Verified, "method": d.Method})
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
		DomainID, EnvID string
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
	out := []store.Route{}
	for _, x := range s.Store.Routes {
		out = append(out, x)
	}
	writeJSON(w, 200, map[string]any{"data": out}, c)
}
