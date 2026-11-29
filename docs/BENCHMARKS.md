# BENCHMARKS — Atlas. Engineering goals: 3 local/real nodes; deploy duration, rollback time, backup/restore time, downtime under synthetic traffic. Method: hardware/OS/versions + raw output. No fabrication; runs recorded here with provenance.

## Phase 5 run (2026-11-29, Apple M2/8GB, macOS 27.2, go1.27.4, no docker)
- `scripts/bench.py` N=30 API calls (project+list+metrics): n=30 min=1.03ms p50=1.22ms p95=1.44ms (docs/evidence/bench-atlas.json).
- Container deploy latency measured in Phase 2/3 E2E (readiness-gated, real docker). Host docker socket was unavailable during Phase 5 (colima ssh fallback used for infra checks); live container paths re-verified at release.
