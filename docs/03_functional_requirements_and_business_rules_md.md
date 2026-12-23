# 6. FUNCTIONAL REQUIREMENTS

## FR-01: Tenant Registration & Provisioning
- **Objective:** Enable frictionless, automated onboarding for new corporate subscribers.
- **Flow:** Corporate registration → Input validation → Master DB tenant record creation (`PENDING`) → Provisioning job enqueue → Worker executes database creation, schema migrations, initial Tenant Admin creation, and membership mapping → Tenant status transitions to `ACTIVE` → Onboarding notification dispatched.

### Provisioning State Machine
```text
PENDING -> PROVISIONING -> DATABASE_CREATED -> MIGRATING -> INITIALIZING -> ACTIVE
```
Upon failure at any stage: `ANY STEP -> FAILED -> (Retry | Manual Recovery)`. Internal step progression is recorded in `provisioning_jobs`, while `tenants.status` reflects the primary lifecycle state.

### Key Requirements
- Every provisioning step must be strictly idempotent.
- Duplicate database creation, uncontrolled double migrations, and duplicate admin accounts must be structurally prevented.
- Provisioning requires a distributed lock and utilizes exponential backoff retries.
- Jobs exceeding maximum retries are routed to a Dead Letter Queue (DLQ) for Super Admin inspection and manual retry.
- Tenants cannot authenticate until reaching the `ACTIVE` state.

### Acceptance Criteria
- Dedicated tenant databases are provisioned automatically.
- Tenant Admins can authenticate upon workflow completion.
- Mid-flight failures never yield partially initialized `ACTIVE` tenants.
- Retries produce zero duplicate databases or user records.

---

## FR-02: Tenant Database Routing
- **Objective:** Guarantee accurate, tamper-proof routing of API requests to the appropriate tenant database.
- **Requirements:** Validated JWT tenant identity; mandatory subdomain parity check (when applicable); `ACTIVE` tenant status check; active pool acquisition via middleware; absolute prohibition of operational CRM queries against the Master DB.
- **Acceptance Criteria:** Tenant A accesses strictly DB A; Tenant B accesses strictly DB B; mismatched JWT/subdomain requests are rejected; suspended tenants are locked out; pool initialization failures never misroute requests.

---

## FR-03: Lead Management
**Fields:** `id` (UUID, req), `first_name` (VARCHAR 100, req), `last_name` (VARCHAR 100), `company` (VARCHAR 255), `email` (VARCHAR 255), `phone` (VARCHAR 50), `source` (VARCHAR 100), `status` (VARCHAR 30, req), `owner_id` (UUID, req), `created_at` (TIMESTAMPTZ, req), `updated_at` (TIMESTAMPTZ, req).

**Statuses:** `NEW`, `CONTACTED`, `QUALIFIED`, `UNQUALIFIED`, `CONVERTED`.

**Operations:** Create, view, update, authorized delete, search, filter, assign, status transitions, CSV import/export, and conversion.

**Business Rules:**
1. Every Lead must have an assigned owner.
2. Sales Reps access strictly owned Leads; Tenant Admins access all tenant Leads.
3. Leads in the `CONVERTED` state are immutable via standard update endpoints.
4. Conversion may occur at most once per Lead.
5. Ownership reassignments must be captured in the audit log.

---

## FR-04: Atomic Lead Conversion
- **Objective:** Convert a qualified Lead into an `Account`, `Contact`, and `Opportunity` within a single atomic boundary.
- **Endpoint:** `POST /api/v1/leads/{id}/convert`

```json
{
  "account": {
    "name": "Example Company",
    "industry": "Technology"
  },
  "contact": {
    "first_name": "John",
    "last_name": "Doe",
    "email": "john@example.com"
  },
  "opportunity": {
    "title": "Enterprise Contract",
    "value": 10000000,
    "expected_close_date": "2027-03-31"
  }
}
```

### Transaction Sequence
All steps execute inside a single PostgreSQL transaction:
1. Acquire a row-level lock on the Lead via `SELECT ... FOR UPDATE`.
2. Verify the Lead has not already been converted.
3. Enforce ownership and authorization checks.
4. Validate Account, Contact, and Opportunity payloads.
5. Insert the Account record.
6. Insert the Contact record.
7. Insert the Opportunity record.
8. Transition Lead status to `CONVERTED` and persist cross-references.
9. Commit the transaction (any failure triggers a complete rollback).

### Idempotency
Requires the `Idempotency-Key: {unique-key}` HTTP header, scoped to `tenant:{tenant_id}:idemp:convert:{key}`.
- Redis coordinates concurrent request deduplication; the Tenant DB serves as the authoritative store for idempotency records.
- Request payload hashes must match; reusing a key with a divergent payload returns **HTTP 409 Conflict**.
- Completed requests replay the cached success response.
- Expired records are purged via scheduled maintenance jobs.

---

## FR-05: Account Management
**Fields:** `id` (UUID, req), `name` (VARCHAR 255, req), `industry` (VARCHAR 100), `website` (VARCHAR 255), `phone` (VARCHAR 50), `address` (TEXT), `owner_id` (UUID, req), `created_at` (TIMESTAMPTZ, req), `updated_at` (TIMESTAMPTZ, req).

**Operations:** CRUD, search, filter, export.

**Business Rules:** One-to-many relationships with Contacts and Opportunities; mandatory ownership; deletions restricted where active transactional dependencies exist unless governed by explicit deletion rules.

---

