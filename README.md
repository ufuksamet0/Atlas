# Atlas — self-hosted deployment and cloud management control plane

Enroll nodes (one-time token) → claim identity → mTLS heartbeat → projects/envs + secrets (AES-GCM, never logged) → HMAC webhooks → pinned-commit builds (**docker backend yields the real image ID**; deterministic fallback is marked non-runnable and rejected at deploy) → serialized per-env deploys → **blue/green slots with readiness gate** (candidate starts idle, traffic switches only on 2xx, old container stopped after) → rollback → verified domains/routes (route shows live target) → templated services → checksum backups + separate-target verified restore.

![Fleet overview](docs/screenshots/a-fleet.png)
![Deployments](docs/screenshots/a-deployments.png)

## Quick start (<3 min)

```bash
cd services/api
go build ./... && go test ./...
DATABASE_URL="postgresql://atlas:atlas_dev_only@127.0.0.1:55443/atlasdb?sslmode=disable" \
  READY_TIMEOUT_SECS=60 DOCKER_BIN="colima ssh -- docker" TLS_ADDR=":8443" go run .
# new terminal:
BASE_URL=http://localhost:8090 TLS_BASE=https://127.0.0.1:8443 bash /Users/ufuksamet/Desktop/CV/04-Atlas/scripts/demo.sh  # DEMO_OK
# web console:
cd apps/web && NEXT_PUBLIC_API=http://localhost:8090 npx next start -p 3000
```

Demo: enroll → claim+cert → mTLS heartbeat → project+env → build v1+v2 → deploy v1 → deploy v2 (slot switch) → rollback v1 → bad-image deploy (old kept serving) → backup → verified restore → same-target 422.

Evidence: `docs/evidence/phase6-demo.log`, `docs/evidence/bench-nodes.json`, `docs/evidence/bench-atlas.json`; screenshots `docs/screenshots/a-*.png`; docs `DEMO_SCRIPT.md`, `INTERVIEW.md`, `RELEASE_v0.6.0.md`, `BENCHMARKS.md`, `STATUS.md`.

## Roles

owner/admin: manage; member: deploy; viewer: read-only. First POST /keys bootstraps owner.

## Profiles

- Minimal: in-memory store, deterministic digests (non-runnable).
- Advanced: Postgres (`migrations/001_init.sql`), docker build/run via `DOCKER_BIN`, mTLS agent plane `:8443`, Traefik file-provider export, Prometheus text exposition. NATS/OpenSearch/K3s/WireGuard/S3/OIDC: typed stubs, unverified.

## Honest limits

Single control-plane process (per-env mutex, no distributed lock); host docker socket broken on this machine → `DOCKER_BIN="colima ssh -- docker"` required; DNS verification needs a real TXT record (else recorded `manual-owner-approval`); routes exported to Traefik file provider but no Traefik instance asserted; bench is single-host (colima), no soak run; no demo video file (script + unattended demo + log instead).
