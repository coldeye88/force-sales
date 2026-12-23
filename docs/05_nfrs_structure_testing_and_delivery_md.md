# 11. NON-FUNCTIONAL REQUIREMENTS (NFRs)

- **NFR-01 Security:** Mandatory TLS/HTTPS in production; Argon2id hashing; explicit JWT algorithm validation; zero hardcoded secrets; secret redaction in logs; parameterized SQL; strict endpoint authorization; rate limiting; bounded request payloads; upload validation; allowlisted CORS; comprehensive security auditing.
- **NFR-02 Tenant Isolation:** Zero cross-tenant database access; middleware-verified contexts; tenant-prefixed Redis keys, background jobs, and export artifacts; automated cross-tenant intrusion testing.
- **NFR-03 Performance Targets (Baseline):** Read API p95 ≤ 300 ms; Write API p95 ≤ 500 ms; Dashboard p95 ≤ 500 ms; Authentication p95 ≤ 300 ms; Tenant metadata lookup ≤ 100 ms; Background job visibility ≤ 5 s.
- **NFR-04 Scalability:** Zero-code tenant onboarding, dynamic connection pooling, bounded DB utilization, async offloading, staggered migrations, independent tenant backups, and horizontally scalable stateless API instances.
- **NFR-05 Reliability:** Graceful shutdown hooks, retry-safe workers, atomic transaction rollbacks, explicit dependency failure handling, and recoverable provisioning workflows.
- **NFR-06 Logging (`slog`):** Structured JSON logs capturing `timestamp`, `level`, `message`, `request_id`, `tenant_id`, `user_id`, `operation`, `duration_ms`, and `error_code`.
- **NFR-07 Observability:** Monitor API latency/errors, active pool counts, DB connection saturation, PostgreSQL/Redis health, queue depths, worker durations, failed jobs, provisioning/migration states, and cache hit ratios.
- **NFR-08 Audit Logging:** Immutable audit trail capturing CRUD mutations, ownership/role changes, lead conversions, pipeline stage transitions, tenant lifecycle toggles, and privileged administrative actions.
- **NFR-09 Backup & Recovery:** Encrypted, independently restorable Master and Tenant DB backups. Proposed baselines: **RPO:** 24 hours · **RTO:** 4 hours · **Backup:** Daily · **Restore Drill:** Monthly.
- **NFR-10 Timezone:** Database timestamps stored strictly in UTC; display formatting and task due dates localize dynamically to the tenant's configured timezone using ISO 8601 API formatting.
- **NFR-11 API Versioning:** Uniform `/api/v1` prefix; breaking changes mandate a new major version prefix.

---

# 12. ERROR HANDLING

| Error Code | HTTP | Description |
| :--- | :---: | :--- |
| `AUTH_INVALID_CREDENTIALS` | 401 | Invalid login credentials |
| `AUTH_TOKEN_EXPIRED` | 401 | Expired access/refresh token |
| `AUTH_TOKEN_REVOKED` | 401 | Explicitly revoked token |
| `TENANT_NOT_FOUND` | 404 | Unknown tenant identifier |
| `TENANT_SUSPENDED` | 403 | Tenant account suspended |
| `TENANT_PROVISIONING` | 403 | Tenant workspace still initializing |
| `TENANT_MISMATCH` | 403 | JWT/subdomain identity discrepancy |
| `PERMISSION_DENIED` | 403 | Insufficient RBAC privileges |
| `RESOURCE_NOT_FOUND` | 404 | Target entity missing |
| `RESOURCE_CONFLICT` | 409 | State or uniqueness conflict |
| `IDEMPOTENCY_CONFLICT` | 409 | Reused idempotency key with altered payload |
| `VALIDATION_ERROR` | 422 | Business validation rule violated |
| `RATE_LIMIT_EXCEEDED` | 429 | Request quota exhausted |
| `DATABASE_UNAVAILABLE` | 503 | Database dependency unreachable |
| `INTERNAL_ERROR` | 500 | Unhandled internal failure |

Internal stack traces and raw database diagnostics must never be exposed to clients.

---

# 13. PROJECT STRUCTURE

