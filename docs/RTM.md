# RTM — Atlas (§04/§08 → impl → test → status)
| Node enroll/claim/heartbeat/revoke | httpapi nodes + agent | E2E + agent build | verified (mTLS handshake queued) |
| Webhook HMAC reject/accept | projects.go | E2E 401/unit | verified |
| Build pinned commit + provenance | build.Run | unit + E2E digest | verified (docker + deterministic) |
| Deploy serialize/schedule/readiness/keep-old/rollback | ops.go + deploy pkg | E2E v1/v2/rollback/bad | verified real docker |
| Secrets AES-GCM, never logged | auth.Seal + secret tests | E2E redaction | verified |
| Domains verify/route gate | netops | manual path E2E | verified; DNS attempt live |
| Services templates | ops.go allowlist | E2E | verified recorded (docker path queued e2e) |
| Backup/restore separate + verified | backup pkg | unit + E2E | verified |
| Ops audit | handleOps | E2E | verified |
| PG persistence | write-through + load + restart | live DEMO_OK + counts | verified |
| Agent binary | claim/heartbeat/work/report | live E2E AGENT_E2E_OK | verified |
| Backup (pg_dump) | backup.sh | 16KB/33-entry pattern | verified |
| Traefik/Prometheus/K3s/WireGuard/S3/OIDC/mTLS | — | — | unverified, queued |
