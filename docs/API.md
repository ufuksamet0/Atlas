# API — Atlas (:8090, problem-details + X-Request-ID)
| Method/Path | Auth | Codes |
|---|---|---|
| GET /healthz /readyz /metrics; GET /nodes /projects /domains /routes /services /backups | anon list OK | 200 |
| POST /keys bootstrap→owner, GET/DELETE | manage after bootstrap | 201/200/204/401/403 |
| POST /nodes/enroll (token once), claim, heartbeat, rotate, revoke, work, report, sessions | enroll: manage; claim: token | 200/201/401/404 |
| CRUD /projects, envs, secrets (names only) | mutating: manage | 200/201/404 |
| POST /git/integrations, POST /webhooks/git (HMAC) | webhook: signature | 201/202/401/404 |
| POST /builds, GET build/logs?cursor | manage | 201/200/404/422 |
| POST /deployments (409 if busy), GET, POST rollback | manage | 200/201/404/409/422/502 |
| POST /domains, verify (dns|manual), routes (verified only) | manage | 201/200/404/422 |
| POST /services (postgres\|redis), GET | manage | 201/422 |
| POST /backups, /restores (separate target), GET /operations | manage | 200/201/404/422 |
