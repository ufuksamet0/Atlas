# Changelog — Atlas
## 0.6.0 (2026-11-29) — Phase 6: build/deploy correctness + release. Real image-ID digests (dockercli honours DOCKER_BIN); image-presence check + 422 for non-runnable builds; blue/green slots per env (idle start, stop-old-after-ready); retirePrevious frees capacity; rollback accepts superseded; PG load rebuilds reservations; GET /deployments + node capacity/env endpoint/domain status/route host+target; console UI (fleet/deployments/domains/backups) + 4 screenshots + a11y clean; 3-node bench + API bench + strengthened demo (DEMO_OK).
## 0.5.0 (2026-11-29) — Phase 5: guardrails (rate limit/headers/413), secret-leak tests, bench.py, backup.sh, alpine+HEALTHCHECK.
## 0.4.0 (2026-11-29) — Phase 4: mTLS agent plane, Prometheus exposition, Traefik routing E2E, roles matrix.
## 0.3.0 (2026-11-29) — Phase 3: pgx write-through+load with restart durability, agent E2E script, backup.sh verified, CORS for UI, 4 real shots.
## 0.2.0 (2026-11-29) — Phase 2 vertical slice: nodes/agent protocol, HMAC webhooks, builds, gated deploys, rollback, domains, services, backup/restore, E2E on real docker, docs.
## 0.1.0 (2026-11-29) — Phase 0/1 scaffold.
