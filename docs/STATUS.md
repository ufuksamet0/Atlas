# Atlas — STATUS

> Sequential rule: 01-NexusAI, 02-Forge, 03-Sentinel RELEASED v0.6.0. 04-Atlas **ACTIVE** (Phase 6 closed, release v0.6.0). 05-Cortex..10-Aegis BLOCKED until 04 sign-off.

## Current phase: Phase 6 CLOSED (2026-11-29) — release v0.6.0

Spec: `04-atlas.md` (authoritative). Environment: go1.27.4 darwin/arm64, Node v26.5.0, macOS 27.2, Apple M2/8 GB, docker 29.5.2 inside colima (host socket broken → `DOCKER_BIN="colima ssh -- docker"`).

## What exists (verified, not claimed)

| Area | Implementation | Evidence |
|---|---|---|
| Control plane | Go `services/api` (chi), modular packages `httpapi/build/deploy/dockercli/store/pki/netops/backup/auth` | `go build/vet/test ./...` green |
| Agent | Go `services/agent` enroll→claim→heartbeat→work→report | `scripts/agent-e2e.sh` AGENT_E2E_OK |
| Persistence | in-memory live store + PG write-through + load-on-boot (17 tables) | `TEST_DATABASE_URL=… go test ./internal/store/` green |
| Builds | docker build → **real image ID** as digest; deterministic fallback marked `runnable=false` | `docs/evidence/bench-nodes.json` `build_backend: docker` |
| Deploys | blue/green slot pair per env, readiness gate, switch only on 2xx, retire previous, rollback | `docs/evidence/phase6-demo.log` DEMO_EXIT 0 |
| Scheduling | capacity-aware best-fit over live heartbeats, explicit 422 when nothing fits | bench: 12 fits == limit, 13th → 422 |
| Domains/routes | TXT verification (real DNS lookup) or recorded manual owner approval; routes joined with host + live target | `docs/screenshots/a-domains.png` |
| Secrets | AES-GCM at rest, names-only listing, never logged | `TestSecretsNeverLeak` |
| Guardrails | per-identity rate limit, security headers, body cap, problem-details + X-Request-ID | `TestGuardrails` |
| Backups | tar.gz + sha256, restore to a **new** target only, verified read-back | demo: `verified:true`; same-target 422 |
| Web UI | Next.js 14 console: fleet/capacity, deployments + rollback, domains/routes, backups + restore | 4 real screenshots, a11y audit 0 issues |

## Phase log

- Phase 0 (2026-11-29): environment inspection, scope, requirements/architecture/threat model/backlog.
- Phase 1: monorepo scaffold, CI, config, memory store, API keys, design tokens.
- Phase 2: vertical slice E2E on real docker + `scripts/demo.sh` + docs.
- Phase 3: PG durability (write-through + restart load), agent E2E, verified backup, first screenshots.
- Phase 4: real providers where available — local CA + real mTLS agent plane, Prometheus text exposition, Traefik file-provider routes, roles matrix.
- Phase 5: guardrails, `bench.py`, `backup.sh`, alpine + HEALTHCHECK image, secret-leak tests.
- Phase 6: correctness + release (this phase):
  - `internal/dockercli` — one place that honours `DOCKER_BIN`; build/deploy share it.
  - Build digest is the real `docker images --no-trunc` ID (a fabricated sha256 was the root cause of 6/6 failed bench deploys).
  - `StartCandidate` verifies `docker image inspect` first; deploy rejects non-runnable deterministic images with 422.
  - Blue/green: `slotPorts` allocates a unique even/odd pair per env (18000–19000), recovered from the persisted release endpoint after restart; candidate starts in the idle slot; the old container is stopped **only after** readiness passes.
  - `retirePrevious` marks the replaced deployment `superseded` and frees its reservation (fixed a real rolling-deploy capacity leak); rollback accepts `superseded` as the previous release (fixed a 409 regression).
  - PG load rebuilds reservations from `status='succeeded'` deployments (restart no longer shows an empty node while it serves a release).
  - New API surface: `GET /deployments?env_id=&limit=`, node `capacity/reserved/free`, env `endpoint`, domain `status`, route `host/target`.
  - Real console UI replacing the `/metrics` dump; 4 screenshots; browser a11y audit 0 issues.

