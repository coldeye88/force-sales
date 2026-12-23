# HTTP Contract Outline

The product exposes a REST API. `docs/04` is the canonical endpoint catalog and response/pagination guidance. This file records contract-level requirements; it is not a replacement for the complete OpenAPI document.

## Contract rules

- Protected endpoints require authentication and tenant-scoped authorization.
- Tenant identity comes from validated credentials and validated routing context, never solely from request body, query, or custom headers.
- Responses use the standard envelopes and HTTP status mapping defined in `docs/04`.
- List endpoints support the documented pagination, sorting, and filtering rules.
- CSV imports and exports are asynchronous; responses expose a job identifier/status and final result report.
- A stale record update is rejected with a conflict response and enough safe information for the user to reload/review. Exact error envelope follows `docs/04`.
- Lead conversion is idempotent and all-or-nothing.

## Endpoint groups

- Registration, sign-in, refresh, sign-out
- Tenant and membership administration
- Leads and lead conversion
- Accounts, contacts, opportunities, and pipeline stages
- Activities and tasks
- CSV import/export jobs
- Global search and role-scoped dashboard

Document concrete request/response schemas and status codes in the project OpenAPI specification during implementation.