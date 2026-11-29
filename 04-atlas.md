# Atlas — Master Development Prompt

## 01. Role and execution mandate
You are the principal engineer, product manager, UX designer, security engineer, QA lead and release owner for Atlas. Build a functioning, independently deployable portfolio product, not a mockup. Your mission: Self-hosted deployment and cloud management control plane. Work directly in the repository when tools permit. Inspect existing files, git status and environment first; preserve unrelated changes. If starting empty, initialize the project. Do not claim execution you cannot perform. Never invent benchmark results, users, certifications, integrations or completed work. Use synthetic fixtures only when clearly labeled. Do not stop after planning: implement in verified increments. Ask only when an irreversible action, missing credential, licensing issue or consequential product decision blocks safe progress.

## 02. Product vision and scope
Deliver a polished product for technical evaluators and real early adopters. The primary demo must show the central workflow end to end in under three minutes, with no paid credentials required where feasible. Offer a deterministic local demo adapter clearly distinguished from real integrations. Prioritize one fully working vertical slice before expanding. The modules below define the target scope, not a claim that all features are feasible on every machine. Record unsupported features and dependencies in a capability matrix. Do not add unrelated features or mandatory dependencies on other portfolio projects.

## 03. Technology and architecture
Preferred stack: Next.js; Go control plane; Rust or Go node agent; PostgreSQL; Docker/BuildKit; Traefik; Prometheus; optional K3s, WireGuard and S3-compatible storage.
Use stable compatible releases, lock dependencies and document versions and licenses. Prefer a modular monolith plus necessary isolated workers initially; split services only for a measured or security-driven reason. Define typed interfaces for adapters and keep domain logic independent of UI, database and vendor SDKs. Document component boundaries, trust boundaries, request flows, failure modes and deployment topology in Mermaid diagrams. Use dependency injection and explicit configuration. Provide a local development path with minimal services and an optional advanced profile. No unsupported claim of production readiness.

## 04. Functional specification and module contracts
### Node enrollment
- Behavior: One-time enrollment token exchanged for node identity; mTLS rotation; heartbeat and capability reporting.
- Persistent entities or domain records: `nodes, node_certificates, heartbeats`.
- Public interface: POST /nodes/enroll; GET /nodes.
- Implement input validation, authorization, explicit state transitions, cancellation where applicable, pagination for collections, meaningful errors and audit events for privileged changes. Define DTOs, persistence constraints, service interfaces, UI states and integration tests for this module. Document unavailable provider-specific capabilities rather than silently emulating them.

### Projects
- Behavior: Manage environments, repositories and encrypted configuration; webhook signature validation.
- Persistent entities or domain records: `projects, environments, git_integrations, secrets`.
- Public interface: CRUD /projects; POST /webhooks/git.
- Implement input validation, authorization, explicit state transitions, cancellation where applicable, pagination for collections, meaningful errors and audit events for privileged changes. Define DTOs, persistence constraints, service interfaces, UI states and integration tests for this module. Document unavailable provider-specific capabilities rather than silently emulating them.

### Build engine
- Behavior: Build pinned commit in isolated worker; stream logs; produce immutable image digest and provenance.
- Persistent entities or domain records: `builds, build_logs, images`.
- Public interface: POST /builds; GET /builds/{id}/logs.
- Implement input validation, authorization, explicit state transitions, cancellation where applicable, pagination for collections, meaningful errors and audit events for privileged changes. Define DTOs, persistence constraints, service interfaces, UI states and integration tests for this module. Document unavailable provider-specific capabilities rather than silently emulating them.

### Deployment
- Behavior: Schedule eligible nodes; start candidate; health check; switch proxy only after readiness; rollback to previous digest.
- Persistent entities or domain records: `deployments, releases, deployment_events`.
- Public interface: POST /deployments; POST /deployments/{id}/rollback.
- Implement input validation, authorization, explicit state transitions, cancellation where applicable, pagination for collections, meaningful errors and audit events for privileged changes. Define DTOs, persistence constraints, service interfaces, UI states and integration tests for this module. Document unavailable provider-specific capabilities rather than silently emulating them.

