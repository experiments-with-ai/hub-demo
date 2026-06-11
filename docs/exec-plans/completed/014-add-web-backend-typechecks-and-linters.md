# Exec Plan 014: Add Web And Backend Typechecks And Linters

## Goal

Add repository-integrated frontend and backend static validation so Hub runs web `typecheck`, web `steiger`, and web/backend `biome` checks through the existing workflow.

## In Scope

- Add an active plan for this task.
- Wire frontend validation into the current `apps/hub-web` workspace.
- Add backend `typecheck` and `biome` scripts.
- Update repo-level lint commands so the checks run from `make lint`.
- Add the minimal config needed for `biome` and `steiger` to run in the current repo.

## Out of Scope

- Adding new product behavior to the frontend or backend.
- Reworking the backend scaffold beyond what validation requires.
- Expanding frontend architecture beyond the minimum needed for `steiger` to run.

## Acceptance Criteria

- [x] `apps/hub-web` exposes `typecheck`, `biome`, and `steiger` lint entrypoints.
- [x] `packages/backend` exposes `typecheck` and `biome` lint entrypoints.
- [x] `make lint` runs Go linting, harness linting, frontend `typecheck`, frontend `biome`, frontend `steiger`, backend `typecheck`, and backend `biome` when dependencies are installed.
- [x] Repo docs and command paths no longer refer to the wrong frontend workspace for active validation.

## Steps

- [x] Add repo plan and confirm current workspace layout.
- [x] Add frontend and backend package scripts plus shared config.
- [x] Add a minimal `steiger` config that works with the current frontend layout.
- [x] Update repo-level lint commands and active doc references.
- [x] Run required validation and fix any resulting issues.

## Open Questions

- Resolved: the current frontend needed a small FSD-aligned reshuffle under `src/app` and `src/shared` for `steiger` to pass cleanly without disabling the ruleset broadly.

## Decisions

- Reuse the existing `apps/hub-web` workspace instead of introducing a second frontend path.
- Follow the reference project pattern by exposing package-local `typecheck` and `biome` scripts, while keeping repo orchestration in `make`.

## Notes

- Existing repo docs still mix `apps/web` and `apps/hub-web`; the active validation path should describe the real workspace.
