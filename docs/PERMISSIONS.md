# Permissions matrix — Atlas (enforced server-side, tested)

| Endpoint | owner | admin | member | viewer | anon (AllowAnon) |
|---|---|---|---|---|---|
| GET /healthz /readyz /metrics /metrics/prom, GET /nodes /projects /domains /routes /services /backups | y | y | y | y | y |
| POST /keys (bootstrap→owner), GET/DELETE | manage (bootstrap 1st) | manage | 403 | 403 | 401 |
| POST /nodes/enroll, rotate, revoke | manage | manage | 403 | 403 | 401 |
| POST /nodes/{id}/claim (one-time token) | open | open | open | open | open |
| POST /nodes/{id}/heartbeat|work|report | mTLS cert (TLS mode) or token/key | same | same | same | 401 |
| POST /projects, envs, secrets, git, webhooks | manage | manage | 403 | 403 | 401 |
| POST /builds, GET build/logs | manage | manage | 403 | 403 | read:401 |
| POST /deployments, rollback | manage | manage | 403 | 403 | 401 |
| POST /domains, verify, routes | manage | manage | 403 | 403 | read:200/401 |
| POST /services, backups, restores, ops, sessions | manage | manage | 403 | 403 | 401 |

Auth: X-API-Key (hash, reveal-once, revoke) or AdminToken bypass; agent plane additionally requires mTLS client cert (CN=node id) when TLS_ADDR set. First POST /keys bootstraps owner.
