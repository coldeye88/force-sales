# PRODUCT REQUIREMENTS DOCUMENT (PRD)
# Multi-Tenant SaaS CRM Platform
## Phase 1 — MVP | Development-Ready Specification

| Attribute | Detail |
| :--- | :--- |
| **Product Name** | SaaS CRM Platform (Salesforce-Style) |
| **Document Type** | Product Requirements & Technical Specification |
| **Version** | 2.0 |
| **Phase** | Phase 1 — MVP |
| **Status** | Development-Ready Specification |
| **Architecture** | Multi-Tenant SaaS — Database-per-Tenant (Silo Model) |
| **Backend Language** | Go (Golang) |
| **HTTP Framework** | Chi Router (`net/http`) |
| **Database Driver** | `pgx/v5` (`pgxpool`) |
| **SQL Generator** | `sqlc` |
| **Database** | PostgreSQL 16+ |
| **Cache & Queue** | Redis 7+ |
| **Background Worker** | Asynq |
| **Authentication** | JWT (`golang-jwt/jwt/v5`) |
| **Deployment** | Docker & Docker Compose |
| **API Style** | RESTful JSON API |
| **API Version** | `/api/v1` |

---

# 1. PRODUCT OVERVIEW

## 1.1 Background

This SaaS CRM platform is engineered to empower organizations to centralize and streamline their sales operations through an integrated Customer Relationship Management (CRM) system.

The platform adopts a Multi-Tenant SaaS paradigm underpinned by a **Database-per-Tenant (Silo Model)** architecture, wherein each corporate subscriber is provisioned an isolated PostgreSQL database.

This architectural decision is designed to:

- Maximize data isolation between corporate entities.
- Mitigate the risk of cross-tenant data leakage.
- Facilitate granular, tenant-specific backup and restoration workflows.
- Enable autonomous lifecycle management of individual tenant databases.
- Accommodate exponential customer growth without commingling operational datasets.

The platform operates across two distinct database tiers:

1. **Master Database:** Persists platform-wide metadata, tenant registries, global user identities, subscription records, and provisioning states.
2. **Tenant Database:** Houses all operational CRM data exclusive to a given subscriber organization.

## 1.2 Product Vision

To deliver a secure, modular, scalable, and extensible B2B CRM platform that equips enterprises to orchestrate the entirety of their sales funnel—from initial lead acquisition through to finalized deal closure.

## 1.3 Product Objectives

Phase 1 is scoped to achieve the following objectives:

1. Provide automated corporate registration and self-service onboarding.
2. Provision a dedicated PostgreSQL database dynamically for each tenant.
3. Enforce robust, tenant-scoped authentication and authorization mechanisms.
4. Deliver comprehensive CRUD capabilities for Leads, Accounts, Contacts, and Opportunities.
5. Implement a Kanban-driven visual sales pipeline.
6. Support meticulous logging of sales activities and follow-up tasks.
7. Furnish actionable sales performance dashboards.
8. Enable global search alongside asynchronous CSV data ingestion and export.
9. Guarantee watertight tenant isolation across databases, caches, background jobs, and APIs.
10. Establish an extensible architectural foundation poised for subsequent evolutionary phases.

## 1.4 Success Metrics

The viability of the MVP will be evaluated against the following key performance indicators (KPIs):

| Indicator | Target Threshold |
| :--- | :--- |
| Tenant isolation | Zero unauthorized cross-tenant access |
| Provisioning | Fully automated tenant creation lifecycle |
| Provisioning recovery | Failed jobs resume cleanly without duplicating resources |
| Lead conversion | All conversion artifacts committed atomically within a single transaction |
| API security | Universal enforcement of authentication and authorization on protected endpoints |
| Background processing | Observable, retry-safe job execution pipelines |
| Database migration | Individualized schema version tracking across all tenant databases |
| Cache isolation | Zero namespace collisions between tenants |
| Data ownership | Sales Reps restricted strictly to permission-compliant datasets |
| Auditability | Complete traceability for all critical business mutations |

---

# 2. SYSTEM ARCHITECTURE

## 2.1 Architectural Overview

The platform adheres to a **Modular Monolith + Database-per-Tenant + Asynchronous Background Processing** architectural pattern.