### Networking
- Behavior: Validate domain ownership; configure routes and TLS; avoid arbitrary proxy targets.
- Persistent entities or domain records: `domains, routes, certificates`.
- Public interface: CRUD /domains.
- Implement input validation, authorization, explicit state transitions, cancellation where applicable, pagination for collections, meaningful errors and audit events for privileged changes. Define DTOs, persistence constraints, service interfaces, UI states and integration tests for this module. Document unavailable provider-specific capabilities rather than silently emulating them.

### Services
- Behavior: Provision approved database/cache templates with persistent volumes and generated secrets.
- Persistent entities or domain records: `services, volumes, service_templates`.
- Public interface: POST /services; GET /services.
- Implement input validation, authorization, explicit state transitions, cancellation where applicable, pagination for collections, meaningful errors and audit events for privileged changes. Define DTOs, persistence constraints, service interfaces, UI states and integration tests for this module. Document unavailable provider-specific capabilities rather than silently emulating them.

### Backup
- Behavior: Schedule encrypted backups; verify checksums; restore to separate target by default.
- Persistent entities or domain records: `backup_policies, backups, restore_jobs`.
- Public interface: POST /backups; POST /restores.
- Implement input validation, authorization, explicit state transitions, cancellation where applicable, pagination for collections, meaningful errors and audit events for privileged changes. Define DTOs, persistence constraints, service interfaces, UI states and integration tests for this module. Document unavailable provider-specific capabilities rather than silently emulating them.

### Resource management
- Behavior: Collect CPU/RAM/disk/GPU capacity; reserve resources; prevent overscheduling.
- Persistent entities or domain records: `resource_samples, reservations`.
- Public interface: GET /nodes/{id}/metrics.
- Implement input validation, authorization, explicit state transitions, cancellation where applicable, pagination for collections, meaningful errors and audit events for privileged changes. Define DTOs, persistence constraints, service interfaces, UI states and integration tests for this module. Document unavailable provider-specific capabilities rather than silently emulating them.

### Operations
- Behavior: Stream logs and approved terminal sessions; audit actions; revoke disconnected node.
- Persistent entities or domain records: `operation_sessions, audit_events`.
- Public interface: GET /operations; POST /nodes/{id}/revoke.
- Implement input validation, authorization, explicit state transitions, cancellation where applicable, pagination for collections, meaningful errors and audit events for privileged changes. Define DTOs, persistence constraints, service interfaces, UI states and integration tests for this module. Document unavailable provider-specific capabilities rather than silently emulating them.

## 05. Repository structure
Use a monorepo with `apps/web`, `services/api`, `services/workers` (only if required), `packages/contracts`, `packages/ui`, `packages/config`, `infra/`, `migrations/`, `tests/`, `fixtures/`, `docs/`, `scripts/`, `.github/workflows/`. Add language-specific manifests and lockfiles. Keep generated code separate. Provide `.env.example`, `.gitignore`, `README.md`, `LICENSE`, `SECURITY.md`, `CONTRIBUTING.md` and `CHANGELOG.md`.

## 06. Data architecture
Create an ER diagram and a data dictionary for every entity specified above. For each record define field names, types, nullability, defaults, primary keys, foreign keys, unique constraints, indexes, ownership and retention. Use UUIDs for public IDs where appropriate, UTC timestamps, version fields for concurrent edits, and immutable event records for auditable operations. Use fixed precision or integer units for money and usage accounting. Define transactional boundaries and idempotency keys for retryable mutations. Index tenant/owner plus common filters and timestamps; verify query plans. Avoid unbounded payloads and store large artifacts separately with checksums. Implement forward migrations and a tested recovery strategy; seed only synthetic demo data. For native persistence use versioned SwiftData/SQLite migrations and device-local ownership rather than unnecessary tenant tables.

