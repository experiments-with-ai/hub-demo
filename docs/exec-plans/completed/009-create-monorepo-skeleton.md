# Exec Plan 009: Create monorepo skeleton

## Goal

Create the initial Hub monorepo structure described in the architecture and PRD,
including the final placeholder app/package workspaces and relocated harness
linter, while keeping the existing root developer commands working.

## In Scope

- Add `apps/web/` as the frontend placeholder workspace.
- Add `packages/backend/` as the backend placeholder workspace.
- Move the Go harness linter and fixer into `packages/harness-linter/`.
- Update root command wiring so lint, test, and build still work from the repo
  root.
- Add minimal placeholder docs that explain the new workspace directories.

## Out of Scope

- Bootstrapping the frontend app with Vite, React, or `pnpm`.
- Adding Convex schema, functions, or backend business logic.
- Changing product behavior or introducing new runtime APIs.

## Acceptance Criteria

- [x] The repo contains `apps/web/`, `packages/backend/`, and
      `packages/harness-linter/`.
- [x] Root `make lint`, `make test`, and `make build` still work after the
      harness move.
- [x] The harness linter and fixer compile and run from their new location.
- [x] Placeholder app directories clearly describe their intended future use.

## Steps

- [x] Create the execution plan for the repo reshape.
- [x] Add placeholder monorepo directories for the web and backend areas.
- [x] Move harness linter source and tests under `packages/harness-linter/`.
- [x] Finalize non-frontend workspaces under `packages/`.
- [x] Update imports and root command wiring for the new harness location.
- [x] Run required validation and close out the plan.

## Open Questions

- None. This task intentionally adds structure only and defers app bootstrap.

## Decisions

- Keep the root Go module in place for now so repo-level commands continue to
  work while tool ownership moves under `packages/`.
- Keep `apps/web/` under `apps/` and place non-frontend workspaces under
  `packages/`.
- Use placeholder `README.md` files for reserved app workspaces instead of fake
  starter apps.

## Notes

- `apps/web` remains a placeholder, so the existing frontend architecture lint
  check should continue to degrade gracefully until the real workspace exists.
- Validation completed with `make fmt`, `make lint`, `make test`, and
  `make build`. `make build` emitted a non-fatal Go stat-cache warning because
  the sandbox cannot write to the global module cache, but the build exited
  successfully.
