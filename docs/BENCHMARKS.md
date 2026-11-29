# BENCHMARKS — Atlas

Engineering goals: 3 local nodes; deploy duration, rollback time, backup/restore time, scheduling behaviour under capacity pressure. Method: hardware/OS/versions + raw output files in `docs/evidence/`. No fabrication — every number below is copied from a file produced by the run named next to it.

Provenance for all Phase 6 runs: Apple M2 / 8 GB, macOS 27.2, go1.27.4 darwin/arm64, Node v26.5.0, docker 29.5.2 inside colima (reached via `DOCKER_BIN="colima ssh -- docker"` because the host docker socket is broken on this machine).

## 3-node scheduling + rolling deploy (`scripts/bench_nodes.py`)

File: `docs/evidence/bench-nodes.json`. Three nodes enroll, claim and heartbeat 2000 mCPU / 2048 MB each; the fixture is built with the **docker** backend so the digest is a real image ID.

| Metric | Value |
|---|---|
| Build backend | `docker` |
| Digest | `sha256:30968d6d720d8528424ace31afadea083db8b64d3bbd55d96dd776c01fcf8a97` (real image ID) |
| Rolling deploys into one env | 6 |
| Per-deploy latency | 1529.1, 2441.2, 2061.0, 2160.9, 2123.6, 2057.6 ms |
| p50 / p95 | **2061.0 ms / 2441.2 ms** |
| Reserved RAM after 6 rollouts | **512 MB** (one slot — proves the replaced release frees capacity) |
| Spread over 6 fresh envs | 3 / 2 / 1 across the three nodes |
| Releases that fit | 12 (= 3 nodes × 2048 MB / 512 MB) |
| Next request | 422 `no eligible node with capacity` |
| Stale containers removed before run | 29 |

Phases: A enroll+heartbeat → B docker build → C 6 rolling deploys (capacity invariant) → D 6 fresh envs (spread) → E deploy until rejection. Any invariant violation exits non-zero; the run above passed all of them.

Interpretation: ~2 s per rolling deploy is dominated by `docker run` + the readiness poll (500 ms tick), not by the control plane. That is the honest cost of "switch only when the candidate answers".

## API latency (`scripts/bench.py`)

File: `docs/evidence/bench-atlas.json`. Per iteration: `POST /projects` + `GET /nodes` + `GET /metrics`.

| Metric | Value |
|---|---|
| Iterations | 30 |
| Measured requests | 91 |
| min | 1.46 ms |
| p50 | **2.70 ms** |
| p95 | **5.49 ms** |
| p99 | 5.61 ms |
| max | 5.61 ms |
| Rate-limit retries (429) | 3 |

The three 429s are the guardrail working: the per-identity limiter (`RATE_LIMIT_RPM`, default 300) tripped during the burst. The bench waits and retries, and the sleep is excluded from the timings while the retry count is reported instead of hidden.

## Backup / restore

Measured inside the demo rather than as a micro-benchmark, because the property that matters is correctness, not throughput:

- `POST /backups` → tar.gz + sha256 over the env's release metadata.
- `POST /restores` → refuses an existing target (422), extracts to a new directory, re-reads and verifies → `{"verified": true}` in `docs/evidence/phase6-demo.log`.
- `scripts/backup.sh` (server-image path) produced a 16 KB / 33-entry `pg_dump` in Phase 3; not re-run in Phase 6.

## Not measured (stated, not implied)

- Multi-host network latency: all nodes are simulated on one colima VM.
- Sustained load / soak: no k6/vegeta run; the API bench is sequential.
- Traefik, K3s, WireGuard, S3, OIDC paths: not exercised, therefore not benchmarked.
