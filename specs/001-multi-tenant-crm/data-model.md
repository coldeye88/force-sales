# Data Model

Detailed authoritative attributes remain in `docs/02` and `docs/03`; this design summarizes the feature entities and key validation rules.

## Master data

- **Company/Tenant**: ID, name, unique subdomain, lifecycle status, plan, database routing reference, schema version. Status gates access; only active tenants serve requests.
- **Global User**: ID, unique email identity, password digest, status. Never store plain-text passwords.
- **Tenant Membership**: User ID, tenant ID, tenant-local user ID, role. `(user_id, tenant_id)` is unique; one identity may join multiple tenants.
- **Subscription**: Tenant, plan, and access state. Payment processing is out of MVP scope.
- **Provisioning Job**: Tenant, job state, retry metadata, and failure details. Retries must not duplicate resources.

## Tenant CRM data

- **Lead**: owner, status, source, contact/company details, deletion state; may link to conversion outputs.
- **Account**: organization details, owner, deletion state; has contacts and opportunities.
- **Contact**: person details, owner, optional account link, deletion state.
- **Opportunity**: account, owner, amount, expected close date, stage, deletion state. Closed opportunities may be reopened only by Tenant Admin.
- **Activity**: type (call, meeting, note), author, time, content, and link to a CRM record.
- **Task**: owner, due date, completion state, and linked CRM record.
- **Audit Entry**: actor, action, entity reference, timestamp, and relevant change record. Immutable to application users.

## Relationships and lifecycle

- Each tenant has separate operational data; cross-tenant foreign keys are prohibited.
- A lead conversion creates an account, contact, and optional opportunity atomically. Repeated conversion requests return the existing outcome without duplicates. Ownership is inherited from the lead.
- Contacts may exist without an account. Soft-deleted records are hidden from ordinary lists and search while retained for history.
- Role membership is tenant-scoped. Authorization applies to reads, writes, search, exports, dashboards, and background jobs.
- Concurrent updates: stale writes are rejected and the user is asked to review the latest version.

## Validation and limits

- CSV upload maximum: 10 MB. Invalid rows are reported without preventing valid rows from importing.
- Every tenant operation must use validated tenant context. User-supplied tenant identifiers cannot override authenticated identity.
- Exact field-level validation, uniqueness rules for CRM records, retention period, and supported currency/timezone values require confirmation from detailed domain decisions.