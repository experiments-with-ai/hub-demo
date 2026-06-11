# Hub Frontend Architecture

## Purpose

This document defines how the Hub client application should be structured.

It complements `ARCHITECTURE.md` and `docs/DESIGN.md` by describing the frontend
code organization approach, boundaries, and implementation defaults that should
stay stable as the app grows.

## Chosen Architecture

Hub frontend uses Feature-Sliced Design.

Reference:

- `docs/references/feature-sliced-design-llms.txt`

Validation tool:

- `steiger`: https://github.com/feature-sliced/steiger

We use FSD because the client application is expected to grow across multiple
roles, workflows, and product areas. The goal is to keep the codebase legible,
domain-oriented, and resistant to chaotic growth.

When the frontend workspace exists, FSD compliance should be checked with
`steiger` as part of the repository validation flow.

## Frontend Scope

The frontend is one application with role-based areas, not several unrelated
applications.

Planned role areas:

- Member
- Admin
- Manager later

The frontend owns:

- routing
- page composition
- local UI state
- user interaction flow
- presentation and component behavior

The frontend does not own:

- business truth for subscriptions and check-ins
- authorization decisions as the final source of truth
- persistent workflow rules that belong on the backend

## FSD Layers

The frontend should follow the standard FSD layered model where it fits the app:

- `app`
- `pages`
- `widgets`
- `features`
- `entities`
- `shared`

Usage intent:

- `app`: app bootstrap, providers, routing, global styles, and top-level wiring
- `pages`: route-level screens
- `widgets`: large composed UI blocks used across pages
- `features`: user actions and task-focused interactions
- `entities`: business entities and their presentation or model helpers
- `shared`: reusable technical and UI foundations

We should prefer the smallest useful abstraction level and avoid creating layers,
slices, or segments that exist only as ceremony.

## Slices And Boundaries

Code should be grouped by business meaning, not by technical file type alone.

This means:

- prefer domain slices over folders like `components/`, `hooks/`, and `utils/` as the main app structure
- keep public APIs explicit for slices that are consumed elsewhere
- avoid cross-imports that bypass intended boundaries
- avoid horizontal desegmentation where all forms, hooks, or modals for unrelated business areas are mixed together

Practical rule:

- if code exists to support one user task or one business concept, it should live near that task or concept

## Routing Model

Routing should stay explicit and role-aware.

Expected route classes:

- public routes
- authenticated routes
- role-restricted routes

Route organization should map cleanly into `pages` and should not leak page-level
concerns into `shared`.

## Data And Backend Integration

Convex is the backend source of truth.

Frontend integration rules:

- read data through explicit client-side data access points
- keep backend interaction close to the slice that owns the user-facing behavior
- do not spread backend calls arbitrarily across unrelated UI primitives
- do not duplicate backend business rules in client state just for convenience

Where data logic becomes broadly reusable, prefer promoting it carefully rather
than placing everything in global shared folders too early.

## UI And Design System Usage

The frontend should implement the visual rules from `docs/DESIGN.md`.

Important defaults:

- primary color: `oklch(0.2736 0.0644 152.55)`
- heading font: `Playfair Display`
- body font: `Noto Sans`
- default corner radius: none

`shadcn/ui` is the component base, but it must be adapted to Hub rather than used
as an untouched default kit.

## Suggested Project Shape

An initial direction for `apps/hub-web/src`:

```text
src/
  app/
  pages/
  widgets/
  features/
  entities/
  shared/
```

This is a starting point, not a promise that every layer must be populated from
day one.

## Anti-Patterns

Avoid these patterns:

- organizing the app primarily by technical role instead of business slices
- pushing business logic into presentational components
- building role-specific mini-apps with duplicated code paths
- using `shared` as a dumping ground for unrelated logic
- bypassing slice public APIs with deep imports when a boundary should exist

## Validation

Frontend architectural rules should not live only in prose.

Hub uses `steiger` as the intended architecture linter for the frontend so that
FSD boundary violations can become part of normal validation instead of manual
review memory.

Repository command:

```bash
make lint-frontend-arch
```

Until `apps/hub-web` exists, this command may be a no-op in practice. Once the
frontend workspace is added, `steiger` should be installed there and this check
should run as a normal required validation step.

## Near-Term Follow-Ups

As the frontend is implemented, follow-up docs may define:

- route map and access model
- naming rules for slices and public APIs
- Convex query and mutation placement conventions
- testing approach for pages, features, and shared UI
- mechanical enforcement for import boundaries

Those should be added once the frontend codebase exists and real patterns have
stabilized.
