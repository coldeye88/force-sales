# Feature Specification: Multi-Tenant SaaS CRM Platform (Phase 1 MVP)

**Feature Branch**: `001-multi-tenant-crm`

**Created**: 2026-12-23

**Status**: Draft

**Input**: User description: "docs/" (Phase 1 MVP product requirements in `docs/01` to `docs/05`)

## Clarifications

### Session 2026-12-23

- Q: When two users change the same record at the same time, should the system reject the later save and ask that user to review the newer version, or let the later save replace the earlier one? → A: Reject the later save and ask the user to review the newer version.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Company Self-Service Onboarding (Priority: P1)

A company signs up on its own, creates its workspace, and gets an admin account without help from the platform team. Each company gets its own isolated data store.

**Why this priority**: No other feature works until a company can exist on the platform. It is the entry point for every customer.

**Independent Test**: Register a new company with an admin email. Confirm the workspace becomes usable and the admin can sign in, with no other tenant data visible.

**Acceptance Scenarios**:

1. **Given** a visitor with no account, **When** they register a company and admin details, **Then** a new workspace is created and the admin can sign in.
2. **Given** a registration is in progress, **When** the setup step fails and is retried, **Then** the company ends up with exactly one workspace and no duplicate records.
3. **Given** a registered company, **When** its workspace is checked, **Then** its data is stored separately from every other company's data.

---

### User Story 2 - Secure Sign-In and Role-Based Access (Priority: P1)

Users sign in, keep their session alive through token refresh, and see only what their role allows. Super Admins, Tenant Admins, and Sales Reps have different permissions.

**Why this priority**: Every CRM action depends on knowing who the user is and what they may see. Tenant isolation is a core promise of the product.

**Independent Test**: Sign in as each role and attempt actions inside and outside that role's permissions. Only allowed actions succeed.

**Acceptance Scenarios**:

1. **Given** a valid user, **When** they sign in, **Then** they receive access and refresh credentials and can call protected features.
2. **Given** an expired access credential and a valid refresh credential, **When** the user continues working, **Then** the session continues without a new sign-in.
3. **Given** a Sales Rep, **When** they open a record they do not own and do not have permission for, **Then** the system denies access and reveals no details.
4. **Given** a user signed in to company A, **When** they try to use company B's data in any way, **Then** the request is refused.

---

### User Story 3 - Lead Capture and Conversion (Priority: P1)

A sales rep records a new lead and, once it is qualified, converts it into an account, a contact, and optionally an opportunity in one step. Repeating the same conversion never creates duplicates.

**Why this priority**: Leads are the start of the sales funnel. Conversion is the main value moment for the sales team.

**Independent Test**: Create a lead, convert it, and confirm the account, contact, and optional opportunity exist and link to the original lead.

**Acceptance Scenarios**:

1. **Given** a lead, **When** the rep creates it with its details, **Then** it appears in the lead list and can be edited and deleted.
2. **Given** a qualified lead, **When** the rep converts it, **Then** the account, contact, and optional opportunity are all created, or none are.
3. **Given** a conversion that was already completed, **When** the same request is sent again, **Then** no extra records are created and the user sees the original result.
4. **Given** a lead converted to an account, **When** the conversion completes, **Then** the new account and contact keep the lead's owner.

---

### User Story 4 - Accounts, Contacts, and Opportunities Pipeline (Priority: P2)

A sales rep manages accounts and contacts, and moves opportunities through pipeline stages on a visual board.

**Why this priority**: These records are the daily working data of the sales team, and the pipeline is the main planning view.

**Independent Test**: Create an account with a contact and an opportunity, then move the opportunity across stages on the board and confirm the stage change is saved.

**Acceptance Scenarios**:

1. **Given** an account, **When** the rep adds a contact, **Then** the contact is saved and can be linked to the account or kept without one.
2. **Given** an opportunity in the pipeline, **When** the rep drags it to another stage, **Then** the new stage is saved and shown on the board.
3. **Given** a closed opportunity, **When** a user who is not a Tenant Admin tries to reopen it, **Then** the reopen is refused.

