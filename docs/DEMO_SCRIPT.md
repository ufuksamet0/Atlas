# Demo script — Atlas (90 seconds)

Unattended: `BASE_URL=http://localhost:8090 TLS_BASE=https://127.0.0.1:8443 bash scripts/demo.sh` → `DEMO_OK` (`docs/evidence/phase6-demo.log`). Prereq: API on :8090 with `DOCKER_BIN="colima ssh -- docker"`, TLS on :8443, Postgres on 55443. No paid creds.

| t | Action | Expected |
|---|---|---|
| 0–10s | Health + bootstrap key; node enroll → claim (client cert) → mTLS heartbeat | `healthy` node |
| 10–25s | Project + env; build fixture v1 and v2 (different content) | two distinct real image-ID digests |
| 25–40s | **Core:** deploy v1 → live content `atlas demo ok`; deploy v2 → slot switches, live content `atlas demo v2` | blue/green, zero-downtime switch only after readiness 2xx |
| 40–55s | **Challenge:** rollback to v1 | previous slot serves v1 again; replaced deploy marked `superseded`, capacity freed |
| 55–70s | **Failure/recovery:** deploy bad image (instant-exit) | deploy `failed`, active endpoint unchanged, old container still serving v1 |
| 70–80s | Backup → restore to fresh target (`verified:true`); same-target restore | 422 rejected |
| 80–90s | Web console: fleet capacity, deployments + rollback, verified domain → route with live target, backups | 4 screenshots `docs/screenshots/a-*.png` |

Screens to show: `a-fleet.png` (1/1 healthy, free 3500/7680), `a-deployments.png` (failed/succeeded/superseded + rollback), `a-domains.png` (verified + route target), `a-backups.png`.
