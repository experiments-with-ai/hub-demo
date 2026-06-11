# Hub Architecture

## Purpose

This document is the top-level architecture map for Hub.

It describes the intended monorepo shape, the main system parts, and the
boundaries we want future implementation work to preserve. It should stay short,
stable, and easy for both humans and agents to navigate.

## Repository Shape

Hub is planned as a monorepo with three primary parts:

1. Client application
2. Backend application
3. Harness linter

Proposed top-level layout:

```text
apps/
  web/
packages/
  backend/
  harness-linter/
docs/
AGENTS.md
ARCHITECTURE.md
```

JavaScript workspace wiring now uses `pnpm` workspaces (via `corepack pnpm`
where needed). This document still focuses on architectural boundaries more than
build-tool details.

## System Parts

### 1. Client Application

The client application is the main user-facing surface for Hub.

Planned roles:

- Admin
- Manager
- Member

Notes:

- `Manager` is planned for a later phase, but the frontend architecture should
  leave room for it from the start.
- Role-specific behavior should be expressed through routing, permissions, and
  feature access, not separate frontend applications.

Planned stack:

- React
- TypeScript
- Vite
- `shadcn/ui`
- React Router

Chosen frontend architecture:

- Feature-Sliced Design

Primary responsibilities:

- Authentication entrypoints and session-aware navigation
- Member self-service flows
- Staff/admin operational workflows
- Role-aware routing and page access
- UI for check-in, subscriptions, member profiles, and operational history

Frontend architectural expectations:

- One application with role-based areas, not multiple disconnected frontends
- Feature-Sliced Design is the default code organization model for the client app
- `steiger` is the intended architecture validation tool for frontend FSD boundaries
- Clear route structure for public, authenticated, and role-restricted sections
- Reusable UI primitives and domain-oriented feature modules
- API and data access kept behind explicit client-side boundaries rather than
  spread across arbitrary components

See `docs/FRONTEND.md` for the frontend-specific structure and boundaries.

### 2. Backend

The backend is planned on Convex.

Planned stack:

- Convex
- SQLite through Convex's default built-in database layer

Primary responsibilities:

- Persist members, subscriptions, check-ins, and audit history
- Enforce business rules and role permissions
- Serve the client application's read and write workflows
- Keep operational state legible and queryable

Backend architectural expectations:

- Business rules should live on the backend, not only in the UI
- Data mutations should be explicit and auditable
- Role and permission checks should be enforced server-side
- Data model changes should preserve the historical record required by the PRD

### 3. Harness Linter

The repository will include a custom harness linter written in Go.

Planned stack:

- Go

Primary responsibilities:

- Enforce repo-specific documentation and harness rules
- Check structural expectations for agent-legible repository artifacts
- Help convert important conventions from prose into mechanical enforcement

Architectural expectations:

- Keep lint rules specific to Hub's workflow and repository invariants
- Prefer clear diagnostics that tell the next agent or engineer how to fix the
  problem
- Use the linter to enforce important repo rules instead of relying only on docs

## Boundaries

The system should preserve these high-level boundaries:

- The client application owns presentation, interaction flow, and local UI state.
- The backend owns business logic, persistence, and authorization decisions.
- The harness linter owns repository-policy enforcement, not product runtime
  behavior.

This means:

- The frontend should not become the source of truth for subscription or
  check-in rules.
- The backend should not embed presentation concerns.
- Linter rules should validate repository invariants, not replace application
  tests.

## Near-Term Direction

As implementation begins, follow-up docs will likely be needed for:

- Route and role model details for the client app
- Convex data model and domain boundaries
- Shared naming conventions between frontend and backend
- Harness-linter rule catalog and enforcement scope

Those details should live in focused docs under `docs/` once they are concrete.
