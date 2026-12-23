# 3. MULTI-TENANT DATA ARCHITECTURE

## 3.1 Database-per-Tenant Model

The system enforces a Silo Database topology wherein every tenant operates within its own dedicated logical database.

```text
PostgreSQL Server
│
├── crm_master
│   ├── tenants
│   ├── plans
│   ├── subscriptions
│   ├── global_users
│   ├── tenant_memberships
│   ├── provisioning_jobs
│   └── migration_registry
│
├── crm_tenant_a1b2c3
│   ├── users
│   ├── leads
│   ├── accounts
│   ├── contacts
│   ├── opportunities
│   ├── activities
│   ├── tasks
│   ├── idempotency_records
│   └── audit_logs
│
├── crm_tenant_d4e5f6
│   ├── users
│   ├── leads
│   ├── accounts
│   ├── contacts
│   ├── opportunities
│   ├── activities
│   ├── tasks
│   ├── idempotency_records
│   └── audit_logs
│
└── crm_tenant_x7y8z9
    └── ...
```

Cross-database foreign key constraints spanning distinct tenant databases are strictly prohibited.

## 3.2 Master Database

**Database Name:** `crm_master`

### Table: `tenants`
Stores tenant identity metadata and database routing configurations.

| Column | Type | Description |
| :--- | :--- | :--- |
| `id` | `UUID` | Primary key |
| `company_name` | `VARCHAR(255)` | Legal or commercial company name |
| `slug` | `VARCHAR(100)` | Unique URL-friendly identifier |
| `subdomain` | `VARCHAR(100)` | Dedicated tenant subdomain |
| `db_host` | `VARCHAR(255)` | Target database host address |
| `db_port` | `INTEGER` | Target database port |
| `db_name` | `VARCHAR(100)` | Logical database name |
| `db_secret_ref` | `VARCHAR(255)` | Reference key to secret store credentials |
| `status` | `VARCHAR(30)` | Tenant lifecycle state |
| `schema_version` | `VARCHAR(50)` | Active schema version of the tenant DB |
| `created_at` | `TIMESTAMPTZ` | Record creation timestamp |
| `updated_at` | `TIMESTAMPTZ` | Last modification timestamp |

**Constraints:**
- `id`, `slug`, `subdomain`, and `db_name` must each be globally unique.
- `status` must strictly adhere to the defined lifecycle enumeration.
- Plaintext database credentials must never be persisted.

### Tenant Lifecycle States
```text
PENDING
PROVISIONING
INITIALIZING
ACTIVE
SUSPENDED
FAILED
DEPROVISIONING
```
Tenants entering the `FAILED` state must retain structured error metadata and expose a deterministic recovery pathway.

### Table: `plans`

| Column | Type | Description |
| :--- | :--- | :--- |
| `id` | `UUID` | Primary key |
| `name` | `VARCHAR(100)` | Subscription tier name |
| `max_users` | `INTEGER` | Maximum permitted user seats |
| `max_storage_mb` | `BIGINT` | Allocated storage quota in megabytes |
| `is_active` | `BOOLEAN` | Indicates whether the plan is selectable |
| `created_at` | `TIMESTAMPTZ` | Record creation timestamp |

### Table: `subscriptions`

| Column | Type | Description |
| :--- | :--- | :--- |
| `id` | `UUID` | Primary key |
| `tenant_id` | `UUID` | Reference to `tenants.id` |
| `plan_id` | `UUID` | Reference to `plans.id` |
| `status` | `VARCHAR(30)` | Subscription billing status |
| `starts_at` | `TIMESTAMPTZ` | Subscription effective date |
| `expires_at` | `TIMESTAMPTZ` | Subscription expiration date |
| `created_at` | `TIMESTAMPTZ` | Record creation timestamp |

### Table: `global_users`
Stores platform-level authentication identities.

| Column | Type | Description |
| :--- | :--- | :--- |
| `id` | `UUID` | Global user identifier |
| `email` | `VARCHAR(255)` | Globally unique, normalized email address |
| `password_hash` | `TEXT` | Argon2id password digest |
| `status` | `VARCHAR(30)` | Account status |
| `created_at` | `TIMESTAMPTZ` | Record creation timestamp |
| `updated_at` | `TIMESTAMPTZ` | Last modification timestamp |

### Table: `tenant_memberships`
Maps global user identities to individual tenant workspaces.

