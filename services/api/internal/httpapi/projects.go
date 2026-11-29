package httpapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"atlas/api/internal/auth"
	"atlas/api/internal/store"
)

// --- projects / envs / secrets ---

func (s *Server) handleListProjects(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	out := []store.Project{}
	for _, p := range s.Store.Projects {
		out = append(out, p)
	}
	writeJSON(w, 200, map[string]any{"data": out}, c)
}

func (s *Server) handleCreateProject(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	var in struct {
		Name string `json:"name,omitempty"`
		RepoURL string `json:"repo_url,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Name == "" {
		writeProblem(w, c, 400, "Bad Request", "name required")
		return
	}
	p := store.Project{ID: newID("proj"), Name: in.Name, RepoURL: in.RepoURL, CreatedAt: time.Now().UTC()}
	s.Store.Projects[p.ID] = p
	s.Store.Audit("project.create " + p.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, p, c)
}

func (s *Server) handleGetProject(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	p, ok := s.Store.Projects[chi.URLParam(r, "id")]
	if !ok {
		writeProblem(w, c, 404, "Not Found", "project")
		return
	}
	writeJSON(w, 200, p, c)
}

func (s *Server) handleListEnvs(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	pid := chi.URLParam(r, "id")
	type envView struct {
		store.Env
		Endpoint string `json:"endpoint"`
	}
	out := []envView{}
	for _, e := range s.Store.Envs {
		if e.ProjectID == pid {
			rel := s.Store.Releases[e.ID]
			e.Active = rel.Digest
			out = append(out, envView{Env: e, Endpoint: rel.Endpoint})
		}
	}
	writeJSON(w, 200, map[string]any{"data": out}, c)
}

func (s *Server) handleCreateEnv(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	var in struct {
		Name string `json:"name"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	if in.Name == "" {
		writeProblem(w, c, 400, "Bad Request", "name required")
		return
	}
	pid := chi.URLParam(r, "id")
	if _, ok := s.Store.Projects[pid]; !ok {
		writeProblem(w, c, 404, "Not Found", "project")
		return
	}
	e := store.Env{ID: newID("env"), ProjectID: pid, Name: in.Name}
	s.Store.Envs[e.ID] = e
	s.Store.Audit("env.create " + e.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, e, c)
}

func (s *Server) handleListSecrets(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	out := []any{}
	for _, x := range s.Store.Secrets {
		if x.ProjectID == chi.URLParam(r, "id") {
			out = append(out, map[string]any{"id": x.ID, "name": x.Name}) // values never listed
		}
	}
	writeJSON(w, 200, map[string]any{"data": out}, c)
}

func (s *Server) handleCreateSecret(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	var in struct {
		Name string `json:"name,omitempty"`
		Value string `json:"value,omitempty"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10)).Decode(&in); err != nil || in.Name == "" || in.Value == "" {
		writeProblem(w, c, 400, "Bad Request", "name+value required")
		return
	}
	sealed, err := auth.Seal(s.Cfg.SecretsKey, in.Value)
	if err != nil {
		writeProblem(w, c, 500, "Internal", "seal")
		return
	}
	x := store.Secret{ID: newID("sec"), ProjectID: chi.URLParam(r, "id"), Name: in.Name, Sealed: sealed, CreatedAt: time.Now().UTC()}
	s.Store.Secrets[x.ID] = x
	s.Store.Audit("secret.create " + x.ID + " (value never logged)")
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, map[string]any{"id": x.ID, "name": x.Name}, c)
}

// --- git integrations + webhooks ---

func (s *Server) handleCreateGit(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	var in struct {
		ProjectID string `json:"project_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	if _, ok := s.Store.Projects[in.ProjectID]; !ok {
		writeProblem(w, c, 404, "Not Found", "project")
		return
	}
	g := store.GitIntegration{ID: newID("git"), ProjectID: in.ProjectID, Secret: randHex(16)}
	s.Store.Git[g.ID] = g
	s.Store.Audit("git.integration " + g.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, map[string]any{"id": g.ID, "webhook_secret": g.Secret}, c)
}

func (s *Server) handleWebhook(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<20))
	var in struct {
		IntegrationID string `json:"integration_id"`
		Commit        string `json:"commit"`
	}
	_ = json.Unmarshal(body, &in)
	g, ok := s.Store.Git[in.IntegrationID]
	if !ok {
		writeProblem(w, c, 404, "Not Found", "integration")
		return
	}
	sig := r.Header.Get("X-Atlas-Signature")
	mac := hmac.New(sha256.New, []byte(g.Secret))
	mac.Write(body)
	if sig == "" || !hmac.Equal([]byte(sig), []byte(hex.EncodeToString(mac.Sum(nil)))) {
		writeProblem(w, c, 401, "Unauthorized", "invalid webhook signature")
		return
	}
	s.Store.Audit("webhook.accept " + g.ID + " commit=" + in.Commit)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 202, map[string]any{"project_id": g.ProjectID, "commit": in.Commit, "note": "POST /builds to build"}, c)
}
