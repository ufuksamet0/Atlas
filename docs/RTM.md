# RTM — Atlas (§04/§08 → impl → test → status)
| Node enroll/claim/heartbeat/revoke | httpapi nodes + agent | E2E + agent build | verified (mTLS live: token bearer → 401, client cert → healthy) |
| Webhook HMAC reject/accept | projects.go | E2E 401/unit | verified |
| Build pinned commit + provenance | build.Run (docker → real image ID) | unit + bench `build_backend: docker` | verified; deterministic fallback marked non-runnable, deploy 422 |
| Deploy serialize/schedule/readiness/keep-old/rollback | ops.go + deploy pkg + dockercli | E2E v1/v2/rollback/bad + bench 6 rolling | verified real docker, blue/green slots |
| Capacity accounting (no leak) | retirePrevious | TestRetirePreviousReleasesCapacity + bench reserved=512 | verified |
| Rollback finds replaced release | handleRollback incl. superseded | TestRollbackFindsSupersededRelease + demo rollback | verified |
| Unique slot ports per env | slotPorts allocator | TestSlotPortsUnique/RecoversFromRelease | verified |
| Reservations survive restart | persist.go LoadFromPostgres | TestLoadRebuildsReservations (PG-gated) + restart probe | verified |
| Scheduler spread + explicit exhaustion | fitNode over beats | bench 3/2/1, 12 fit, 13th → 422 | verified |
| Secrets AES-GCM, never logged | auth.Seal + secret tests | TestSecretsNeverLeak + E2E redaction | verified |
| Domains verify/route gate | netops (DNS lookup) + manual path | demo verify + domains screenshot | verified; DNS needs real TXT |
| Services templates | ops.go allowlist | E2E | verified recorded |
| Backup/restore separate + verified | backup pkg | unit + demo `verified:true` + same-target 422 | verified |
| Ops audit | handleOps | E2E | verified |
| PG persistence | write-through + load + restart | live DEMO_OK + counts | verified |
| Agent binary | claim/heartbeat/work/report | live E2E AGENT_E2E_OK | verified |
| Backup (pg_dump) | backup.sh | 16KB/33-entry pattern | verified (Phase 3 pattern) |
| Web console (fleet/deploy/domains/backups) | apps/web | tsc + next build + 4 screenshots + a11y 0 issues | verified |
| 3-node bench + API bench | bench_nodes.py + bench.py | bench-nodes.json + bench-atlas.json | verified |
| Traefik/Prometheus/K3s/WireGuard/S3/OIDC/NATS/multi-replica | stubs / export only | — | unverified, queued |