## Commands actually run (Phase 6)

```
cd services/api && go build ./... && go vet ./... && go test ./... -count=1
TEST_DATABASE_URL="postgresql://atlas:atlas_dev_only@127.0.0.1:55443/atlasdb?sslmode=disable" \
  go test ./internal/store/ -run TestLoadRebuildsReservations -v
BASE_URL=http://localhost:8090 TLS_BASE=https://127.0.0.1:8443 bash scripts/demo.sh   # DEMO_EXIT 0
BASE_URL=http://localhost:8090 OUT=docs/evidence/bench-nodes.json scripts/bench_nodes.py
ATLAS_KEY=… BASE_URL=http://localhost:8090 OUT=docs/evidence/bench-atlas.json scripts/bench.py
cd apps/web && npx tsc --noEmit && npx next build && npx next start -p 3000
```

## Results (raw, in docs/evidence/)

- `phase6-demo.log`: v1 `atlas demo ok` on :18956 → v2 `atlas demo v2` on :18957 (slot switch) → rollback serves v1 on :18956 → bad image leaves :18956 serving → restore `verified:true` → same-target 422 → `DEMO_OK`.
- `bench-nodes.json`: 3 nodes × (2000 mCPU / 2048 MB); docker backend, real digest; 6 rolling deploys p50 2061 ms / p95 2441 ms; reserved RAM stays **512 MB** (no leak); spread 3/2/1; 12 releases fit (== 3×2048/512), 13th → 422 `no eligible node with capacity`.
- `bench-atlas.json`: N=30 API iterations, 91 measured requests, p50 2.70 ms / p95 5.49 ms / p99 5.61 ms; 3 rate-limit retries (backoff excluded from timings, counted).

## Blockers / honest limits

- Host docker socket (`~/.colima/default/docker.sock`) is broken on this machine; all docker paths run through `DOCKER_BIN="colima ssh -- docker"`. Documented, not hidden.
- No distributed lock: one control plane process (per-env mutex). Multi-replica scheduling is queued.
- DNS verification needs a real TXT record; without one the API returns 422 and only the recorded `manual-owner-approval` path can verify.
- Traefik/K3s/WireGuard/S3/OIDC/NATS/OpenSearch integrations remain unverified (queued) — routes are exported to a Traefik file provider but no Traefik instance is asserted.
- No 90-second video file; the demo script + unattended `demo.sh` + log are the reproducible substitute (same policy as 01–03).
- Bench runs are single-host (colima) and reflect scheduling/readiness cost, not production network latency.

## Next step

Await owner sign-off on 04-Atlas, then start 05-Cortex.

## AI + Motion pass (2026-12-01)
- AI provider: CV/AIprovider.md via scripts/ai_env.sh (AI_BASE_URL/AI_API_KEY/AI_MODEL, secret never in code). Live provider: Muse Spark 1.2 Contributor at https://api.meta.ai/v1; stub fallback labeled.
- MotionUI: 120-200ms ease-out utilities + prefers-reduced-motion support (web _product/product.css or native Motion.swift for 09-Aura).

## Full-pass (2026-12-01) — backend/UI/bench, stub-safe
- Assist stub test `TestOpsAssistUnavailable` PASS (unreachable base -> fast 503, no mutation). Validation test already green.
- Bench harness bug fixed (`api("GET",url,None,key)` in bench.py; header was silently dropped).
- Bench: `docs/evidence/bench-atlas-2026-12-01.json` N=30 p50 2.83ms p95 6.55ms, 92 requests, 6 rate-limit retries (API path only; deploy latency in Phase 2/6 E2E).
- MotionUI `at-*` + web build ok. Live ops-assist recorded blocked-pending-key.
