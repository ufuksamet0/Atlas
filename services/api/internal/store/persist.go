package store

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Postgres persistence Phase 3: write-through + load-on-start.

func SyncToPostgres(m *Memory, databaseURL string) error {
	if databaseURL == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	m.mu.Lock()
	nodes := vals(m.Nodes)
	certs := mapVals(m.Certs)
	beats := mapValsB(m.Beats)
	projs := valsP(m.Projects)
	envs := valsE(m.Envs)
	secrets := mapValsS(m.Secrets)
	gits := mapValsG(m.Git)
	builds := valsB(m.Builds)
	logs := map[string][]string{}
	for k, v := range m.Logs {
		logs[k] = append([]string(nil), v...)
	}
	images := mapValsI(m.Images)
	deploys := mapValsD(m.Deploys)
	rels := map[string]Release{}
	for k, v := range m.Releases {
		rels[k] = v
	}
	doms := mapValsDm(m.Domains)
	routes := mapValsR(m.Routes)
	svcs := mapValsSv(m.Services)
	baks := mapValsBk(m.Backups)
	keys := mapValsK(m.Keys)
	m.mu.Unlock()

	for _, n := range nodes {
		lbl, _ := json.Marshal(n.Labels)
		if _, err := pool.Exec(ctx, `INSERT INTO nodes(id,name,status,labels,created_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT (id) DO UPDATE SET status=$3`, n.ID, n.Name, n.Status, string(lbl), n.CreatedAt); err != nil {
			return err
		}
	}
	for _, c := range certs {
		if _, err := pool.Exec(ctx, `INSERT INTO node_certs(node_id,token_hash,prefix,expires_at,revoked,rotated_at) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT (node_id,prefix) DO UPDATE SET revoked=$5`, c.NodeID, c.TokenHash, c.Prefix, c.ExpiresAt, c.Revoked, c.RotatedAt); err != nil {
			log.Printf("sync cert: %v", err)
		}
	}
	for _, b := range beats {
		if _, err := pool.Exec(ctx, `INSERT INTO heartbeats(node_id,at,cpu_mcores,ram_mb,disk_gb) VALUES($1,$2,$3,$4,$5) ON CONFLICT (node_id) DO UPDATE SET at=$2,cpu_mcores=$3,ram_mb=$4,disk_gb=$5`, b.NodeID, b.At, b.CPU, b.RAM, b.Disk); err != nil {
			log.Printf("sync beat: %v", err)
		}
	}
	for _, p := range projs {
		if _, err := pool.Exec(ctx, `INSERT INTO projects(id,name,repo_url,created_at) VALUES($1,$2,$3,$4) ON CONFLICT (id) DO NOTHING`, p.ID, p.Name, p.RepoURL, p.CreatedAt); err != nil {
			log.Printf("sync proj: %v", err)
		}
	}
	for _, e := range envs {
		if _, err := pool.Exec(ctx, `INSERT INTO envs(id,project_id,name,created_at) VALUES($1,$2,$3,$4) ON CONFLICT (id) DO NOTHING`, e.ID, e.ProjectID, e.Name, e.CreatedAt); err != nil {
			log.Printf("sync env: %v", err)
		}
	}
	for _, x := range secrets {
		if _, err := pool.Exec(ctx, `INSERT INTO secrets(id,project_id,name,sealed,created_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT (id) DO NOTHING`, x.ID, x.ProjectID, x.Name, x.Sealed, x.CreatedAt); err != nil {
			log.Printf("sync sec: %v", err)
		}
	}
	for _, g := range gits {
		if _, err := pool.Exec(ctx, `INSERT INTO git_integrations(id,project_id,secret,created_at) VALUES($1,$2,$3,now()) ON CONFLICT (id) DO NOTHING`, g.ID, g.ProjectID, g.Secret); err != nil {
			log.Printf("sync git: %v", err)
		}
	}
	for _, b := range builds {
		if _, err := pool.Exec(ctx, `INSERT INTO builds(id,project_id,commit_sha,status,digest,backend,created_at) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (id) DO UPDATE SET status=$4,digest=$5`, b.ID, b.ProjectID, b.Commit, b.Status, b.Digest, b.Backend, b.CreatedAt); err != nil {
			log.Printf("sync build: %v", err)
		}
	}
	for bid, lines := range logs {
		for i, ln := range lines {
			if _, err := pool.Exec(ctx, `INSERT INTO build_logs(build_id,seq,line) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, bid, i, ln); err != nil {
				break
			}
		}
	}
	for _, im := range images {
		pj, _ := json.Marshal(im.Provenance)
		if _, err := pool.Exec(ctx, `INSERT INTO images(digest,project_id,commit_sha,provenance,created_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT (digest) DO NOTHING`, im.Digest, im.ProjectID, im.Commit, string(pj), im.CreatedAt); err != nil {
			log.Printf("sync img: %v", err)
		}
	}
	for _, d := range deploys {
		if _, err := pool.Exec(ctx, `INSERT INTO deployments(id,env_id,digest,node_id,status,failure,created_at) VALUES($1,$2,$3,$4,$5,$6,$7) ON CONFLICT (id) DO UPDATE SET status=$5,failure=$6`, d.ID, d.EnvID, d.Digest, d.NodeID, d.Status, d.Failure, d.CreatedAt); err != nil {
			log.Printf("sync dep: %v", err)
		}
	}
	for _, r := range rels {
		if _, err := pool.Exec(ctx, `INSERT INTO releases(env_id,digest,endpoint) VALUES($1,$2,$3) ON CONFLICT (env_id) DO UPDATE SET digest=$2,endpoint=$3`, r.EnvID, r.Digest, r.Endpoint); err != nil {
			log.Printf("sync rel: %v", err)
		}
	}
	for _, x := range doms {
		if _, err := pool.Exec(ctx, `INSERT INTO domains(id,name,token,verified,method,created_at) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT (id) DO UPDATE SET verified=$4,method=$5`, x.ID, x.Name, x.Token, x.Verified, x.Method, x.CreatedAt); err != nil {
			log.Printf("sync dom: %v", err)
		}
	}
	for _, x := range routes {
		if _, err := pool.Exec(ctx, `INSERT INTO routes(id,domain_id,env_id) VALUES($1,$2,$3) ON CONFLICT (id) DO NOTHING`, x.ID, x.DomainID, x.EnvID); err != nil {
			log.Printf("sync route: %v", err)
		}
	}
	for _, x := range svcs {
		if _, err := pool.Exec(ctx, `INSERT INTO services(id,env_id,template,status,backend,created_at) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT (id) DO NOTHING`, x.ID, x.EnvID, x.Template, x.Status, x.Backend, x.CreatedAt); err != nil {
			log.Printf("sync svc: %v", err)
		}
	}
	for _, x := range baks {
		if _, err := pool.Exec(ctx, `INSERT INTO backups(id,env_id,path,checksum,created_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT (id) DO NOTHING`, x.ID, x.EnvID, x.Path, x.Checksum, x.CreatedAt); err != nil {
			log.Printf("sync bak: %v", err)
		}
	}
	for _, k := range keys {
		if _, err := pool.Exec(ctx, `INSERT INTO api_keys(id,name,hash,prefix,scopes,role,revoked,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT (id) DO UPDATE SET revoked=$7`, k.ID, k.Name, k.Hash, k.Prefix, k.Scopes, k.Role, k.Revoked, k.CreatedAt); err != nil {
			log.Printf("sync key: %v", err)
		}
	}
	return nil
}

func LoadFromPostgres(m *Memory, databaseURL string) error {
	if databaseURL == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM nodes`).Scan(&n); err != nil {
		return err
	}
	if n == 0 {
		return SyncToPostgres(m, databaseURL)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if rows, err := pool.Query(ctx, `SELECT id,name,status,labels,created_at FROM nodes`); err == nil {
		for rows.Next() {
			var x Node
			var lbl string
			if err := rows.Scan(&x.ID, &x.Name, &x.Status, &lbl, &x.CreatedAt); err == nil {
				_ = json.Unmarshal([]byte(lbl), &x.Labels)
				m.Nodes[x.ID] = x
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT node_id,token_hash,prefix,expires_at,revoked,rotated_at FROM node_certs`); err == nil {
		for rows.Next() {
			var x NodeCert
			if err := rows.Scan(&x.NodeID, &x.TokenHash, &x.Prefix, &x.ExpiresAt, &x.Revoked, &x.RotatedAt); err == nil {
				m.Certs[x.NodeID+x.Prefix] = x
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT node_id,at,cpu_mcores,ram_mb,disk_gb FROM heartbeats`); err == nil {
		for rows.Next() {
			var b Heartbeat
			if err := rows.Scan(&b.NodeID, &b.At, &b.CPU, &b.RAM, &b.Disk); err == nil {
				m.Beats[b.NodeID] = b
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT id,name,repo_url,created_at FROM projects`); err == nil {
		for rows.Next() {
			var x Project
			if err := rows.Scan(&x.ID, &x.Name, &x.RepoURL, &x.CreatedAt); err == nil {
				m.Projects[x.ID] = x
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT id,project_id,name,created_at FROM envs`); err == nil {
		for rows.Next() {
			var x Env
			if err := rows.Scan(&x.ID, &x.ProjectID, &x.Name, &x.CreatedAt); err == nil {
				m.Envs[x.ID] = x
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT id,project_id,name,sealed,created_at FROM secrets`); err == nil {
		for rows.Next() {
			var x Secret
			if err := rows.Scan(&x.ID, &x.ProjectID, &x.Name, &x.Sealed, &x.CreatedAt); err == nil {
				m.Secrets[x.ID] = x
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT id,project_id,secret FROM git_integrations`); err == nil {
		for rows.Next() {
			var x GitIntegration
			if err := rows.Scan(&x.ID, &x.ProjectID, &x.Secret); err == nil {
				m.Git[x.ID] = x
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT id,project_id,commit_sha,status,digest,backend,created_at FROM builds`); err == nil {
		for rows.Next() {
			var x Build
			if err := rows.Scan(&x.ID, &x.ProjectID, &x.Commit, &x.Status, &x.Digest, &x.Backend, &x.CreatedAt); err == nil {
				m.Builds[x.ID] = x
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT digest,project_id,commit_sha,provenance,created_at FROM images`); err == nil {
		for rows.Next() {
			var x Image
			var pj string
			if err := rows.Scan(&x.Digest, &x.ProjectID, &x.Commit, &pj, &x.CreatedAt); err == nil {
				_ = json.Unmarshal([]byte(pj), &x.Provenance)
				m.Images[x.Digest] = x
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT id,env_id,digest,node_id,status,failure,created_at FROM deployments ORDER BY created_at DESC LIMIT 200`); err == nil {
		type row struct{ d Deployment }
		var loaded []Deployment
		for rows.Next() {
			var x Deployment
			if err := rows.Scan(&x.ID, &x.EnvID, &x.Digest, &x.NodeID, &x.Status, &x.Failure, &x.CreatedAt); err == nil {
				loaded = append(loaded, x)
			}
		}
		rows.Close()
		for i := len(loaded) - 1; i >= 0; i-- {
			m.Deploys[loaded[i].ID] = loaded[i]
		}
	}
	if rows, err := pool.Query(ctx, `SELECT env_id,digest,endpoint FROM releases`); err == nil {
		for rows.Next() {
			var x Release
			if err := rows.Scan(&x.EnvID, &x.Digest, &x.Endpoint); err == nil {
				m.Releases[x.EnvID] = x
			}
		}
		rows.Close()
	}
	// Rebuild capacity reservations from live deployments. Reservations are
	// runtime state, but a restart must never report a node as empty while it is
	// actually serving a release.
	for _, d := range m.Deploys {
		if d.Status != "succeeded" || d.NodeID == "" {
			continue
		}
		r := m.Resv[d.NodeID]
		m.Resv[d.NodeID] = [2]int64{r[0] + SlotCPU, r[1] + SlotRAM}
	}
	if rows, err := pool.Query(ctx, `SELECT id,name,token,verified,method,created_at FROM domains`); err == nil {
		for rows.Next() {
			var x Domain
			if err := rows.Scan(&x.ID, &x.Name, &x.Token, &x.Verified, &x.Method, &x.CreatedAt); err == nil {
				m.Domains[x.ID] = x
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT id,domain_id,env_id FROM routes`); err == nil {
		for rows.Next() {
			var x Route
			if err := rows.Scan(&x.ID, &x.DomainID, &x.EnvID); err == nil {
				m.Routes[x.ID] = x
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT id,env_id,template,status,backend,created_at FROM services`); err == nil {
		for rows.Next() {
			var x Service
			if err := rows.Scan(&x.ID, &x.EnvID, &x.Template, &x.Status, &x.Backend, &x.CreatedAt); err == nil {
				m.Services[x.ID] = x
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT id,env_id,path,checksum,created_at FROM backups`); err == nil {
		for rows.Next() {
			var x Backup
			if err := rows.Scan(&x.ID, &x.EnvID, &x.Path, &x.Checksum, &x.CreatedAt); err == nil {
				m.Backups[x.ID] = x
			}
		}
		rows.Close()
	}
	if rows, err := pool.Query(ctx, `SELECT id,name,hash,prefix,scopes,role,revoked,created_at FROM api_keys`); err == nil {
		for rows.Next() {
			var k APIKey
			var scopes []string
			if err := rows.Scan(&k.ID, &k.Name, &k.Hash, &k.Prefix, &scopes, &k.Role, &k.Revoked, &k.CreatedAt); err == nil {
				k.Scopes = scopes
				m.Keys[k.ID] = k
			}
		}
		rows.Close()
	}
	return nil
}

func BestEffortSync(m *Memory, databaseURL string) {
	if databaseURL == "" {
		return
	}
	go func() {
		if err := SyncToPostgres(m, databaseURL); err != nil {
			log.Printf("pg sync: %v", err)
		}
	}()
}

func vals(m map[string]Node) []Node {
	out := make([]Node, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func mapVals(m map[string]NodeCert) []NodeCert {
	out := make([]NodeCert, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func mapValsB(m map[string]Heartbeat) []Heartbeat {
	out := make([]Heartbeat, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func valsP(m map[string]Project) []Project {
	out := make([]Project, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func valsE(m map[string]Env) []Env {
	out := make([]Env, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func mapValsS(m map[string]Secret) []Secret {
	out := make([]Secret, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func mapValsG(m map[string]GitIntegration) []GitIntegration {
	out := make([]GitIntegration, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func valsB(m map[string]Build) []Build {
	out := make([]Build, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func mapValsI(m map[string]Image) []Image {
	out := make([]Image, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func mapValsD(m map[string]Deployment) []Deployment {
	out := make([]Deployment, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func mapValsDm(m map[string]Domain) []Domain {
	out := make([]Domain, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func mapValsR(m map[string]Route) []Route {
	out := make([]Route, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func mapValsSv(m map[string]Service) []Service {
	out := make([]Service, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func mapValsBk(m map[string]Backup) []Backup {
	out := make([]Backup, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}

func mapValsK(m map[string]APIKey) []APIKey {
	out := make([]APIKey, 0, len(m))
	for _, v := range m {
		out = append(out, v)
	}
	return out
}