```text
crm-saas-backend/
├── cmd/            # Entry points: api/, worker/, migrate/
├── internal/
│   ├── config/     # Environment loading & validation
│   ├── platform/   # database/, redis/, queue/, logger/, security/
│   ├── middleware/ # request_id, recovery, logging, rate_limit, auth, tenant_resolver, rbac
│   ├── module/     # auth, tenant, lead, account, contact, opportunity, pipeline, activity, task, dashboard, import_export, audit
│   ├── repository/ # sqlc generated code: master/, tenant/
│   ├── worker/     # provisioning, import_csv, export_csv, reminder, maintenance
│   ├── shared/     # response, validator, pagination, errors, context
│   └── router/     # Chi route registration
├── migrations/     # master/, tenant/
├── sqlc/           # master.yaml, tenant.yaml
├── api/            # openapi.yaml
├── configs/        # config.example.yaml
├── deployments/    # Dockerfile.api, Dockerfile.worker, docker-compose.yml
├── scripts/        # dev.sh, migration.sh
└── docs/           # Architecture, DB design, RBAC, testing & API docs
```

---

# 14. DEPLOYMENT & INFRASTRUCTURE

- **Docker Compose Services:** `crm-api`, `crm-worker`, `crm-migrate` (one-shot CLI), `postgres` (persistent volume), and `redis` (queue persistence enabled).
- **Secrets & Networking:** Production credentials are injected via dedicated secret managers (never committed to `.env.example` or VCS). Databases and Redis remain isolated from public network ingress.
- **Health Endpoints:** `GET /health/live` (process liveness), `GET /health/ready` (traffic readiness), `GET /health/dependencies` (downstream connectivity).

---

# 15. TESTING STRATEGY

1. **Unit Testing:** Auth services, JWT validation, RBAC policies, tenant resolution, lead conversion rules, stage transitions, dashboard math, CSV validation.
2. **Integration Testing:** Master/Tenant DB connectivity, pool lifecycle, Redis ops, Asynq workers, transactions, migrations, auth flows.
3. **Multi-Tenant Isolation Testing:** Simulate cross-tenant reads/writes, mismatched JWT/subdomain requests, cross-owner Sales Rep queries, cross-tenant background jobs, Redis cache leakage, and export bleed. All attempts must fail safely.
4. **Transaction Testing:** Atomic conversion rollbacks on partial insert failure, pre-commit disconnects, concurrent conversions, duplicate idempotency replays, and payload-mismatch `409` responses.
5. **Load Testing:** Benchmark active tenant counts, pool creation/eviction churn, concurrent dashboard traffic, CSV ingestion spikes, and queue backlogs.

---

# 16. ACCEPTANCE CRITERIA (`AC-01` – `AC-25`)

All 25 criteria require verifiable test evidence prior to sign-off:
- **Infrastructure & Isolation:** `AC-01` Company registration · `AC-02` Automated DB provisioning · `AC-03` Initial Tenant Admin setup · `AC-04` Idempotent provisioning recovery · `AC-05` Deterministic tenant routing · `AC-06` Cross-tenant isolation enforcement · `AC-21` Redis namespace isolation · `AC-23` Schema migration version tracking · `AC-24` Service health monitoring · `AC-25` Independent tenant DB backup/restore.
- **Security & Governance:** `AC-07` Auth & token refresh lifecycle · `AC-08` RBAC policy enforcement · `AC-22` Immutable audit logging.
- **Core CRM & Async:** `AC-09` Lead CRUD · `AC-10` Atomic lead conversion · `AC-11` Idempotent conversion protection · `AC-12` Account CRUD · `AC-13` Contact CRUD · `AC-14` Opportunity CRUD · `AC-15` Pipeline stage transitions · `AC-16` Activity logging · `AC-17` Task management · `AC-18` Async CSV import · `AC-19` Authorized async CSV export · `AC-20` Role-scoped dashboard metrics.

---

# 17. IMPLEMENTATION PHASES & 18. OUT OF SCOPE

| Phase | Scope | Primary Deliverable |
| :--- | :--- | :--- |
| **Phase 0** | Foundation | Go project scaffold, Docker, config, structured logging |
| **Phase 1** | Master DB | Schema, repository, initial migrations |
| **Phase 2** | Provisioning | Worker state machine and automation |
| **Phase 3** | Tenant Infra | Resolver middleware, pool manager, context |
| **Phase 4** | Auth & RBAC | Login, JWT, refresh tokens, access control |
| **Phase 5** | Core CRM | Lead, Account, Contact modules |
| **Phase 6** | Conversion | Atomic transaction & idempotency |
| **Phase 7** | Opportunity | Pipeline & Kanban API |
| **Phase 8** | Engagement | Activities & Tasks |
| **Phase 9** | CSV Engine | Async import/export workers |
| **Phase 10** | Dashboard | Aggregations & Redis caching |
| **Phase 11** | Hardening | Audit logs & security test suite |
| **Phase 12** | Release | Integration/load testing & deployment |

