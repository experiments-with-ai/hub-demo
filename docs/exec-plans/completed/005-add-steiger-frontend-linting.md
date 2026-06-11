# Exec Plan 005: Add frontend architecture linting

## Goal

Adopt `steiger` as the frontend architecture validation tool and make it part of
the documented repo tooling and end-of-task validation flow.

## In Scope

- Update `Makefile` with a frontend architecture lint command.
- Include the frontend architecture lint in repo linting and CI commands.
- Update `AGENTS.md` tooling and quality-check documentation.
- Update `docs/FRONTEND.md` to record `steiger` as the chosen enforcement tool.

## Out of Scope

- Installing frontend package dependencies.
- Adding a full `steiger` configuration before the frontend app exists.
- Enforcing FSD rules in code that has not been created yet.

## Acceptance Criteria

- [x] Repo commands document a `steiger`-based frontend architecture check.
- [x] `make lint` includes the frontend architecture validation step.
- [x] End-of-task quality checks include the frontend architecture validation step.
- [x] `docs/FRONTEND.md` states that `steiger` is the intended frontend architecture linter.

## Steps

- [x] Create the execution plan.
- [x] Update the repo commands to include frontend architecture linting.
- [x] Update repo documentation to describe `steiger` usage.

## Open Questions

- The exact `steiger` config file and package wiring can be added once `apps/web` exists.

## Decisions

- Use `steiger` as the default frontend architecture linter for Feature-Sliced Design validation.
- Keep the initial integration lightweight until the frontend workspace exists.

## Notes

- This task updates the repo workflow and documentation so the rule is tracked now and can be fully implemented when the frontend app lands.