---

### User Story 5 - Activity Logging and Follow-up Tasks (Priority: P2)

A sales rep logs calls, meetings, and notes against records, and creates tasks with due dates to follow up.

**Why this priority**: Activity history and follow-ups keep deals moving and make sales work visible.

**Independent Test**: Log an activity and create a task on an account, then confirm both appear in that account's history and the task list.

**Acceptance Scenarios**:

1. **Given** a record, **When** the rep logs an activity, **Then** it appears in the record's timeline with the time and author.
2. **Given** a task with a due date, **When** the rep marks it complete, **Then** it leaves the open list and is kept in history.

---

### User Story 6 - Bulk Data Import and Export (Priority: P2)

A tenant admin or sales rep imports leads or contacts from a CSV file and exports records they are allowed to see. Large jobs run in the background.

**Why this priority**: Most companies move in data from spreadsheets or old tools on day one.

**Independent Test**: Upload a valid CSV, check the import report, then export the same records and confirm the file matches what was imported.

**Acceptance Scenarios**:

1. **Given** a CSV file within the size limit, **When** it is uploaded, **Then** the import runs in the background and the user gets a report of created and rejected rows.
2. **Given** a CSV file over the size limit, **When** it is uploaded, **Then** the upload is refused with a clear message.
3. **Given** a user with export permission, **When** they export, **Then** the file contains only records they are allowed to see.

---

### User Story 7 - Global Search and Dashboards (Priority: P3)

A user searches across all their records from one box and sees a dashboard of sales performance that matches their role.

**Why this priority**: Search and dashboards make the data useful, but the core CRM works without them.

**Independent Test**: Search for a known account name and confirm results from accounts, contacts, and leads. Open the dashboard and confirm the figures match the user's visible records.

**Acceptance Scenarios**:

1. **Given** records exist, **When** the user searches a name, **Then** matching results from all allowed entity types are shown.
2. **Given** a Sales Rep, **When** they open the dashboard, **Then** the figures cover only their own records.
3. **Given** a Tenant Admin, **When** they open the dashboard, **Then** the figures cover the whole company.

---

### Edge Cases

- When two users edit the same record at the same time, the system rejects the later save and asks that user to review the newer version.
- What happens when a CSV row is invalid? That row is rejected with a reason, and valid rows in the same file are still imported.
- What happens when a background job fails? It is retried safely and does not create duplicate records.
- What happens when a company's workspace is unavailable? Only that company is affected, and other companies keep working.
- What happens when a deleted record is still referenced? It stays out of normal lists and search, and its history is kept.
- What happens when a user's role changes? Their access changes on their next request.

## Requirements *(mandatory)*

### Functional Requirements

**Tenant and onboarding**

- **FR-001**: System MUST let a company register itself and create its own isolated workspace.
- **FR-002**: System MUST create the company's workspace in the background and retry safely if the step fails.
- **FR-003**: System MUST route every request to the correct company workspace.

**Access and security**

- **FR-004**: System MUST require sign-in for all features except registration and sign-in.
- **FR-005**: System MUST support three roles: Super Admin, Tenant Admin, and Sales Rep, with the permissions defined in the RBAC matrix (`docs/02`).
- **FR-006**: System MUST keep sessions alive by refreshing credentials, and MUST let users sign out.
- **FR-007**: System MUST refuse any request that tries to use data from another company.
- **FR-008**: System MUST limit Sales Reps to records they own or are explicitly allowed to see.
- **FR-009**: System MUST record an audit entry for every critical business change, and audit entries MUST NOT be editable.
- **FR-010**: System MUST never store passwords in plain text.

**Leads, accounts, and contacts**