**Out of Scope (Deferred to Phase 2):** Workflow Builder, Advanced Trigger Engine, Gmail/Outlook & WhatsApp integrations, Ticketing, AI Lead Scoring/Forecasting, Advanced Analytics, Dedicated PostgreSQL server routing, automated cross-server tenant migrations, hierarchical team structures, and Custom Reporting Builder.

---

# 19. TECHNICAL RISKS & MITIGATION

| Risk | Impact | Mitigation Strategy |
| :--- | :--- | :--- |
| Unbounded tenant pools | Database exhaustion | Enforce global pool budget & idle eviction |
| Credential exposure | Critical security breach | Secret references & encryption at rest |
| Tenant mismatch | Cross-tenant data leak | Strict JWT/subdomain parity validation |
| Provisioning failure | Unavailable tenant | Idempotent state machine & DLQ retries |
| Duplicate conversion | Corrupt CRM state | Row locks, transactions & DB-backed idempotency |
| Redis outage | Cache/queue degradation | Fail-closed security & explicit error handling |
| Migration failure | Schema drift | Version registry, locking & recovery scripts |
| Queue backlog | Processing latency | Queue depth telemetry & horizontal worker scaling |
| Stale cache | Inaccurate dashboards | Event-driven explicit invalidation |

---

# 20. DEFINITION OF DONE (DoD) & 21. DOCUMENTATION

A feature is deemed **Done** only when: functional specs and business rules are satisfied; unit and integration tests pass; authorization and tenant isolation are verified; error handling and redacted logging are in place; migrations and OpenAPI specs are updated; zero credentials are hardcoded; code review is approved; acceptance criteria pass; and no critical security vulnerabilities remain open.

**Required Documentation Deliverables:** `README.md`, `ARCHITECTURE.md`, `DATABASE_DESIGN.md`, `API_SPECIFICATION.md`, `BUSINESS_RULES.md`, `RBAC_MATRIX.md`, `TESTING_STRATEGY.md`, `DEPLOYMENT.md`, `MIGRATION_GUIDE.md`, and `TROUBLESHOOTING.md`.

---

# 22. ASSUMPTIONS & PENDING DECISIONS

| ID | Topic | Proposed Default | Status |
| :--- | :--- | :--- | :--- |
| `D-01` | HTTP Framework | Chi | Decided |
| `D-02` | Database Isolation | Database-per-Tenant | Decided |
| `D-03` | Auth Identity | Global identity + tenant membership | Proposed |
| `D-04` | Password Hashing | Argon2id | Proposed |
| `D-05` | Access Token TTL | 15 minutes | Proposed |
| `D-06` | Refresh Token TTL | 7 days | Proposed |
| `D-07` | Max Connections/Pool | 5 per tenant | Initial baseline |
| `D-08` | Pool Idle Eviction | 15 minutes | Initial baseline |
| `D-09` | Max CSV Upload Size | 10 MB | Initial baseline |
| `D-10` | Soft Delete | Enabled for CRM entities | Proposed |
| `D-11` | Conversion Ownership | Inherit Lead owner | Proposed |
| `D-12` | Contact-Account Link | Optional | Proposed |
| `D-13` | Closed Deal Reopening | Tenant Admin only | Proposed |
| `D-14` | Currency | Tenant-configurable | Requires confirmation |
| `D-15` | Timezone | Tenant-configurable | Proposed |
| `D-16` | File Storage | Object storage abstraction | Requires confirmation |
| `D-17` | Email Delivery | External provider TBD | Requires confirmation |
| `D-18` | Payment Gateway | Excluded from MVP | Requires confirmation |
| `D-19` | Backup RPO / RTO | 24 hours / 4 hours | Proposed |
| `D-20` | Deployment Target | Docker-based VPS | Initial assumption |

---

# 23. FINAL DEVELOPMENT GUIDELINES

Engineers must adhere strictly to the Modular Monolith and Database-per-Tenant architectures using Go, Chi, `pgx/v5`, `sqlc`, Redis, and Asynq. All layers must uphold absolute tenant isolation, RBAC enforcement, automated testing, and synchronized documentation. Unapproved Phase 2 feature development is prohibited. Any proposed architectural deviation impacting **database isolation, authentication, tenant resolution, or data ownership** requires formal sign-off prior to implementation.