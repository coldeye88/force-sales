# Quickstart Validation Guide

## Prerequisites

- Go toolchain matching `go.mod`
- Go installed locally and available on `PATH`
- Local PostgreSQL and Redis installations, running and configured for development
- Test configuration and credentials; never use production secrets

## Setup

1. Install and start PostgreSQL and Redis as local services. Configure development connection settings for both.
2. Apply master and tenant database migrations using the repository's migration commands once they are defined.
3. Run `go test ./...` from the repository root.
4. Start the API and worker using their documented project commands once implemented.

## End-to-end scenarios

1. Register two companies and confirm each admin can access only its own workspace.
2. Attempt tenant A access using tenant B credentials or routing context; confirm access is refused.
3. Create and convert a lead; retry conversion and confirm no duplicate records.
4. Make a stale update after another user changes the record; confirm the stale save is rejected and prompts review.
5. Import a valid mixed-quality CSV; confirm accepted and rejected rows are reported. Confirm uploads over 10 MB are refused.
6. Export and search as a Sales Rep; confirm results and dashboard metrics respect their permissions.
7. Force a background job retry; confirm it completes without duplicate side effects.

Expected outcomes: all checks above pass; no cross-tenant information is disclosed; audit entries exist for critical changes. The current repository scaffold does not yet define migration or start commands, so those commands must be added by implementation before this guide is runnable end-to-end.