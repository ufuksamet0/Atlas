# PRD — Atlas
Mission: self-hosted deployment control plane. Users: technical evaluators, early adopters.
Demo (<3min, no paid creds): enroll node → claim+heartbeat → project/env → build fixture (docker or deterministic) → deploy v1 healthy → deploy v2 → rollback v1 → bad-image deploy fails (old kept) → backup → restore to separate verified target.
Functional now: enrollment+rotation (mTLS handshake queued), work polling/reporting, HMAC webhooks, deterministic + docker builds with provenance, serialized per-env deploys, readiness-gated switching, verified domains (DNS attempt + manual), templated services, checksum backups + separate-target restore, audit.
Deferred: mTLS handshake, Traefik, Prometheus, K3s, WireGuard, S3, OIDC. Licenses: Go BSD-3, chi MIT, Next.js MIT, Postgres Licence.
