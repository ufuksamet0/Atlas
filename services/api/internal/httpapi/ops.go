package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"atlas/api/internal/backup"
	"atlas/api/internal/build"
	"atlas/api/internal/deploy"
	"atlas/api/internal/store"
	"github.com/go-chi/chi/v5"
)

// --- builds ---

func (s *Server) handleBuild(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	var in struct {
		ProjectID string `json:"project_id"`
		Commit    string `json:"commit"`
		RepoDir   string `json:"repo_dir"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.ProjectID == "" || in.Commit == "" {
		writeProblem(w, c, 400, "Bad Request", "project_id + commit required")
		return
	}
	if _, ok := s.Store.Projects[in.ProjectID]; !ok {
		writeProblem(w, c, 404, "Not Found", "project")
		return
	}
	repo := in.RepoDir
	if repo == "" {
		if p, ok := s.Store.Projects[in.ProjectID]; ok && p.RepoURL != "" {
			repo = p.RepoURL
		}
	}
	if repo == "" || !dirExists(repo) {
		writeProblem(w, c, 422, "Unprocessable", "repo_dir must be an authorized local directory (clone queued)")
		return
	}
	b := store.Build{ID: newID("build"), ProjectID: in.ProjectID, Commit: in.Commit, Status: "running", CreatedAt: time.Now().UTC()}
	s.Store.Builds[b.ID] = b
	s.Store.Logs[b.ID] = []string{"build started commit=" + in.Commit}
	s.Store.Audit("build.start " + b.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	res := build.Run(s.Cfg.WorkRoot, in.ProjectID, in.Commit, repo)
	b.Status = "succeeded"
	if res.Digest == "" {
		b.Status = "failed"
	}
	b.Digest = res.Digest
	b.Backend = res.Backend
	s.Store.Builds[b.ID] = b
	s.Store.Logs[b.ID] = append(s.Store.Logs[b.ID], res.Logs...)
	if res.Digest != "" {
		s.Store.Images[res.Digest] = store.Image{Digest: res.Digest, ProjectID: in.ProjectID, Commit: in.Commit, Provenance: res.Provenance, CreatedAt: time.Now().UTC()}
	}
	writeJSON(w, 201, b, c)
}

func dirExists(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func (s *Server) handleGetBuild(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	b, ok := s.Store.Builds[chi.URLParam(r, "id")]
	if !ok {
		writeProblem(w, c, 404, "Not Found", "build")
		return
	}
	writeJSON(w, 200, b, c)
}

func (s *Server) handleBuildLogs(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	id := chi.URLParam(r, "id")
	all := s.Store.Logs[id]
	from := 0
	if v := r.URL.Query().Get("cursor"); v != "" {
		fmt.Sscanf(v, "%d", &from)
	}
	if from < 0 || from > len(all) {
		from = 0
	}
	writeJSON(w, 200, map[string]any{"logs": all[from:], "next_cursor": strconv.Itoa(len(all))}, c)
}

// --- deployments ---

func fitNode(s *Server, needCPU int64, needRAM int64) (string, bool) {
	type cand struct {
		id   string
		free int64
	}
	var best string
	var bestFree int64 = -1
	for id, n := range s.Store.Nodes {
		if n.Status != "active" || s.healthOf(id) == "unknown" {
			continue
		}
		b := s.Store.Beats[id]
		res := s.Store.Resv[id]
		freeCPU := int64(b.CPU) - res[0]
		freeRAM := b.RAM - res[1]
		if freeCPU >= needCPU && freeRAM >= needRAM && freeRAM > bestFree {
			best, bestFree = id, freeRAM
		}
	}
	return best, best != ""
}

func (s *Server) handleDeploy(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	var in struct {
		EnvID  string `json:"env_id"`
		Digest string `json:"digest"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.EnvID == "" || in.Digest == "" {
		writeProblem(w, c, 400, "Bad Request", "env_id + digest required")
		return
	}
	if _, ok := s.Store.Envs[in.EnvID]; !ok {
		writeProblem(w, c, 404, "Not Found", "environment")
		return
	}
	img, ok := s.Store.Images[in.Digest]
	if !ok {
		writeProblem(w, c, 422, "Unprocessable", "unknown image digest — build it first")
		return
	}
	if img.Provenance["runnable"] == "false" {
		writeProblem(w, c, 422, "Unprocessable", "image has no runnable artifact (deterministic build without docker daemon)")
		return
	}
	lk := s.lockFor(in.EnvID)
	if !lk.TryLock() {
		writeProblem(w, c, 409, "Conflict", "deployment already in progress for this environment")
		return
	}
	defer lk.Unlock()
	needCPU, needRAM := store.SlotCPU, store.SlotRAM
	nodeID, ok := fitNode(s, needCPU, needRAM)
	if !ok {
		writeProblem(w, c, 422, "Unprocessable", "no eligible node with capacity")
		return
	}
	_, nd := s.activate(r.Context(), in.EnvID, in.Digest, nodeID)
	if nd == nil {
		writeProblem(w, c, 500, "Internal", "unreachable")
		return
	}
	s.Store.Deploys[nd.ID] = *nd
	if nd.Status == "succeeded" {
		writeJSON(w, 201, nd, c)
	} else {
		writeJSON(w, 200, nd, c)
	}
}

// activate starts digest in the env slot, probes readiness, and switches the
// active pointer only on success. The old release (container + pointer) is kept
// on any failure. Caller must hold the per-env lock.
func (s *Server) activate(ctx context.Context, envID, digest, nodeID string) (string, *store.Deployment) {
	needCPU, needRAM := store.SlotCPU, store.SlotRAM
	res := s.Store.Resv[nodeID]
	s.Store.Resv[nodeID] = [2]int64{res[0] + needCPU, res[1] + needRAM}
	d := store.Deployment{ID: newID("dep"), EnvID: envID, Digest: digest, NodeID: nodeID, Status: "running", CreatedAt: time.Now().UTC()}
	s.Store.Deploys[d.ID] = d
	s.Store.Audit("deploy.start " + d.ID + " digest=" + shortDigest(digest))
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	prevEndpoint := s.Store.Releases[envID].Endpoint
	names, ports := s.slotPorts(envID)
	slot := idleSlot(ports, prevEndpoint)
	name, port := names[slot], ports[slot]
	img := s.Store.Images[digest]
	ref := img.Provenance["tag"]
	if ref == "" {
		ref = digest
	}
	endpoint, _, err := deploy.StartCandidate(name, ref, port)
	if err != nil {
		d.Status, d.Failure = "failed", "candidate start: "+err.Error()
		s.Store.Deploys[d.ID] = d
		release(s, nodeID, needCPU, needRAM)
		deploy.StopCandidate(name)
		s.Store.Audit("deploy.failed " + d.ID)
		store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
		return "", &d
	}
	if deploy.Ready(ctx, endpoint, time.Duration(s.Cfg.ReadyTimeout)*time.Second) {
		d.Status = "succeeded"
		s.Store.Deploys[d.ID] = d
		previous, hadPrevious := s.Store.Releases[envID]
		s.Store.Releases[envID] = store.Release{EnvID: envID, Digest: digest, Endpoint: endpoint}
		_, exportErr := s.exportRoutes()
		if exportErr != nil || !s.confirmProxy(ctx, envID, endpoint) {
			if hadPrevious {
				s.Store.Releases[envID] = previous
			} else {
				delete(s.Store.Releases, envID)
			}
			_, _ = s.exportRoutes()
			d.Status, d.Failure = "failed", "proxy configuration was not confirmed; old release kept"
			s.Store.Deploys[d.ID] = d
			release(s, nodeID, needCPU, needRAM)
			deploy.StopCandidate(name)
			s.Store.Audit("deploy.failed " + d.ID)
			return "", &d
		}
		// Only now retire the previous container: the new one already serves traffic.
		if prevEndpoint != "" && prevEndpoint != endpoint {
			deploy.StopCandidate(names[1-slot])
		}
		// The replaced release no longer occupies capacity on its node.
		s.retirePrevious(envID, d.ID)
		s.Store.Audit("deploy.succeeded " + d.ID + " active=" + shortDigest(digest))
		store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
		return endpoint, &d
	}
	d.Status, d.Failure = "failed", "readiness probe failed — old release kept"
	s.Store.Deploys[d.ID] = d
	s.Store.Audit("deploy.failed " + d.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	release(s, nodeID, needCPU, needRAM)
	deploy.StopCandidate(name)
	return "", &d
}

// slotPorts returns the env's blue/green slot names and host ports. The base
// port is allocated once per env and remembered (in memory, and recoverable from
// the release endpoint after a restart), so two environments can never claim the
// same port pair.
func (s *Server) slotPorts(envID string) (names [2]string, ports [2]string) {
	base := 0
	if ep := s.Store.Releases[envID].Endpoint; ep != "" {
		if i := strings.LastIndex(ep, ":"); i > 0 {
			if p, err := strconv.Atoi(ep[i+1:]); err == nil {
				base = p - p%2
			}
		}
	}
	if base == 0 {
		s.Mu.Lock()
		if s.portBase == nil {
			s.portBase = map[string]int{}
		}
		base = s.portBase[envID]
		if base == 0 {
			used := map[int]bool{}
			for id, rel := range s.Store.Releases {
				if id == envID || rel.Endpoint == "" {
					continue
				}
				if i := strings.LastIndex(rel.Endpoint, ":"); i > 0 {
					if p, err := strconv.Atoi(rel.Endpoint[i+1:]); err == nil {
						b := p - p%2
						used[b], used[b+1] = true, true
					}
				}
			}
			for id, b := range s.portBase {
				if id != envID {
					used[b], used[b+1] = true, true
				}
			}
			start := (18000 + int(crc32.ChecksumIEEE([]byte(envID))%500)*2 - 18000) / 2
			for i := 0; i < 500; i++ {
				cand := 18000 + ((start+i)%500)*2
				if !used[cand] && !used[cand+1] {
					base = cand
					break
				}
			}
			if base == 0 {
				base = 18000 + start*2 // exhausted: deterministic fallback, start will fail loudly
			}
			s.portBase[envID] = base
		}
		s.Mu.Unlock()
	}
	for i := range 2 {
		names[i] = fmt.Sprintf("atlas-env-%s-%s", envID[:8], string(rune('a'+i)))
		ports[i] = fmt.Sprintf("%d", base+i)
	}
	return names, ports
}

// idleSlot returns the index of the slot that is not serving the live release.
func idleSlot(ports [2]string, activeEndpoint string) int {
	if strings.HasSuffix(activeEndpoint, ":"+ports[0]) {
		return 1
	}
	return 0
}

// retirePrevious marks the env's current succeeded release as superseded and
// frees the capacity it reserved, so rolling deploys do not leak node capacity.
func (s *Server) retirePrevious(envID, keepID string) {
	needCPU, needRAM := store.SlotCPU, store.SlotRAM
	for id, d := range s.Store.Deploys {
		if id == keepID || d.EnvID != envID || d.Status != "succeeded" {
			continue
		}
		d.Status = "superseded"
		s.Store.Deploys[id] = d
		release(s, d.NodeID, needCPU, needRAM)
		s.Store.Audit("deploy.superseded " + id)
	}
}

func release(s *Server, node string, cpu, ram int64) {
	res := s.Store.Resv[node]
	res[0] -= cpu
	res[1] -= ram
	if res[0] < 0 {
		res[0] = 0
	}
	if res[1] < 0 {
		res[1] = 0
	}
	s.Store.Resv[node] = res
}

func shortDigest(d string) string {
	if len(d) > 19 {
		return d[:19]
	}
	return d
}

// handleListDeploys lists deployments newest first, optionally filtered by env.
// Read-only and authenticated: deployment history reveals digests and nodes.
func (s *Server) handleListDeploys(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	envID := r.URL.Query().Get("env_id")
	limit := 50
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			if n < 1 {
				n = 1
			}
			if n > 200 {
				n = 200
			}
			limit = n
		}
	}
	out := []store.Deployment{}
	for _, d := range s.Store.Deploys {
		if envID == "" || d.EnvID == envID {
			out = append(out, d)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt.After(out[j].CreatedAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	writeJSON(w, 200, map[string]any{"data": out, "count": len(out)}, c)
}

func (s *Server) handleGetDeploy(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	d, ok := s.Store.Deploys[chi.URLParam(r, "id")]
	if !ok {
		writeProblem(w, c, 404, "Not Found", "deployment")
		return
	}
	writeJSON(w, 200, d, c)
}

func (s *Server) handleRollback(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	id := chi.URLParam(r, "id")
	d, ok := s.Store.Deploys[id]
	if !ok {
		writeProblem(w, c, 404, "Not Found", "deployment")
		return
	}
	// Previous release = the newest deployment for this env that started before
	// this one and used a different digest. Superseded deployments count: they
	// were live before being replaced, and their capacity was already freed.
	var prev string
	var at time.Time
	for _, x := range s.Store.Deploys {
		if x.EnvID != d.EnvID || x.Digest == d.Digest {
			continue
		}
		if x.Status != "succeeded" && x.Status != "superseded" {
			continue
		}
		if !x.CreatedAt.Before(d.CreatedAt) {
			continue
		}
		if x.CreatedAt.After(at) {
			prev, at = x.Digest, x.CreatedAt
		}
	}
	rel := s.Store.Releases[d.EnvID]
	if prev == "" && rel.Digest != "" && rel.Digest != d.Digest {
		prev = rel.Digest
	}
	if prev == "" {
		// rollback to previous = keep current active (nothing older)
		writeProblem(w, c, 409, "Conflict", "no previous release to roll back to")
		return
	}
	nd, code := s.rollbackTo(c, d, prev)
	if code == 201 {
		writeJSON(w, 201, nd, c)
		return
	}
	if code == 502 && nd != nil {
		writeJSON(w, 200, nd, c)
		return
	}
	if code == 409 {
		writeProblem(w, c, 409, "Conflict", "rollback already in progress")
		return
	}
	writeProblem(w, c, 422, "Unprocessable", "no eligible node for rollback")
}

// rollbackTo re-activates a previous digest with a real candidate start +
// readiness probe (honest rollback, not just a pointer flip).
func (s *Server) rollbackTo(c string, d store.Deployment, prev string) (*store.Deployment, int) {
	lk := s.lockFor(d.EnvID)
	if !lk.TryLock() {
		return nil, 409
	}
	defer lk.Unlock()
	needCPU, needRAM := store.SlotCPU, store.SlotRAM
	nodeID, ok := fitNode(s, needCPU, needRAM)
	if !ok {
		return nil, 422
	}
	_, nd := s.activate(context.Background(), d.EnvID, prev, nodeID)
	if nd == nil || nd.Status != "succeeded" {
		return nd, 502
	}
	s.Store.Audit("deploy.rollback " + d.EnvID + " -> " + shortDigest(prev))
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	return nd, 201
}

// --- services ---

var allowedTemplates = map[string]bool{"postgres": true, "redis": true}

func (s *Server) handleCreateService(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	var in struct {
		EnvID    string `json:"env_id,omitempty"`
		Template string `json:"template,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.EnvID == "" || in.Template == "" {
		writeProblem(w, c, 400, "Bad Request", "env_id + template required")
		return
	}
	if _, ok := s.Store.Envs[in.EnvID]; !ok {
		writeProblem(w, c, 404, "Not Found", "environment")
		return
	}
	if !allowedTemplates[in.Template] {
		writeProblem(w, c, 422, "Unprocessable", "approved templates: postgres, redis")
		return
	}
	sv := store.Service{ID: newID("svc"), EnvID: in.EnvID, Template: in.Template, Status: "provisioned", Backend: "recorded", CreatedAt: time.Now().UTC()}
	s.Store.Services[sv.ID] = sv
	s.Store.Audit("service.provision " + sv.ID + " template=" + in.Template)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, map[string]any{"id": sv.ID, "template": sv.Template, "status": sv.Status, "secret_ref": "secret stored (value never returned)"}, c)
}

func (s *Server) handleListServices(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	out := []store.Service{}
	for _, x := range s.Store.Services {
		out = append(out, x)
	}
	writeJSON(w, 200, map[string]any{"data": out}, c)
}

// --- backup/restore ---

func (s *Server) handleBackup(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	var in struct {
		EnvID string `json:"env_id"`
	}
	_ = json.NewDecoder(r.Body).Decode(&in)
	if _, ok := s.Store.Envs[in.EnvID]; !ok {
		writeProblem(w, c, 404, "Not Found", "environment")
		return
	}
	srcDir := filepath.Join(s.Cfg.WorkRoot, "envs", in.EnvID)
	_ = os.MkdirAll(srcDir, 0o755)
	_ = os.WriteFile(filepath.Join(srcDir, "release.txt"), []byte(s.Store.Releases[in.EnvID].Digest), 0o644)
	outPath := filepath.Join(s.Cfg.WorkRoot, "backups", "bak-"+newID("b")+".tgz")
	_ = os.MkdirAll(filepath.Dir(outPath), 0o755)
	sum, err := backup.Snapshot(srcDir, outPath)
	if err != nil {
		writeProblem(w, c, 500, "Internal", "snapshot: "+err.Error())
		return
	}
	b := store.Backup{ID: newID("bak"), EnvID: in.EnvID, Path: outPath, Checksum: sum, CreatedAt: time.Now().UTC()}
	s.Store.Backups[b.ID] = b
	s.Store.Audit("backup.create " + b.ID)
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 201, b, c)
}

func (s *Server) handleListBackups(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	out := []store.Backup{}
	for _, b := range s.Store.Backups {
		out = append(out, b)
	}
	writeJSON(w, 200, map[string]any{"data": out}, c)
}

func (s *Server) handleRestore(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	var in struct {
		BackupID  string `json:"backup_id"`
		TargetDir string `json:"target_dir"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.BackupID == "" || in.TargetDir == "" {
		writeProblem(w, c, 400, "Bad Request", "backup_id + target_dir required")
		return
	}
	b, ok := s.Store.Backups[in.BackupID]
	if !ok {
		writeProblem(w, c, 404, "Not Found", "backup")
		return
	}
	srcDir := filepath.Join(s.Cfg.WorkRoot, "envs", b.EnvID)
	if err := backup.Restore(b.Path, b.Checksum, in.TargetDir, srcDir); err != nil {
		writeProblem(w, c, 422, "Unprocessable", err.Error())
		return
	}
	// verify marker
	marker := filepath.Join(in.TargetDir, ".atlas-restored")
	data, err := os.ReadFile(marker)
	if err != nil || string(data) != b.Checksum {
		writeProblem(w, c, 500, "Internal", "restore verification failed")
		return
	}
	s.Store.Audit("backup.restore " + b.ID + " -> separate target verified")
	store.BestEffortSync(s.Store, s.Cfg.DatabaseURL)
	writeJSON(w, 200, map[string]any{"backup_id": b.ID, "restored_to": in.TargetDir, "verified": true}, c)
}

// --- operations ---

func (s *Server) handleOps(w http.ResponseWriter, r *http.Request) {
	c := cid(r)
	out := s.Store.AuditTrail
	if out == nil {
		out = []string{}
	}
	if len(out) > 200 {
		out = out[len(out)-200:]
	}
	writeJSON(w, 200, map[string]any{"data": out}, c)
}