## FR-06: Contact Management
**Fields:** `id` (UUID, req), `account_id` (UUID, opt), `first_name` (VARCHAR 100, req), `last_name` (VARCHAR 100), `email` (VARCHAR 255), `phone` (VARCHAR 50), `job_title` (VARCHAR 100), `owner_id` (UUID, req), `created_at` (TIMESTAMPTZ, req), `updated_at` (TIMESTAMPTZ, req).

**Business Rules:** Optional Account association (standalone Contacts permitted); mandatory ownership; strict same-tenant referential integrity; email uniqueness governed by active business policy.

---

## FR-07: Opportunity & Sales Pipeline
**Fields:** `id` (UUID, req), `title` (VARCHAR 255, req), `account_id` (UUID), `contact_id` (UUID), `value` (`NUMERIC(18,2)`, req), `currency` (VARCHAR 3, req), `expected_close_date` (DATE), `stage_id` (UUID, req), `owner_id` (UUID, req), `closed_at` (TIMESTAMPTZ), `created_at` (TIMESTAMPTZ, req), `updated_at` (TIMESTAMPTZ, req).

**Default Pipeline Stages:** `PROSPECTING`, `QUALIFICATION`, `PROPOSAL`, `NEGOTIATION`, `CLOSED_WON`, `CLOSED_LOST`.

**Business Rules:**
1. Mandatory owner assignment; monetary values must be non-negative.
2. `CLOSED_WON` and `CLOSED_LOST` represent terminal stages.
3. All stage transitions must be logged. Moving to `CLOSED_WON` populates `closed_at`; moving to `CLOSED_LOST` requires a `lost_reason`.
4. Reopening a closed Opportunity is restricted exclusively to Tenant Admins.
5. Stage mutations immediately invalidate dashboard caches.

**Pipeline Configuration (Tenant Admin):** Rename, reorder, activate/deactivate stages, and designate terminal flags. Terminal stages bound to active Opportunities cannot be deleted.

**Kanban Board Requirements:** Displays Opportunity cards, stage columns, aggregate counts and pipeline values per stage, drag-and-drop transitions backed by validated API calls, and owner/close-date filters.

---

## FR-08: Activity Management
**Types:** `CALL`, `MEETING`, `NOTE`.  
**Fields:** `id`, `type`, `subject`, `description`, `related_type`, `related_id`, `owner_id`, `created_at`.  
Associable with Leads, Accounts, Contacts, or Opportunities within the same tenant boundary.

---

## FR-09: Task & Follow-up
**Fields:** `id`, `title`, `description`, `status`, `priority`, `due_date`, `related_type`, `related_id`, `owner_id`, `created_at`, `updated_at`.  
**Statuses:** `PENDING`, `IN_PROGRESS`, `COMPLETED`, `CANCELLED`.  
Supports creation, updates, completion, cancellation, assignment, overdue/today views, and filtering. Reminder evaluations execute via background workers (external email/WhatsApp dispatch is excluded from MVP).

---

## FR-10: CSV Import & Export
- **Import (Async via Asynq):** Upload UTF-8 CSV (initial 10 MB ceiling) → Validate headers → Enqueue job → Worker performs batch validation, duplicate detection, and transactional inserts → Generates downloadable error report for invalid rows.
- **Job Statuses:** `PENDING`, `PROCESSING`, `COMPLETED`, `PARTIALLY_COMPLETED`, `FAILED`.
- **Export (Async):** Enforces requester authorization boundaries; stores generated artifacts in tenant-isolated object paths with explicit expiration policies.

---

## FR-11: Global Search
Spans Leads, Accounts, Contacts, and Opportunities across names, emails, company names, and Opportunity titles. Results strictly honor role-based ownership boundaries.

---

## FR-12: Dashboard
- **Tenant Admin View:** New monthly Leads, Leads by status, total Opportunities, total pipeline value, Opportunities by stage, Closed Won vs. Closed Lost, today's/overdue tasks, and team sales summary.
- **Sales Rep View:** Strictly scoped personal equivalents (`My Leads`, `My Opportunities`, `My Pipeline Value`, etc.).
- **Metric Definitions:**
  - *Total Pipeline Value:* Sum of `value` across all non-terminal Opportunities.
  - *Closed Won Rate:* `Closed Won / (Closed Won + Closed Lost) × 100%`.
  - Metrics respect the tenant's configured timezone.
- **Cache Strategy:** Key `{environment}:tenant:{tenant_id}:dashboard:summary:{role}:{user_id}` with a 3–5 minute TTL. Invalidated upon Lead/Opportunity mutations, conversions, stage changes, task completions, or ownership transfers.

---

# 7. BUSINESS RULES

## 7.1 Ownership Policy
Tenant Admins possess tenant-wide visibility; Sales Reps are confined strictly to owned resources. Ownership transfers require elevated permissions and emit audit log entries.

## 7.2 Lead Conversion Ownership
By default, newly synthesized Account, Contact, and Opportunity records inherit the originating Lead's owner. Any Tenant Admin reassignment during or after conversion is audited.

## 7.3 Soft Delete
CRM entities requiring audit preservation utilize soft deletion (`deleted_at TIMESTAMPTZ NULL`). Soft-deleted records are excluded from standard queries and permanently purged only via maintenance workflows aligned with retention policies.

## 7.4 Data Integrity
UUID primary keys; intra-tenant foreign key constraints; `NUMERIC` precision for currency (never floating point); UTC `TIMESTAMPTZ` timestamps; transactional boundaries for critical mutations; optimistic concurrency controls where warranted.