| Column | Type | Description |
| :--- | :--- | :--- |
| `id` | `UUID` | Primary key |
| `global_user_id` | `UUID` | Reference to `global_users.id` |
| `tenant_id` | `UUID` | Reference to `tenants.id` |
| `tenant_user_id` | `UUID` | Corresponding user ID inside the Tenant DB |
| `role` | `VARCHAR(30)` | Assigned tenant-scoped role |
| `status` | `VARCHAR(30)` | Membership activation state |
| `created_at` | `TIMESTAMPTZ` | Record creation timestamp |

**Unique Constraint:** `(global_user_id, tenant_id)`  
This design permits a single email identity to belong to multiple tenants concurrently without intermingling operational records.

### Table: `provisioning_jobs`
Tracks the execution lifecycle of automated tenant provisioning workflows.

| Column | Type | Description |
| :--- | :--- | :--- |
| `id` | `UUID` | Job identifier |
| `tenant_id` | `UUID` | Target tenant ID |
| `job_type` | `VARCHAR(50)` | Classification of provisioning task |
| `status` | `VARCHAR(30)` | Execution status |
| `current_step` | `VARCHAR(100)` | Active step identifier |
| `retry_count` | `INTEGER` | Cumulative retry attempts |
| `error_message` | `TEXT` | Last captured failure diagnostic |
| `started_at` | `TIMESTAMPTZ` | Execution start timestamp |
| `completed_at` | `TIMESTAMPTZ` | Execution completion timestamp |
| `created_at` | `TIMESTAMPTZ` | Record creation timestamp |

## 3.3 Tenant Database

**Naming Convention:** `crm_tenant_{tenant_identifier}`  
The `tenant_identifier` must be an immutable internal token rather than a sanitized company name.

**Core Operational Tables:**
```text
users
leads
accounts
contacts
opportunities
activities
tasks
idempotency_records
audit_logs
```
Each tenant database tracks its own schema migration version autonomously.

## 3.4 Database Ownership & Least Privilege

Tenant databases operate under strict principle-of-least-privilege database roles:

- Master DB credentials are issued exclusively to components requiring master-level access.
- Tenant DB credentials are segregated according to operational scope.
- Runtime application roles must never possess superuser privileges.
- Provisioning roles must remain isolated from runtime application roles.
- Database creation (`CREATE DATABASE`) is restricted strictly to the dedicated provisioning service.
- Application roles scoped to Tenant A must be structurally barred from accessing Tenant B's database.

---

# 4. TENANT RESOLUTION & CONNECTION POOLING

## 4.1 Tenant Resolution Pipeline

Every inbound tenant request must traverse the following deterministic resolution sequence:

1. Receive the incoming HTTP request.
2. Validate the cryptographic integrity and claims of the Bearer JWT.
3. Extract `tenant_id` from the validated JWT claims.
4. Where subdomain routing is employed, resolve the subdomain against the Master DB or Redis metadata cache.
5. Verify parity between the JWT `tenant_id` and the subdomain-resolved tenant identity.
6. Confirm active membership and user account status.
7. Confirm that the tenant's lifecycle status is `ACTIVE`.
8. Retrieve the tenant's database connection metadata.
9. Acquire the corresponding connection pool from the pool manager.
10. Inject the verified `TenantContext` into the Go `context.Context`.

Any discrepancy between the JWT and the subdomain results in immediate rejection. Tenant identifiers passed via query strings, request payloads, or custom headers must **never** override the authenticated identity.

## 4.2 Tenant Context

```go
type TenantContext struct {
    TenantID string
    UserID   string
    Role     string
    DB       *pgxpool.Pool
}
```
The `TenantContext` may only be instantiated by trusted authentication middleware. Downstream handlers are strictly forbidden from mutating or synthesizing it from user-supplied inputs.

## 4.3 Dynamic Connection Pool Manager

```go
type TenantPoolManager interface {
    GetPool(ctx context.Context, tenantID string) (*pgxpool.Pool, error)
    ClosePool(tenantID string) error
    CloseAll() error
}
```

### Pool Management Requirements
1. Lazy initialization upon first request.
2. Thread-safe pool creation.
3. Prevention of duplicate concurrent pool instantiation.
4. Pre-activation connection health checks.
5. Automated eviction of idle pools.
6. Graceful pool termination during shutdown.
7. Global maximum connection budgeting.
8. Explicit error propagation on pool initialization failures.
9. Immediate pool closure upon tenant suspension.
10. Seamless support for credential rotation.

Implementations should pair concurrent maps (such as `sync.Map`) with explicit synchronization primitives (`sync.Mutex`/`singleflight`) to orchestrate pool lifecycles safely; `sync.Map` alone is insufficient.

### Baseline Configuration

