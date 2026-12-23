# Implementation Plan: Multi-Tenant SaaS CRM Platform (Phase 1 MVP)

**Branch**: `001-multi-tenant-crm` | **Date**: 2026-12-23 | **Spec**: [spec.md](spec.md)

## Summary

Deliver a multi-tenant CRM MVP with isolated company workspaces, role-scoped access, lead-to-deal workflows, bulk data transfer, search, and dashboards. Follow the project PRD's Go, PostgreSQL, Redis, and Docker choices. This repository currently contains only a minimal Go scaffold; implementation structure is proposed below.

## Technical Context

**Language/Version**: Go (version in `go.mod`; exact version needs verification)
**Primary Dependencies**: Chi, pgx/v5, sqlc, Redis, Asynq, JWT v5, OpenAPI 3.x (per `docs/01`)
**Storage**: PostgreSQL 16+, separate master and tenant databases; Redis 7+ (per `docs/01`, `docs/02`)
**Testing**: Go unit, integration, and contract tests (per `docs/05`)
**Target Platform**: Docker-based Linux service; Docker Compose for initial deployment
**Project Type**: Backend web service
**Performance Goals**: Search under 1 second for 95% of queries; opportunity stage update under 2 seconds; 10,000-row import under 10 minutes (spec)
**Constraints**: Zero unauthorized cross-tenant access; idempotent provisioning and conversion; no cross-tenant database foreign keys; 10 MB CSV upload limit
**Scale/Scope**: Multi-tenant SaaS MVP; exact tenant/user scale is not specified in source docs.

## Constitution Check

The constitution file exists but contains template placeholders, not approved project principles or gates. No enforceable constitution rules can be evaluated. Design follows documented product constraints: tenant isolation, least privilege, fail-safe execution, idempotency, and auditable critical changes. **Gate: PASS with limitation**—replace the placeholder constitution before treating it as governance.

## Project Structure

```text
cmd/api/                 # HTTP service entrypoint
cmd/worker/              # background worker entrypoint
internal/                # domain, auth, tenant resolution, provisioning, CRM, import/export
migrations/master/       # master database migrations
migrations/tenant/       # tenant database migrations
queries/                 # sqlc query sources
api/openapi/             # API contract
 tests/                  # unit, integration, and contract tests
```

**Structure Decision**: Go backend service, split API and worker entrypoints; internal packages keep business logic private. This is a proposed target structure, not the current repository layout.

## Phase 0: Outline & Research

Research decisions and rationale are recorded in [research.md](research.md). The business source documents specify the principal technology choices; detailed dependency versions and exact deployment scale remain to be confirmed during implementation planning.

## Phase 1: Design & Contracts

- Data entities and lifecycle rules: [data-model.md](data-model.md)
- HTTP interface outline: [contracts/openapi.md](contracts/openapi.md)
- End-to-end validation guide: [quickstart.md](quickstart.md)

## Post-Design Constitution Check

No conflict with documented product principles was found. Gate remains **PASS with limitation** because `.specify/memory/constitution.md` is an unfilled template. Resolve the real-user conflict rule from the spec through conditional updates/version checks, and verify tenant boundaries across HTTP requests and background jobs.

## Complexity Tracking

No constitution violations asserted. Separate API and worker processes are justified by the product's asynchronous provisioning/import/export requirements.