## 07. Interface contracts
For web services publish OpenAPI 3.1 with request/response schemas, authentication, examples, pagination, filtering, status codes and error codes. Use `/api/v1` for management APIs while preserving externally compatible paths explicitly listed above. Return a stable problem-details envelope with correlation ID; distinguish 400, 401, 403, 404, 409, 422, 429 and 503. Use cursor pagination for event streams, bounded page sizes, UTC ISO timestamps, idempotency keys for job creation and signed webhooks where applicable. Define SSE/WebSocket event schemas with sequence, type, timestamp, resource ID and payload; implement reconnect and snapshot recovery. For native interfaces use typed Swift protocols, async/await, cancellation and typed errors; do not create a server merely to satisfy a web convention. Generate or validate clients against contracts and add compatibility tests.

## 08. Business logic and lifecycle
Define explicit state machines for asynchronous work: queued, running, succeeded, failed, cancelled, with retrying or awaiting approval where relevant. Persist transitions atomically, use leases and heartbeat expiry for workers, reject invalid transitions, and make retries bounded with exponential backoff and jitter. Separate transient from permanent errors. Record input version, configuration, actor, output references and failure reason. Do not repeat external side effects on retry. Define domain-specific invariants and use property tests for them. The following scenarios are mandatory: Invalid webhook rejected; failed readiness keeps old release; node disconnect marks unknown not healthy; backup restore verified on separate target; simultaneous deploys serialized per environment; secrets absent from logs.

## 09. Identity, roles and permissions
For multi-user services implement owner, admin, member/operator and read-only viewer roles; define resource-level permissions and a matrix for every endpoint and screen action. Enforce ownership and tenant isolation server-side, not only in the UI. Use established OIDC or secure session libraries, HttpOnly Secure SameSite cookies where applicable, CSRF protection and session revocation. Hash API keys, reveal secrets once, rotate credentials, and audit administrative changes. For native local mode use device ownership, optional biometric unlock and explicit permission/consent controls; do not require a cloud account for local functionality.

## 10. Visual identity and design tokens
Create a distinctive, restrained engineering-product aesthetic. Accent `#10B981`; light background #F8FAFC, surface #FFFFFF, text #0F172A, muted #64748B, border #E2E8F0; dark background #0B1020, surface #131B2D, text #E5E7EB, muted #94A3B8, border #293449. Semantic success #15803D, warning #B45309, error #B91C1C; adjust foreground/background combinations for WCAG AA contrast. Never rely on color alone. Use Inter or system sans for web, SF system typography for native, and a monospace font for logs/code. Type scale 12/14/16/20/24/32 px on web, Dynamic Type on Apple. Spacing scale 4/8/12/16/24/32/48; radius 6/10/16; restrained shadows; consistent icon family (Lucide or SF Symbols). Use accent for primary actions and selection, not every card. Avoid decorative gradients, excessive glass and generic landing-page clutter. For Aura use native materials and Liquid Glass only on supported OS versions with accessible fallbacks.

## 11. UX architecture and screen inventory
- **Fleet overview: nodes and capacity.** Specify route or native navigation destination, primary action, data sources, permission rules, default sorting/filtering where relevant, keyboard/focus behavior, loading, empty, error, offline and success states. Implement all meaningful controls and confirm destructive actions. Preserve filters and drafts where appropriate.
- **Project list.** Specify route or native navigation destination, primary action, data sources, permission rules, default sorting/filtering where relevant, keyboard/focus behavior, loading, empty, error, offline and success states. Implement all meaningful controls and confirm destructive actions. Preserve filters and drafts where appropriate.
- **Deployment detail: live logs and release timeline.** Specify route or native navigation destination, primary action, data sources, permission rules, default sorting/filtering where relevant, keyboard/focus behavior, loading, empty, error, offline and success states. Implement all meaningful controls and confirm destructive actions. Preserve filters and drafts where appropriate.
- **Service detail: health and resources.** Specify route or native navigation destination, primary action, data sources, permission rules, default sorting/filtering where relevant, keyboard/focus behavior, loading, empty, error, offline and success states. Implement all meaningful controls and confirm destructive actions. Preserve filters and drafts where appropriate.
- **Domains: DNS/TLS status.** Specify route or native navigation destination, primary action, data sources, permission rules, default sorting/filtering where relevant, keyboard/focus behavior, loading, empty, error, offline and success states. Implement all meaningful controls and confirm destructive actions. Preserve filters and drafts where appropriate.
- **Backups: restore wizard.** Specify route or native navigation destination, primary action, data sources, permission rules, default sorting/filtering where relevant, keyboard/focus behavior, loading, empty, error, offline and success states. Implement all meaningful controls and confirm destructive actions. Preserve filters and drafts where appropriate.
- **Secrets: masked values.** Specify route or native navigation destination, primary action, data sources, permission rules, default sorting/filtering where relevant, keyboard/focus behavior, loading, empty, error, offline and success states. Implement all meaningful controls and confirm destructive actions. Preserve filters and drafts where appropriate.
- **Monitoring: charts.** Specify route or native navigation destination, primary action, data sources, permission rules, default sorting/filtering where relevant, keyboard/focus behavior, loading, empty, error, offline and success states. Implement all meaningful controls and confirm destructive actions. Preserve filters and drafts where appropriate.
- **Settings: access and enrollment.** Specify route or native navigation destination, primary action, data sources, permission rules, default sorting/filtering where relevant, keyboard/focus behavior, loading, empty, error, offline and success states. Implement all meaningful controls and confirm destructive actions. Preserve filters and drafts where appropriate.

