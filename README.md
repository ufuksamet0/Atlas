# Atlas — self-hosted deployment and cloud management control plane

Enroll nodes (one-time token) → claim identity → heartbeat → projects/envs + secrets (AES-GCM, never logged) → HMAC webhooks → pinned-commit builds (docker or deterministic digests + provenance) → serialized per-env deploys → readiness-gated active switch (failures keep old) → rollback → verified domains/routes → templated services → checksum backups + separate-target restore.

## Quick start (<3 min)

```bash
cd services/api
go build ./... && go test ./...
ADDR=:8090 ALLOW_ANON=true go run .
# new terminal:
BASE_URL=http://localhost:8090 bash /Users/ufuksamet/Desktop/CV/04-Atlas/scripts/demo.sh
```

Demo (needs docker for the container path): enroll → claim+heartbeat → project+env → build fixture v1+v2 → deploy v1 → deploy v2 → rollback v1 → bad-image deploy (old kept) → backup → restore verified → same-target 422.

## Roles

owner/admin: manage; member: deploy; viewer: read-only. First POST /keys bootstraps owner.

## Profiles

- Minimal: in-memory store, subprocess fallback, deterministic digests.
- Advanced: Postgres (migrations/001_init.sql), docker build/run, NATS (NATS_URL), OpenSearch not applicable here; Traefik/Prometheus/K3s/WireGuard/S3 queued.

## Honest limits

No mTLS handshake (token identity + rotation; mTLS queued), no Traefik/Prometheus, no pushed remotes, single control plane (per-env mutex), rollback switches to last healthy digest without re-probe (documented fast path).
