# 8. REST API SPECIFICATION

## 8.1 General Standards
- **Base URL:** `/api/v1`
- **Content-Type:** `application/json`
- **Authorization:** `Authorization: Bearer {access_token}`

### Standard Response Envelopes

**Success:**
```json
{
  "success": true,
  "data": {},
  "meta": {}
}
```

**Error:**
```json
{
  "success": false,
  "error": {
    "code": "RESOURCE_NOT_FOUND",
    "message": "Requested resource was not found",
    "details": []
  }
}
```

### HTTP Status Codes
`200` OK · `201` Created · `202` Async Job Accepted · `204` No Content (Deleted) · `400` Bad Request · `401` Unauthorized · `403` Forbidden / Tenant Suspended · `404` Not Found · `409` Conflict / Idempotency Conflict · `422` Unprocessable Entity (Validation) · `429` Too Many Requests · `500` Internal Server Error · `503` Dependency Unavailable.

## 8.2 Endpoint Catalog

| Domain | Method | Endpoint | Description |
| :--- | :--- | :--- | :--- |
| **Auth** | `POST` | `/auth/register` | Register new company |
| | `POST` | `/auth/login` | Authenticate user |
| | `POST` | `/auth/refresh` | Refresh access token |
| | `POST` | `/auth/logout` | Revoke active session |
| | `POST` | `/auth/forgot-password` | Initiate password reset |
| | `POST` | `/auth/reset-password` | Finalize password reset |
| **Admin Tenants** | `GET` | `/admin/tenants` | List all tenants |
| | `GET` | `/admin/tenants/{id}` | Retrieve tenant details |
| | `POST` | `/admin/tenants` | Create tenant |
| | `PATCH` | `/admin/tenants/{id}/status` | Update tenant lifecycle status |
| | `POST` | `/admin/tenants/{id}/retry-provisioning` | Retry failed provisioning |
| | `GET` | `/admin/tenants/{id}/migration-status` | Inspect tenant schema version |
| **Users** | `GET` | `/users` | List tenant users |
| | `POST` | `/users` | Create or invite user |
| | `GET` | `/users/{id}` | Retrieve user profile |
| | `PATCH` | `/users/{id}` | Update user profile |
| | `PATCH` | `/users/{id}/status` | Activate or deactivate user |
| **Leads** | `GET` | `/leads` | List leads |
| | `POST` | `/leads` | Create lead |
| | `GET` | `/leads/{id}` | Retrieve lead detail |
| | `PATCH` | `/leads/{id}` | Update lead |
| | `DELETE` | `/leads/{id}` | Soft-delete lead |
| | `POST` | `/leads/{id}/convert` | Execute atomic lead conversion |
| | `POST` | `/leads/import` | Trigger async CSV import |
| | `POST` | `/leads/export` | Trigger async CSV export |
| **Accounts** | `GET/POST` | `/accounts` | List / Create accounts |
| | `GET/PATCH/DELETE` | `/accounts/{id}` | Retrieve / Update / Delete account |
| **Contacts** | `GET/POST` | `/contacts` | List / Create contacts |
| | `GET/PATCH/DELETE` | `/contacts/{id}` | Retrieve / Update / Delete contact |
| **Opportunities** | `GET/POST` | `/opportunities` | List / Create opportunities |
| | `GET/PATCH/DELETE` | `/opportunities/{id}` | Retrieve / Update / Delete opportunity |
| | `PATCH` | `/opportunities/{id}/stage` | Transition pipeline stage |
| **Pipeline** | `GET` | `/pipeline` | Retrieve Kanban board payload |
| | `GET/POST` | `/pipeline/stages` | List / Create stages |
| | `PATCH/DELETE` | `/pipeline/stages/{id}` | Update / Delete stage |
| **Activities** | `GET/POST` | `/activities` | List / Create activities |
| **Tasks** | `GET/POST` | `/tasks` | List / Create tasks |
| | `PATCH` | `/tasks/{id}` | Update task |
| | `PATCH` | `/tasks/{id}/complete` | Mark task completed |
| **Dashboard & Search** | `GET` | `/dashboard/summary` | Role-scoped dashboard summary |
| | `GET` | `/search` | Execute global search |
| **Audit** | `GET` | `/audit-logs` | View permitted audit logs |

