# ARCHITECTURE — Atlas
```mermaid
flowchart LR
  UI[Next.js] --> GW[Go control plane :8090]
  AG[Go agent] -->|enroll/heartbeat/work/report| GW
  CLI[demo.sh] --> GW
  GW --> BLD[build: docker | deterministic]
  GW --> DEP[schedule → candidate → probe → switch|keep → rollback]
  GW --> NET[domain verify → routes]
  GW --> SVC[service templates]
  GW --> BAK[tgz + sha256 → separate-target restore]
  GW --> MEM[(memory live)] -.-> PG[(Postgres advanced)]
```
Trust: internet → GW (keys/scopes, HMAC webhooks, audit) → Docker daemon (constrained images) → nodes via tokens. No host docker socket in API sandbox paths; secrets AES-GCM, never logged.
Tradeoffs: active-digest pointer + readiness instead of Traefik (queued); per-env mutex instead of distributed lock (single control plane); deterministic digests when no daemon.
