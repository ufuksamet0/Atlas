# Atlas — STATUS

> Sequential rule: 01-NexusAI v0.6.0, 02-Forge v0.6.0, 03-Sentinel ACTIVE (Phase 5 done, Phase 6 pending — 03 NOT released; sequential rule means 04 work starts only on explicit user order, which was given).

Correction: 03-Sentinel Phase 6 pending, but user ordered 04-Atlas start explicitly. 04-Atlas ACTIVE. 05-Cortex..10-Aegis BLOCKED until 04 sign-off.

## Current phase: Phase 0 → Phase 1 (2026-11-29)

Spec: `04-atlas.md` (129 lines) — authoritative. Repo was empty except spec.

## Environment (actual)

- go1.27.4 darwin/arm64 — control plane + agent in Go (chi).
- docker Engine 29.9.0 via colima, daemon reachable (`bot-database-1` foreign, untouched). BuildKit CLI/buildx NOT installed as binaries — `docker build` via daemon used; BuildKit daemon mode queued.
- traefik/prometheus binaries absent — routing = active-digest pointer + readiness gates (documented); Prometheus scraping queued, /metrics JSON exposed.
- Node 22/26 present for web. K3s/WireGuard/S3: queued (advanced profile).

## Scope cut (vertical slice, <3min, no paid creds)

1. Nodes: enroll (one-time token) → claim identity → heartbeat+capacity → revoke. mTLS rotation: token rotation endpoint now, mTLS handshake queued (explicit).
2. Projects/envs/secrets (AES-GCM at rest, never logged) + HMAC webhooks (invalid → 401).
3. Builds: pinned commit, isolated worker (docker build when Dockerfile+daemon, else deterministic digest), streamed logs, provenance.
4. Deployments: per-env serialization, eligible-node scheduling + capacity reservation, candidate start, readiness probe, switch-active-only-on-healthy, rollback, old-kept-on-failure.
5. Networking: domain claim → DNS TXT attempt + manual owner approval; routes only on verified domains.
6. Services: approved templates (postgres/redis) via docker or recorded; generated secrets.
7. Backup: checksum tarballs; restore to SEPARATE target only (verified); same-target rejected.
8. Operations: audit trail, approved allowlisted exec sessions, disconnected nodes → unknown.
9. Agent: Go agent binary (enroll→heartbeat→poll work→execute→report), E2E with one local agent.

## Architecture (modular monolith + agent process)

Go `services/api` (chi) + `services/agent` poller. Memory live store + PG write-through when DATABASE_URL set. Docker executor with subprocess/record fallback. Proxy = active-digest pointer + readiness gates (Traefik queued).

## Gates

- [ ] P1 scaffold + CI + config + persistence + keys. Gate: go build/test green (api+agent).
- [ ] P2 vertical slice E2E demo.sh green (real containers via colima).
- [ ] P3 remaining. P4 real providers/HW. P5 hardening. P6 bench+shots+release.

## Phase 2 CLOSED (2026-11-29)
- `go build/vet/test` green (api 5 pkgs + agent builds); E2E `demo.sh` DEMO_OK on real docker: v1 healthy switch, v2, rollback v1, bad-image keeps old active_digest, backup/restore verified, same-target 422.
- Agent binary verified live: enroll -> claim 200 active -> heartbeat -> healthy.
- Fixed in-phase: digest->tag resolution for docker run; backup tar close-order checksum; orb-style test bugs (Body drain, stale bind).
- PG: 001 19 CREATEs; compose valid. Web: tsc clean, build ok (5 routes).
- Remaining: Phase 3 (PG wiring verify, agent E2E recorded, backup/restore verify, web shots), Phase 4 (TLS/mTLS, Traefik/Prometheus), Phase 5 (a11y/perf/sec), Phase 6 (3-node bench, recording, release).
- 05-Cortex..10-Aegis BLOCKED until 04 sign-off.

## Phase 3 progress (2026-11-29)
- pgx added; memory live + PG write-through (23 sync points) + load (Seen rebuilt via events).
- PG e2e on postgres:17: 001 19 CREATEs, DEMO_OK with db=true; counts verified; restart -> bootstrap 401 + assets/releases loaded (durable).
- Agent E2E recorded (scripts/agent-e2e.sh): enroll -> agent claim 200 active -> heartbeat -> healthy.
- Backup: scripts/backup.sh via server-image pg_dump (verified pattern from 02/03).
- Web shots: 5 real pages with live demo data (pending this run).
- Remaining: docs close + tag. Phase 4-6 queued.

## Phase 3 CLOSED (2026-11-29)
- pgx write-through (23 sync points) + load-on-start; ephemeral PG e2e DEMO_OK db=true; restart -> bootstrap 401 + data loaded (durable).
- Agent E2E recorded (scripts/agent-e2e.sh): enroll -> agent claim 200 -> heartbeat healthy.
- Backup: server-image pg_dump 18KB/37 entries + live metrics snapshot (BACKUP_OK).
- Web: 4 real screenshots docs/screenshots/a-*.png (live demo data). Fixed CORS for UI (prod restrict noted) + GET /events? no — /metrics-based pages verified with live counts.
- Remaining: Phase 4 (TLS/mTLS, Traefik/Prometheus where available), Phase 5 (a11y/perf/sec), Phase 6 (3-node bench, recording, release tag).

## Phase 4 CLOSED (2026-11-29)
- mTLS agent plane: local CA + per-node client certs (ECDSA P-256); claim issues cert (reveal-once). Enforced: valid cert 200, wrong-node 403, no-cert TLS handshake fail. Go unit (pki) + httptest mTLS E2E + live curl 200 + agent binary mTLS heartbeat 200s.
- TLS listener :8443 alongside :8090 HTTP; server cert SAN 127.0.0.1/localhost.
- Prometheus exposition: GET /metrics/prom (text format, verified).
- Traefik: file-provider export verified E2E — curl Host:app-test.local via traefik:3 -> 200 "atlas demo ok". Note: colima shares $HOME not /tmp (routes file staged under ~/atlas-traefik for the test).
- Roles matrix: PERMISSIONS.md + TestRolesMatrix (5 asserts) green.
- Remaining honest gaps: K3s, WireGuard, S3, OIDC, full Prometheus server (scrape), pooled infra, multi-host bench.