The backend resides within a unified codebase and deployment boundary, while business domains remain strictly segregated into cohesive modules. Microservices are deliberately deferred during Phase 1 to curb operational overhead and deployment complexity.

### High-Level Architecture

```text
                         CLIENT APPLICATION
                                |
                                |
                         HTTPS / REST API
                                |
                                v
                    +-----------------------+
                    |      CHI ROUTER       |
                    |    HTTP API Server    |
                    +-----------------------+
                                |
                                v
                    +-----------------------+
                    |    MIDDLEWARE LAYER   |
                    |                       |
                    | - Request ID          |
                    | - Rate Limiter        |
                    | - JWT Authentication  |
                    | - Tenant Resolver     |
                    | - Tenant Status       |
                    | - RBAC Authorization  |
                    +-----------------------+
                                |
                                v
                    +-----------------------+
                    |    SERVICE LAYER      |
                    |                       |
                    | - Authentication      |
                    | - Tenant Management   |
                    | - Lead Management     |
                    | - Account Management  |
                    | - Contact Management  |
                    | - Opportunity         |
                    | - Activity & Task     |
                    | - Dashboard           |
                    +-----------------------+
                                |
                    +-----------+-----------+
                    |                       |
                    v                       v
             +-------------+         +-------------+
             |  MASTER DB  |         |  TENANT DB  |
             |             |         |             |
             | Tenants     |         | Users       |
             | Identity    |         | Leads       |
             | Plans       |         | Accounts    |
             | Subscriptions|        | Contacts    |
             | Provisioning|         | Opportunities|
             +-------------+         | Activities  |
                                     | Tasks       |
                                     | Audit Logs  |
                                     +-------------+
                    |
                    |
                    v
              +-------------+
              |    REDIS    |
              |             |
              | Cache       |
              | Rate Limit  |
              | Idempotency |
              | Asynq Queue |
              +-------------+
                    |
                    v
              +-------------+
              | ASYNQ WORKER|
              |             |
              | Provisioning|
              | CSV Import  |
              | CSV Export  |
              | Reminders   |
              +-------------+
```

## 2.2 Architectural Principles

All implementations must conform to the following foundational principles:

1. **Separation of Concerns:** Each architectural layer retains a strictly bounded set of responsibilities.
2. **Dependency Direction:** HTTP handlers are prohibited from interacting directly with database layers.
3. **Repository Abstraction:** All persistence operations are mediated through repository interfaces.
4. **Service-Oriented Business Logic:** Domain invariants and business rules reside exclusively within the service layer.
5. **Tenant Isolation:** Every tenant-scoped operation must execute within a validated tenant context.
6. **Fail-Safe Execution:** Dependency outages must never degrade into cross-tenant data exposure.
7. **Idempotent Processing:** Retryable background workflows must remain side-effect-free across duplicate executions.
8. **Explicit Dependencies:** Inter-module dependencies are supplied explicitly via constructor injection.
9. **Observability:** Critical workflows emit structured logs and telemetry metrics for seamless diagnostics.

## 2.3 Technology Stack

| Component | Technology | Responsibility |
| :--- | :--- | :--- |
| Language | Go | Core backend implementation |
| HTTP Router | Chi | Request routing and middleware chaining |
| PostgreSQL Driver | `pgx/v5` | High-performance database connectivity |
| Connection Pool | `pgxpool` | Dynamic pool lifecycle management |
| SQL Generator | `sqlc` | Compile-time type-safe SQL code generation |
| Database | PostgreSQL 16+ | Primary persistent storage |
| Cache | Redis 7+ | Caching and ephemeral coordination state |
| Queue | Asynq | Asynchronous background task orchestration |
| Authentication | JWT v5 | Stateless access token issuance and verification |
| Password Hash | Argon2id | Memory-hard cryptographic password hashing |
| Validation | Go validation library | Structural and semantic input validation |
| Migration | `golang-migrate` | Versioned database schema evolution |
| Container | Docker | Reproducible application packaging |
| Orchestration | Docker Compose | Local and single-node deployment orchestration |
| Logging | `slog` | Structured, machine-parseable logging |
| API Documentation | OpenAPI 3.x | Formal API contract specification |