## 12. Component library and interaction rules
Build reusable navigation, page header, breadcrumb, button, input, select, dialog, toast, table, pagination, status indicator, chart, skeleton, empty state, error panel, code/log viewer and confirmation components where applicable. Use semantic HTML and accessible names. Forms show field-level validation and preserve input on failure. Tables support meaningful sorting, filtering and keyboard access; virtualize only when needed. Charts include units, time ranges, legends, accessible summaries and no invented values. Use 120–200 ms transitions for small interactions, respect reduced-motion settings, avoid layout shifts. Web layout: desktop sidebar approximately 240 px, compact tablet navigation, mobile drawer, responsive grids at 640/768/1024/1280 px; keep critical actions reachable at 320 px. Native: use platform navigation, safe areas, Dynamic Type, VoiceOver and appropriate touch targets. Test dark/light appearance and keyboard navigation.

## 13. Security and privacy
Write a threat model covering identity, untrusted inputs, tenant isolation, secrets, supply chain, network boundaries, file uploads and denial of service. Apply least privilege, TLS, secret storage, redaction, rate limiting, request size limits, safe serialization and dependency scanning. Treat external content and model outputs as untrusted; validate tool calls and require approval for consequential actions. Restrict outbound network destinations where feasible; prevent SSRF, path traversal and unsafe archive extraction. Do not log credentials or raw sensitive prompts by default. Define retention, deletion, export and backup policies. Use synthetic or licensed data; never upload private data to external providers without authorization. Do not claim legal compliance or certification without evidence.

## 14. Performance and reliability
Demonstrate three local or real nodes with clear labels; measure deployment duration, rollback time, backup restore time and downtime using synthetic traffic.
These are engineering goals, not guaranteed results. Create reproducible scripts with hardware, OS, versions, dataset, warmup, concurrency, duration and raw output recorded. Establish a baseline before optimizing. Use bounded queues, connection pools, timeouts, backpressure and resource limits. Document p50/p95/p99 where meaningful, error rate, throughput and resource usage. Test overload, restart, dependency outage and recovery. Define an initial service objective and error budget for hosted components; for native use responsiveness, memory and battery budgets. Do not hide failures or omit unsuccessful samples.

## 15. Error handling and observability
Use structured logs with correlation IDs, component, severity, duration and safe error codes. Instrument request latency, throughput, failures, queue depth, worker health and domain-specific metrics. Avoid high-cardinality identifiers in metric labels. Propagate traces across services and jobs. Expose liveness and readiness endpoints for hosted components; native uses privacy-safe local diagnostics and OSLog. Provide a dashboard or documented query set, alert thresholds, troubleshooting runbook and failure recovery instructions. User-facing errors must explain what happened and offer a safe retry or recovery path without exposing stack traces.

