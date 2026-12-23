# Research: Multi-Tenant SaaS CRM

## Decisions

- **Tenant isolation**: Use the documented database-per-tenant model with a master database for global identities, tenant metadata, memberships, subscriptions, and provisioning state. Rationale: this is an explicit product decision and supports independent tenant backup/restore. Alternative: shared tables with tenant keys; rejected by the source architecture.
- **Request routing**: Resolve tenant from validated identity and, where used, subdomain; reject mismatches. Never trust a tenant identifier supplied only in request data. Rationale: prevents cross-tenant access.
- **Background work**: Keep provisioning and CSV jobs retry-safe and tenant-scoped. Rationale: the product requires asynchronous processing and safe recovery.
- **Technology baseline**: Go, Chi, PostgreSQL 16+, Redis 7+, Asynq, pgx/v5, sqlc, JWT, Docker/Compose, and OpenAPI 3.x, as listed in `docs/01`. These are source decisions, not independently benchmarked.
- **Conflicting edits**: Reject a stale save and ask the user to review the newer version, as clarified in the spec. The API contract must expose a way to detect stale versions; exact mechanism is for implementation design.
- **Unspecified scale**: Do not invent tenant or user capacity targets. Establish load targets before production sizing.

## Alternatives considered

- Shared-database tenancy: rejected because the source explicitly selects database-per-tenant.
- Blind last-write-wins: rejected because it can silently lose user changes.
- Specific cloud/vendor services: not selected; source requires provider-neutral file and email abstractions and leaves providers TBD.

## Open items

Currency/timezone defaults and concrete email/file providers remain source-document decisions. The constitution document is still an unfilled template. Exact Go version and capacity targets need confirmation from the project owner.