- **FR-011**: Users MUST be able to create, view, edit, and delete (soft delete) leads.
- **FR-012**: System MUST convert a lead into an account, a contact, and an optional opportunity in one all-or-nothing step.
- **FR-013**: System MUST prevent duplicate records when the same conversion is requested more than once.
- **FR-014**: Users MUST be able to create, view, edit, and delete accounts and contacts.
- **FR-015**: Contacts MUST be optionally linked to an account.

**Pipeline and activities**

- **FR-016**: Users MUST be able to create, view, edit, and delete opportunities.
- **FR-017**: System MUST show opportunities on a Kanban board and let users move them between stages.
- **FR-018**: Only Tenant Admins MUST be able to reopen a closed opportunity.
- **FR-019**: Users MUST be able to log activities (such as calls, meetings, and notes) against accounts, contacts, leads, and opportunities.
- **FR-020**: Users MUST be able to create tasks with due dates, mark them complete, and see their open tasks.

**Import, export, search, and dashboards**

- **FR-021**: Users MUST be able to import leads and contacts from CSV files. Imports run in the background and produce a report of accepted and rejected rows.
- **FR-022**: System MUST reject CSV uploads larger than 10 MB.
- **FR-023**: Users MUST be able to export records they are allowed to see as CSV files, run in the background.
- **FR-024**: Users MUST be able to search across accounts, contacts, leads, and opportunities from one search box, and results MUST respect their permissions.
- **FR-025**: System MUST show a dashboard of sales metrics scoped to the user's role.

### Key Entities *(include if feature involves data)*

- **Company (Tenant)**: A customer organization with its own isolated workspace, status, and subscription plan.
- **User**: A person who can sign in. A user can belong to one or more companies with a role in each.
- **Lead**: A potential customer not yet qualified. Has an owner, status, and source. Links to the account, contact, and opportunity created on conversion.
- **Account**: An organization the company sells to. Has an owner and one or more contacts.
- **Contact**: A person at an account. May be linked to an account.
- **Opportunity**: A possible deal with an amount, expected close date, stage, and owner.
- **Activity**: A logged call, meeting, or note linked to a record, with author and time.
- **Task**: A follow-up with a due date, owner, and completion state.
- **Audit Entry**: An unchangeable record of who changed what and when.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A new company can register and sign in to a usable workspace in under 5 minutes without staff help.
- **SC-002**: 100% of tests that try to read or change another company's data are refused.
- **SC-003**: 100% of lead conversions either create all linked records or none, including when repeated.
- **SC-004**: A sales rep can create a lead and convert it in under 2 minutes.
- **SC-005**: A user can move an opportunity to a new stage and see it saved in under 2 seconds.
- **SC-006**: A CSV import of 10,000 rows finishes in the background within 10 minutes and gives a clear accepted and rejected report.
- **SC-007**: Search returns results in under 1 second for 95% of queries.
- **SC-008**: Dashboard figures match the user's visible records in 100% of audit checks.
- **SC-009**: Every critical business change has an audit entry.

## Assumptions

- Companies manage their own users. Platform staff are the only Super Admins.
- Each company uses one currency and one timezone, set by its Tenant Admin (currency and timezone default values need confirmation, see `docs/05` D-14 and D-15).
- Email delivery and file storage use providers that are chosen later (see `docs/05` D-16 and D-17). This spec does not depend on a specific provider.
- Payments and billing are out of scope for the MVP (see `docs/05` D-18). Subscription records exist only to control access.
- Advanced features are out of scope for Phase 1: workflow builder, trigger engine, email and messaging integrations, ticketing, AI scoring and forecasting, advanced analytics, custom reports, hierarchical teams, and cross-server tenant moves.
- Backup target is 24 hours (recovery point) and 4 hours (recovery time) per company (see `docs/05` D-19).
- Session length defaults: short access sessions (15 minutes) and longer refresh sessions (7 days) (see `docs/02` D-05 and D-06).
- Dependencies: the product PRD in `docs/` is the source of business rules, RBAC matrix, and acceptance criteria AC-01 to AC-25.