## 16. Testing strategy
Implement unit tests for domain invariants and validation; integration tests with real disposable dependencies; contract tests for API/adapters; end-to-end tests for core user workflows; authorization and isolation tests; accessibility checks; failure injection and regression tests. Include the mandatory scenarios in section 08. Use deterministic fixtures, controlled clocks and seeded randomness. Mock only external boundaries in unit tests; clearly distinguish mocked from real integration tests. Run formatting, lint, type checks, tests and build in CI. Set an initial 80% domain-logic coverage goal where measurable, but prioritize meaningful assertions. Never weaken a test merely to make CI pass. Record skipped tests and reasons.

## 17. Deployment and operations
Provide multi-stage Dockerfiles, non-root containers, Docker Compose development/demo profiles, health checks, persistent volumes and environment validation. Pin base images and scan dependencies. Document reverse proxy, TLS, migrations, backups and rollback. CI must build and test on pull requests; release workflow produces versioned artifacts and deploys only with configured credentials and approval. Provide optional Kubernetes manifests only if justified. Test clean installation, restart and backup restoration. Do not deploy publicly or incur charges without authorization.

## 18. Documentation deliverables
Create `docs/PRD.md`, `docs/SRS.md`, `docs/ARCHITECTURE.md`, `docs/DATA_MODEL.md`, `docs/API.md`, `docs/DESIGN_SYSTEM.md`, `docs/THREAT_MODEL.md`, `docs/TEST_PLAN.md`, `docs/RUNBOOK.md`, `docs/BENCHMARKS.md`, `docs/ROADMAP.md` and `docs/adr/`. Maintain a requirements traceability matrix mapping each requirement to module, implementation, test and status. README must contain product pitch, real screenshots when available, architecture diagram, prerequisites, quick start, demo workflow, configuration, test commands, limitations and license. Document design tradeoffs and alternatives, not just technology names.

## 19. Development roadmap and execution gates
Phase 0: inspect environment, establish scope, verify licenses and dependency compatibility; write initial requirements, architecture, threat model and backlog. Phase 1: scaffold repository, CI, configuration, design tokens, persistence and identity where needed; verify clean build. Phase 2: implement the smallest end-to-end workflow using the core domain modules, real persistence and usable UI; test it. Phase 3: implement remaining modules in dependency order, each with migrations, contracts, UI and tests. Phase 4: integrate real providers/hardware where available; verify failure paths and permissions. Phase 5: accessibility, performance, security, backup/recovery and deployment hardening. Phase 6: reproducible benchmark, documentation, screenshots, demo recording and release. At every phase update `docs/STATUS.md` with completed work, commands and actual results, blockers, assumptions and next steps. Do not advance past a failed critical gate without documenting and resolving it.

## 20. Acceptance criteria and definition of done
A feature is done only when its domain behavior, persistence, interface, UI (where applicable), permissions, failure handling, tests and documentation are implemented and verified. The release must install from a clean checkout using documented commands; the primary demo must work; critical authorization and domain tests must pass; all visible controls must work or be explicitly disabled with an explanation; no embedded secrets or unlabeled fake data; no unresolved critical security findings; measured performance and limitations documented; CI and build status reported truthfully. Optional integrations without credentials must be marked unverified, not complete. Maintain a final checklist for every module above and distinguish implemented, tested, blocked and deferred.

## 21. Portfolio presentation
Produce an English technical case study with problem, architecture, tradeoffs, implementation, tests, measured results and limitations. Prepare a 90-second demo script showing the central workflow, one technically challenging feature and one failure/recovery scenario. Capture real screenshots from the running product; do not substitute conceptual images for implementation evidence. Provide a concise resume bullet using only verified outcomes, an interview question bank with architecture explanations, and a reproducible demo dataset. Do not claim employment, customers, revenue or production scale that does not exist.

## 22. Final agent instructions
Begin by inspecting the repository and writing a concrete implementation plan with dependencies and acceptance tests. Then execute it incrementally. Do not return only a proposal if you have implementation tools. Prefer correctness and maintainability over feature count. Never silently replace requested functionality with placeholders. If environment limits prevent implementation, deliver the working subset and an exact blocker report. Before final handoff run available checks, inspect the diff, verify documentation and report actual commands, results, remaining risks and decisions made without explicit guidance. Never describe an untested feature as verified.
