package store

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// SlotCPU and SlotRAM are the per-release reservation used by the scheduler.
const (
	SlotCPU int64 = 500
	SlotRAM int64 = 512
)

type Node struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"` // pending|active|revoked
	Healthy   string    `json:"healthy"` // healthy|degraded|unknown
	Labels    map[string]string `json:"labels,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type NodeCert struct {
	NodeID    string    `json:"node_id"`
	TokenHash string    `json:"-"`
	Prefix    string    `json:"prefix"`
	ExpiresAt time.Time `json:"expires_at"`
	Revoked   bool      `json:"revoked"`
	RotatedAt time.Time `json:"rotated_at"`
}

type Heartbeat struct {
	NodeID string    `json:"node_id"`
	At     time.Time `json:"at"`
	CPU    float64   `json:"cpu_mcores"`
	RAM    int64     `json:"ram_mb"`
	Disk   int64     `json:"disk_gb"`
}

type Project struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	RepoURL   string    `json:"repo_url"`
	CreatedAt time.Time `json:"created_at"`
}

type Env struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	Name      string    `json:"name"`
	Active    string    `json:"active_digest"`
	LockOwner string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

type Secret struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	Name      string    `json:"name"`
	Sealed    []byte    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}

type GitIntegration struct {
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`
	Secret    string `json:"-"`
}

type Build struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project_id"`
	Commit    string    `json:"commit"`
	Status    string    `json:"status"`
	Digest    string    `json:"digest"`
	Backend   string    `json:"backend"`
	CreatedAt time.Time `json:"created_at"`
}

type Image struct {
	Digest     string            `json:"digest"`
	ProjectID  string            `json:"project_id"`
	Commit     string            `json:"commit"`
	Provenance map[string]string `json:"provenance"`
	CreatedAt  time.Time         `json:"created_at"`
}

type Deployment struct {
	ID        string    `json:"id"`
	EnvID     string    `json:"env_id"`
	Digest    string    `json:"digest"`
	NodeID    string    `json:"node_id"`
	Status    string    `json:"status"`
	Failure   string    `json:"failure,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type Release struct {
	EnvID    string `json:"env_id"`
	Digest   string `json:"digest"`
	Endpoint string `json:"endpoint"`
}

type Domain struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Token    string    `json:"-"`
	Verified bool      `json:"verified"`
	Method   string    `json:"method"`
	CreatedAt time.Time `json:"created_at"`
}

type Route struct {
	ID       string `json:"id"`
	DomainID string `json:"domain_id"`
	EnvID    string `json:"env_id"`
}

type Service struct {
	ID        string    `json:"id"`
	EnvID     string    `json:"env_id"`
	Template  string    `json:"template"`
	Status    string    `json:"status"`
	Backend   string    `json:"backend"`
	CreatedAt time.Time `json:"created_at"`
}

type Backup struct {
	ID        string    `json:"id"`
	EnvID     string    `json:"env_id"`
	Path      string    `json:"path"`
	Checksum  string    `json:"checksum"`
	CreatedAt time.Time `json:"created_at"`
}

type APIKey struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Hash      string   `json:"-"`
	Prefix    string   `json:"prefix"`
	Scopes    []string `json:"scopes"`
	Role      string   `json:"role"`
	Revoked   bool     `json:"revoked"`
	CreatedAt time.Time `json:"created_at"`
}

type Memory struct {
	mu       sync.Mutex
	Nodes    map[string]Node
	Certs    map[string]NodeCert
	Beats    map[string]Heartbeat
	Projects map[string]Project
	Envs     map[string]Env
	Secrets  map[string]Secret
	Git      map[string]GitIntegration
	Builds   map[string]Build
	Logs     map[string][]string
	Images   map[string]Image
	Deploys  map[string]Deployment
	Releases map[string]Release
	Domains  map[string]Domain
	Routes   map[string]Route
	Services map[string]Service
	Backups  map[string]Backup
	Keys     map[string]APIKey
	AuditTrail []string
	Resv     map[string][2]int64 // nodeID -> reserved cpu,ram (for overschedule guard tests)
}

func NewMemory() *Memory {
	return &Memory{
		Nodes: map[string]Node{}, Certs: map[string]NodeCert{},
		Beats: map[string]Heartbeat{}, Projects: map[string]Project{},
		Envs: map[string]Env{}, Secrets: map[string]Secret{},
		Git: map[string]GitIntegration{}, Builds: map[string]Build{},
		Logs: map[string][]string{}, Images: map[string]Image{},
		Deploys: map[string]Deployment{}, Releases: map[string]Release{},
		Domains: map[string]Domain{}, Routes: map[string]Route{},
		Services: map[string]Service{}, Backups: map[string]Backup{},
		Keys: map[string]APIKey{}, Resv: map[string][2]int64{},
	}
}

func NewID(prefix string) string {
	var b [12]byte
	_, _ = rand.Read(b[:])
	return prefix + "_" + hex.EncodeToString(b[:])
}
