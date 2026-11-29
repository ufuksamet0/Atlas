# Release v0.6.0 — Atlas (2026-11-29)

Self-hosted deployment control plane: node enroll → pinned builds → readiness-gated blue/green releases → rollback → verified domains → audited backups. Single Go binary + Next.js console + Go agent.

## Verify

- `cd services/api && go build/vet/test ./...` green (incl. `TestRetirePreviousReleasesCapacity`, `TestRollbackFindsSupersededRelease`, `TestSlotPortsUnique/RecoversFromRelease`, guardrails, secrets, mTLS, E2E); PG-gated `TestLoadRebuildsReservations` passes.
- `BASE_URL=… TLS_BASE=… bash scripts/demo.sh` → `DEMO_EXIT 0` / `DEMO_OK`: v1 on :18956 → v2 on :18957 → rollback v1 on :18956 → bad image keeps :18956 serving → restore `verified:true` → same-target 422 (`docs/evidence/phase6-demo.log`).
- `scripts/bench_nodes.py` → `docs/evidence/bench-nodes.json`: docker backend, real digests, 6 rolling deploys p50 2061 ms / p95 2441 ms, reserved RAM 512 MB (no leak), spread 3/2/1, 12 fit == limit, 13th → 422.
- `scripts/bench.py` → `docs/evidence/bench-atlas.json`: N=30, 91 requests, p50 2.70 ms / p95 5.49 ms, 3 counted 429 retries.
- Web: `tsc --noEmit` clean, `next build` ok; 4 real screenshots `docs/screenshots/a-{fleet,deployments,domains,backups}.png`; browser a11y audit 0 issues on all 4 pages.

## Deploy

Minimal: `cd services/api && go run .` (memory store). Advanced: `DATABASE_URL=… TLS_ADDR=:8443 DOCKER_BIN="colima ssh -- docker" go run .` + `cd apps/web && npx next start -p 3000`. Migrations in `migrations/001_init.sql`.

## Honest limits

One control-plane process (per-env mutex, no distributed lock); host docker socket on this machine broken → colima remote required; DNS verification needs a real TXT record (else recorded manual-approval path); Traefik/K3s/WireGuard/S3/OIDC/NATS/OpenSearch unverified stubs; single-host bench (colima), no soak; no 90-second video file — script + unattended demo + log instead.

## Case study / resume

Case study: problem (small teams need Heroku-like deploys without a cloud), architecture (chi monolith + PG write-through + docker runtime + mTLS agent plane + Traefik export), tradeoffs (pointer+probe vs full orchestrator; per-env mutex vs distributed lock), implementation, measured results above, limits.
Resume bullet: "Built self-hosted PaaS (Go + Next.js): blue/green releases with readiness gates, capacity-aware scheduler, mTLS agent plane; verified by live E2E (zero-downtime v1→v2→rollback, failed deploy keeps serving) and 3-node bench (p50 2.06 s rollout, explicit 422 at capacity)."