## 8.3 Pagination, Sorting & Filtering
Collection endpoints support query parameters such as `?page=1&limit=20&sort_by=created_at&sort_order=desc&status=NEW&owner_id={uuid}`.
- Default limit: `20`; maximum limit: `100`.
- Sort fields must be validated against an explicit allowlist.
- All dynamic filters must translate strictly into parameterized SQL queries.

---

# 9. DATABASE DESIGN & MIGRATION

## 9.1 Tenant Database Schema Overview
- **`users`:** `id`, `global_user_id`, `full_name`, `email`, `role`, `status`, `created_at`, `updated_at`
- **`leads`:** `id`, `first_name`, `last_name`, `company`, `email`, `phone`, `source`, `status`, `owner_id`, `converted_account_id`, `converted_contact_id`, `converted_opportunity_id`, `converted_at`, `deleted_at`, `created_at`, `updated_at`
- **`accounts`:** `id`, `name`, `industry`, `website`, `phone`, `address`, `owner_id`, `deleted_at`, `created_at`, `updated_at`
- **`contacts`:** `id`, `account_id`, `first_name`, `last_name`, `email`, `phone`, `job_title`, `owner_id`, `deleted_at`, `created_at`, `updated_at`
- **`opportunities`:** `id`, `title`, `account_id`, `contact_id`, `value`, `currency`, `expected_close_date`, `stage_id`, `owner_id`, `closed_at`, `lost_reason`, `deleted_at`, `created_at`, `updated_at`
- **`pipeline_stages`:** `id`, `name`, `code`, `position`, `is_terminal`, `terminal_type`, `is_active`, `created_at`, `updated_at`
- **`activities`:** `id`, `type`, `subject`, `description`, `related_type`, `related_id`, `owner_id`, `created_at`
- **`tasks`:** `id`, `title`, `description`, `status`, `priority`, `due_date`, `related_type`, `related_id`, `owner_id`, `created_at`, `updated_at`
- **`idempotency_records`:** `id`, `idempotency_key`, `request_hash`, `status`, `response_payload`, `expires_at`, `created_at`
- **`audit_logs`:** `id`, `user_id`, `action`, `resource_type`, `resource_id`, `old_values`, `new_values`, `ip_address`, `request_id`, `created_at`

## 9.2 Indexing Strategy
Minimum required B-tree indexes:
- **`leads`:** `owner_id`, `status`, `email`, `created_at`, `deleted_at`
- **`accounts`:** `owner_id`, `name`, `deleted_at`
- **`contacts`:** `account_id`, `owner_id`, `email`, `deleted_at`
- **`opportunities`:** `owner_id`, `stage_id`, `account_id`, `expected_close_date`, `created_at`
- **`tasks`:** `owner_id`, `status`, `due_date`
- **`activities`:** `owner_id`, `(related_type, related_id)`, `created_at`

Indexes must be continuously refined against empirical `EXPLAIN ANALYZE` query plans.

## 9.3 `sqlc` Organization & Migrations
Queries and generated artifacts are segregated into `internal/repository/master/` and `internal/repository/tenant/`. Manually editing `sqlc`-generated files is prohibited.

Versioned migrations reside in `migrations/master/` and `migrations/tenant/` (`*.up.sql` / `*.down.sql`), supported by version tracking, distributed locking, execution histories, failure detection, controlled rollouts, and pre-migration backups for high-risk schema alterations.

---

# 10. REDIS & BACKGROUND PROCESSING

## 10.1 Redis Namespace
All tenant-scoped keys must conform to:
```text
{environment}:tenant:{tenant_id}:{resource}:{identifier}
```
Platform-level keys utilize `{environment}:platform:{resource}:{identifier}`. Redis powers caching, rate limiting, distributed locks, idempotency coordination, and Asynq queues—never as a source of truth for transactional CRM data.

## 10.2 Asynq Queues & Job Types

| Queue | Responsibility |
| :--- | :--- |
| `critical` | Tenant provisioning |
| `default` | CSV import/export processing |
| `low` | Reminders and routine maintenance |

**Registered Job Types:** `tenant:provision`, `tenant:migrate`, `tenant:cleanup`, `crm:lead:import`, `crm:lead:export`, `crm:task:reminder`, `system:cache:cleanup`, `system:audit:maintenance`.

## 10.3 Retry Policy
Every job must declare its maximum retry limit, backoff delay, execution timeout, idempotency semantics, error classification, and DLQ handling. Retries are restricted solely to transient failures; deterministic validation or permanent business-rule violations must fail immediately.