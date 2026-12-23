# Tasks: Multi-Tenant SaaS CRM Platform (Phase 1 MVP)

**Input**: Design documents from `specs/001-multi-tenant-crm/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/openapi.md, quickstart.md

**Tests**: Not requested in the spec. Test tasks are omitted. Validation steps are in `quickstart.md`.

**Organization**: Tasks are grouped by user story so each story can be built and checked on its own.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependency on incomplete tasks)
- **[Story]**: User story label (US1 to US7)

## Path Conventions

Paths follow the proposed structure in `plan.md`: `cmd/`, `internal/`, `migrations/`, `queries/`, `api/openapi/`.

---

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project skeleton and tooling

- [X] T001 Confirm Go version in `go.mod` matches the installed toolchain and set module path in `go.mod`
- [X] T002 Create directory layout `cmd/api/`, `cmd/worker/`, `internal/`, `migrations/master/`, `migrations/tenant/`, `queries/`, `api/openapi/`, `tests/` per `plan.md`
- [X] T003 [P] Add dependencies Chi, pgx/v5, sqlc config, Asynq, golang-jwt/jwt/v5 in `go.mod`
- [X] T004 [P] Create sqlc configuration in `sqlc.yaml` targeting `queries/` and `internal/db/`
- [X] T005 [P] Create config loader with environment variables in `internal/config/config.go`
- [X] T006 [P] Create structured logger with secret redaction in `internal/logging/logger.go`
- [X] T007 [P] Create `.env.example` listing local PostgreSQL and Redis settings in `.env.example`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that every user story needs. Must finish before any story starts.

- [X] T008 Create master database migration for `tenants`, `plans`, `subscriptions`, `global_users`, `tenant_memberships`, `provisioning_jobs` in `migrations/master/0001_init.up.sql` (matches `docs/02` 3.2)
- [X] T009 Create master database migration rollback in `migrations/master/0001_init.down.sql`
- [X] T010 [P] Create master DB repository and sqlc queries in `queries/master.sql`
- [X] T011 Implement master DB connection pool in `internal/db/master.go`
- [X] T012 [P] Implement Redis client and key builder with tenant namespace in `internal/cache/redis.go`
- [X] T013 Implement tenant pool manager (max 5 conns per tenant, idle eviction 15 min, global budget, singleflight) in `internal/tenant/pool_manager.go`
- [X] T014 Implement tenant metadata cache in `internal/tenant/metadata_cache.go`
- [X] T015 Implement tenant resolution middleware (JWT tenant_id parity with subdomain, ACTIVE status check, reject mismatches) in `internal/tenant/resolver.go`
- [X] T016 Implement `TenantContext` injection helpers in `internal/tenant/context.go`
- [X] T017 Implement tenant database migration runner with per-tenant schema version tracking in `internal/migrate/tenant.go`
- [X] T018 Create tenant database base migration (roles, `schema_migrations` table) in `migrations/tenant/0001_base.up.sql` and `migrations/tenant/0001_base.down.sql`
- [X] T019 Implement RBAC policy engine with Super Admin, Tenant Admin, and Sales Rep rules from `docs/02` 5.2 in `internal/auth/rbac.go`
- [X] T020 Implement Argon2id password hashing in `internal/auth/password.go`
- [X] T021 Implement JWT issue/verify with 15 minute access TTL and 7 day refresh TTL in `internal/auth/jwt.go`
- [X] T022 Implement auth middleware (Bearer token validation, identity into context) in `internal/auth/middleware.go`
- [X] T023 Implement standard response envelopes and error mapping per `docs/04` 8.1 in `internal/httpx/response.go`
- [X] T024 Implement Chi router setup, middleware chain, and health endpoint in `internal/httpx/router.go`
- [X] T025 Implement immutable audit log writer in `internal/audit/audit.go`
- [X] T026 Create tenant audit table migration in `migrations/tenant/0002_audit.up.sql` and `migrations/tenant/0002_audit.down.sql`
- [X] T027 Implement Asynq client and worker server setup with tenant-scoped payloads in `internal/jobs/asynq.go`
- [X] T028 Implement API entrypoint in `cmd/api/main.go`
- [X] T029 Implement worker entrypoint in `cmd/worker/main.go`

**Checkpoint**: Foundation ready. User stories may start.

---

## Phase 3: User Story 1 - Company Self-Service Onboarding (Priority: P1) MVP

**Goal**: A company registers, gets an isolated workspace, and its admin can sign in.

**Independent Test**: Register a company with an admin email, wait for provisioning, then sign in as the admin. Only that company's data is visible.

- [ ] T030 [US1] Create provisioning job state machine (PENDING, RUNNING, DONE, FAILED; idempotent transitions) in `internal/provisioning/state.go`
- [ ] T031 [US1] Implement tenant database creation named `crm_tenant_{immutable_token}` in `internal/provisioning/create_db.go`
- [ ] T032 [US1] Implement provisioning worker handler with retry-safe steps and DLQ in `internal/provisioning/handler.go`
- [ ] T033 [US1] Implement company registration service (tenant row, admin global user, membership, provisioning job) in `internal/tenant/service.go`
- [ ] T034 [US1] Implement initial Tenant Admin setup inside the new tenant database in `internal/provisioning/admin_setup.go`
- [ ] T035 [US1] Implement `POST /api/v1/tenants/register` handler in `internal/httpx/handlers/tenant_register.go`
- [ ] T036 [US1] Implement `GET /api/v1/tenants/{id}/provisioning-status` handler in `internal/httpx/handlers/tenant_status.go`
- [ ] T037 [US1] Register US1 routes in `internal/httpx/router.go`
- [ ] T038 [US1] Add `provisioning` and `tenant` requests to the OpenAPI document in `api/openapi/openapi.yaml`

**Checkpoint**: US1 works end to end. A new company can register and reach its own workspace.

---

## Phase 4: User Story 2 - Secure Sign-In and Role-Based Access (Priority: P1)

**Goal**: Users sign in, refresh sessions, sign out, and see only what their role allows.

**Independent Test**: Sign in as each role, refresh an expired access token, attempt out-of-scope actions and cross-tenant requests.

- [ ] T039 [US2] Implement login service (global identity lookup, membership check, password verify) in `internal/auth/service.go`
- [ ] T040 [US2] Implement refresh token storage with revocation and rotation in `internal/auth/refresh_store.go`
- [ ] T041 [US2] Implement ownership-scoped record filter used by Sales Rep queries in `internal/auth/ownership.go`
- [ ] T042 [US2] Implement `POST /api/v1/auth/login` handler in `internal/httpx/handlers/auth_login.go`
- [ ] T043 [US2] Implement `POST /api/v1/auth/refresh` handler in `internal/httpx/handlers/auth_refresh.go`
- [ ] T044 [US2] Implement `POST /api/v1/auth/logout` handler in `internal/httpx/handlers/auth_logout.go`
- [ ] T045 [US2] Implement user management endpoints (create, role change, deactivate) in `internal/httpx/handlers/users.go`
- [ ] T046 [US2] Register US2 routes and apply auth plus tenant middleware in `internal/httpx/router.go`

**Checkpoint**: Authentication and RBAC work for all roles.

---

## Phase 5: User Story 3 - Lead Capture and Conversion (Priority: P1)

**Goal**: Reps create and manage leads, then convert them atomically and idempotently.

**Independent Test**: Create a lead, convert it, retry the conversion, and confirm exactly one account, contact, and optional opportunity exist.

- [ ] T047 [P] [US3] Create leads, accounts, contacts, opportunities tenant migration in `migrations/tenant/0003_crm_core.up.sql` and `migrations/tenant/0003_crm_core.down.sql`
- [ ] T048 [P] [US3] Create lead sqlc queries in `queries/leads.sql`
- [ ] T049 [US3] Implement Lead model and validation (required fields, owner, status, source) in `internal/crm/lead/model.go`
- [ ] T050 [US3] Implement Lead repository in `internal/crm/lead/repository.go`
- [ ] T051 [US3] Implement Lead service (create, read, update, soft delete with ownership checks) in `internal/crm/lead/service.go`
- [ ] T052 [US3] Create conversion idempotency key table migration in `migrations/tenant/0004_conversion.up.sql` and `migrations/tenant/0004_conversion.down.sql`
- [ ] T053 [US3] Implement atomic lead conversion transaction (account, contact, optional opportunity, row lock, inherited owner) in `internal/crm/lead/convert.go`
- [ ] T054 [US3] Implement lead HTTP handlers (CRUD and convert) in `internal/httpx/handlers/leads.go`
- [ ] T055 [US3] Register lead routes in `internal/httpx/router.go`

**Checkpoint**: Lead lifecycle and conversion work with no duplicates on retry.

---

## Phase 6: User Story 4 - Accounts, Contacts, and Opportunities Pipeline (Priority: P2)

**Goal**: Manage accounts, contacts, and opportunities; move opportunities across pipeline stages on a board.

**Independent Test**: Create an account, add a contact and an opportunity, move the opportunity stage, and reopen a closed one as a non-admin (must be refused).

- [ ] T056 [P] [US4] Create account, contact, and opportunity repositories in `internal/crm/account/repository.go`, `internal/crm/contact/repository.go`, `internal/crm/opportunity/repository.go`
- [ ] T057 [US4] Implement Account service (CRUD, soft delete, ownership) in `internal/crm/account/service.go`
- [ ] T058 [US4] Implement Contact service (CRUD, optional account link, soft delete) in `internal/crm/contact/service.go`
- [ ] T059 [US4] Implement Opportunity service (CRUD, stage transitions, Tenant Admin-only reopen) in `internal/crm/opportunity/service.go`
- [ ] T060 [US4] Implement pipeline board query grouped by stage in `internal/crm/opportunity/board.go`
- [ ] T061 [US4] Implement account, contact, opportunity HTTP handlers in `internal/httpx/handlers/accounts.go`, `internal/httpx/handlers/contacts.go`, `internal/httpx/handlers/opportunities.go`
- [ ] T062 [US4] Register US4 routes in `internal/httpx/router.go`

**Checkpoint**: Pipeline and related records work with role rules enforced.

---

## Phase 7: User Story 5 - Activity Logging and Follow-up Tasks (Priority: P2)

**Goal**: Log activities against records and manage follow-up tasks.

**Independent Test**: Log an activity and create a task on an account; confirm both appear in the account timeline; complete the task and confirm it leaves the open list.

- [ ] T063 [P] [US5] Create activities and tasks tenant migration in `migrations/tenant/0005_engagement.up.sql` and `migrations/tenant/0005_engagement.down.sql`
- [ ] T064 [US5] Implement Activity model and service (types: call, meeting, note; linked record, author, time) in `internal/crm/activity/service.go`
- [ ] T065 [US5] Implement Task model and service (due date, completion state, open list) in `internal/crm/task/service.go`
- [ ] T066 [US5] Implement timeline query for a record in `internal/crm/activity/timeline.go`
- [ ] T067 [US5] Implement activity and task HTTP handlers in `internal/httpx/handlers/activities.go` and `internal/httpx/handlers/tasks.go`
- [ ] T068 [US5] Register US5 routes in `internal/httpx/router.go`

**Checkpoint**: Activity history and follow-ups work.

---

## Phase 8: User Story 6 - Bulk Data Import and Export (Priority: P2)

**Goal**: Import leads and contacts from CSV and export permitted records, both as background jobs.

**Independent Test**: Upload a mixed-quality CSV, check the accepted/rejected report, reject a file over 10 MB, export as Sales Rep and confirm only visible records appear.

- [ ] T069 [US6] Implement CSV upload endpoint with 10 MB size limit in `internal/httpx/handlers/imports.go`
- [ ] T070 [US6] Implement CSV parser with per-row validation and rejection reasons in `internal/csv/parser.go`
- [ ] T071 [US6] Implement import worker task (tenant-scoped, retry-safe, accepted and rejected report) in `internal/jobs/import_task.go`
- [ ] T072 [US6] Implement export job that filters by ownership and RBAC in `internal/jobs/export_task.go`
- [ ] T073 [US6] Implement export endpoint and download status in `internal/httpx/handlers/exports.go`
- [ ] T074 [US6] Implement import/export job status endpoint in `internal/httpx/handlers/jobs.go`
- [ ] T075 [US6] Register US6 routes and worker handlers in `internal/httpx/router.go` and `cmd/worker/main.go`

**Checkpoint**: Bulk import and export work and respect permissions.

---

## Phase 9: User Story 7 - Global Search and Dashboards (Priority: P3)

**Goal**: One search box across entities, and role-scoped dashboard metrics.

**Independent Test**: Search a known account name and confirm results from accounts, contacts, and leads. Compare dashboard figures for a Sales Rep and a Tenant Admin.

- [ ] T076 [US7] Implement global search service across accounts, contacts, leads, opportunities with permission filtering in `internal/search/service.go`
- [ ] T077 [US7] Implement search endpoint in `internal/httpx/handlers/search.go`
- [ ] T078 [US7] Implement dashboard aggregation queries scoped by role in `internal/dashboard/queries.go`
- [ ] T079 [US7] Implement dashboard cache with Redis namespace and explicit invalidation on mutations in `internal/dashboard/cache.go`
- [ ] T080 [US7] Implement dashboard endpoint in `internal/httpx/handlers/dashboard.go`
- [ ] T081 [US7] Register US7 routes in `internal/httpx/router.go`

**Checkpoint**: Search and dashboard work with role scoping.

---

## Phase 10: Polish & Cross-Cutting Concerns

**Purpose**: Hardening across stories

- [ ] T082 [P] Verify all mutations write audit entries (spec SC-009) in `internal/audit/audit.go`
- [ ] T083 [P] Add tenant-isolation regression tests covering cross-tenant requests in `tests/integration/isolation_test.go`
- [ ] T084 Complete OpenAPI specification for all endpoints in `api/openapi/openapi.yaml`
- [ ] T085 [P] Write `README.md`, `ARCHITECTURE.md`, `DATABASE_DESIGN.md`, `API_SPECIFICATION.md`, `BUSINESS_RULES.md`, `RBAC_MATRIX.md`, `TESTING_STRATEGY.md`, `DEPLOYMENT.md`, `MIGRATION_GUIDE.md`, `TROUBLESHOOTING.md` at repository root and in `docs/`
- [ ] T086 Run quickstart validation scenarios from `specs/001-multi-tenant-crm/quickstart.md` and record results

---

## Dependencies & Execution Order

- **Setup (Phase 1)** → **Foundational (Phase 2)** → user stories.
- **US1 and US2** depend only on Foundational. US2 should follow US1 because login needs a provisioned tenant.
- **US3** needs US2 (authentication and RBAC).
- **US4 and US5** need US3 (leads and CRM core tables).
- **US6** needs US4 and US5 (records to import/export).
- **US7** needs US3 to US6 (records to search and summarize).
- **Polish** runs last.

### Parallel Opportunities

- Setup tasks marked [P] run together.
- Within Foundational, tasks marked [P] touch different files.
- Within US3, T047 and T048 run in parallel.
- US4 repository tasks (T056) and US5 migration (T063) can run in parallel once US3 is done.

## Implementation Strategy

### MVP first (User Story 1 only)

1. Complete Phase 1 and Phase 2.
2. Complete Phase 3 (US1).
3. Confirm the registration flow works end to end.

### Incremental delivery

1. Add US2 (auth), then US3 (leads and conversion) as the first usable CRM slice.
2. Add US4 and US5 for daily sales work.
3. Add US6 and US7, then run Polish and quickstart validation.

---

## Notes

- Spec clarification: stale record updates are rejected and the user must review the newer version. Apply this rule to every editable entity in US3 to US5 (versioned updates).
- Tenant identity always comes from validated credentials, never from request body or query.
- Avoid cross-database foreign keys between tenant databases.