| Parameter | Initial Value |
| :--- | :---: |
| `MaxConns` per tenant pool | 5 |
| `MinConns` per tenant pool | 0 |
| `MaxConnLifetime` | 30 minutes |
| `MaxConnIdleTime` | 5 minutes |
| Health Check | Prior to pool activation |
| Idle Pool Eviction | 15 minutes |
| Pool Initialization | Lazy |

*Note: These values serve as initial baselines and must be recalibrated via empirical load testing.*

### Global Connection Budget
```text
Total Connections =
  (Active Tenant Pools × MaxConns)
  + Master DB Connections
  + Worker Connections
  + Migration Connections
  + Administrative Connections
```
The platform must enforce a global ceiling to prevent exhausting PostgreSQL's `max_connections` limit.

## 4.4 Tenant Metadata Cache

Tenant metadata may be cached within Redis using the following namespaced key format:
```text
{environment}:tenant:{tenant_id}:metadata
```
- **Initial TTL:** 5 minutes.
- **Source of Truth:** Master DB remains the authoritative record.
- **Invalidation:** Any modification to tenant lifecycle status triggers immediate cache invalidation.
- **Degradation Policy:** If Redis becomes unreachable, the service may fall back to the Master DB. If the Master DB is also unavailable, requests must fail closed; stale cached metadata must never be used to bypass tenant suspension.

---

# 5. USER MANAGEMENT & ACCESS CONTROL

## 5.1 User Personas

### Super Admin
Internal SaaS platform operator.
- **Permitted Actions:** View tenant directory, inspect provisioning and subscription statuses, suspend/activate tenants, inspect provisioning diagnostics, trigger provisioning retries, oversee schema migration statuses, execute controlled tenant migrations, manage subscription plans, and audit platform-level logs.
- **Restriction:** Super Admins do not possess implicit access to tenant operational CRM data. Any exceptional access requires a segregated, fully audited privileged-access workflow.

### Tenant Admin
Corporate customer workspace administrator.
- **Permitted Actions:** Full visibility and management across all CRM entities within the tenant, user management, sales pipeline stage configuration, tenant-wide performance dashboards, and permitted tenant audit logs.

### Sales Rep
Individual sales representative.
- **Permitted Actions:** Manage owned Leads, Accounts, Contacts, and Opportunities (subject to ownership policies), view personal dashboards, log activities, and manage follow-up tasks.

## 5.2 RBAC Matrix

| Resource | Action | Super Admin | Tenant Admin | Sales Rep |
| :--- | :--- | :--- | :--- | :--- |
| Tenant | View | Yes | Own tenant metadata | No |
| Tenant | Suspend | Yes | No | No |
| User | View | Platform scope | All tenant users | Own profile |
| User | Create | Platform scope | Yes | No |
| User | Update | Platform scope | Yes | Own profile |
| User | Delete/Deactivate | Platform scope | Yes | No |
| Lead | View | Restricted | All | Own |
| Lead | Create | No | Yes | Yes |
| Lead | Update | No | All | Own |
| Lead | Delete | No | Yes | Own (policy-controlled) |
| Account | View | Restricted | All | Own |
| Contact | View | Restricted | All | Own |
| Opportunity | View | Restricted | All | Own |
| Activity | Manage | No | All | Own |
| Task | Manage | No | All | Own |
| Pipeline Stage | Manage | No | Yes | No |
| Dashboard | View | Platform metrics | Tenant-wide | Own data |
| Audit Log | View | Platform logs | Tenant scope | Own permitted events |

All resource-level authorization must be enforced at the service/repository layer rather than relying solely on frontend visibility toggles.

## 5.3 Authentication

The authentication subsystem provides: login, logout, token refresh, forgot/reset password workflows, user invitations, account activation/deactivation, and session revocation.

### Password Security
Passwords must be hashed using **Argon2id** with security parameters governed by environment configuration and validated against the target deployment hardware. Plaintext storage is strictly prohibited.

### JWT Access Token Structure

```json
{
  "sub": "user_uuid",
  "tenant_id": "tenant_uuid",
  "role": "sales_rep",
  "jti": "token_uuid",
  "iss": "crm-platform",
  "aud": "crm-api",
  "iat": 0,
  "exp": 0
}
```

| Token Type | Expiration TTL |
| :--- | :--- |
| Access Token | 15 minutes |
| Refresh Token | 7 days |

Refresh tokens must implement rotation and explicit revocation, stored exclusively as cryptographic hashes within persistent storage. JWT verification must validate the signature algorithm, issuer (`iss`), audience (`aud`), expiration (`exp`), and token identifier (`jti`).