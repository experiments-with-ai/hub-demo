# Exec Plan 020: Backend Unit Coverage

## Goal

Require 100% unit-test coverage for backend unit-testable code without adding frontend tests.

## In Scope

- Add Vitest coverage tooling to `packages/backend`.
- Add unit tests for backend todo handlers.
- Wire backend coverage into `make test`.
- Update root and backend agent instructions with backend coverage expectations.

## Out of Scope

- Frontend tests and frontend Vitest setup.
- Integration tests against a live Convex deployment.

## Acceptance Criteria

- [x] `make test` runs backend and harnesslint coverage gates.
- [x] Backend unit-testable code has a 100% coverage gate.
- [x] Root and backend `AGENTS.md` document the backend coverage command and expectation.
- [x] Required local checks pass: `make fmt`, `make lint`, `make test`, `make build`.

## Steps

- [x] Add backend Vitest coverage dependencies and config.
- [x] Export testable backend handlers and add unit tests.
- [x] Add backend coverage Make target and wire it into `make test`.
- [x] Update agent documentation.
- [x] Run and fix required local checks.

## Open Questions

- None.

## Decisions

### D-1: Test backend handlers as unit code (2026-04-29)

- **Context:** Convex function wrappers are not useful unit-test targets by themselves.
- **Options considered:**
  - A: Mock Convex runtime around exported wrapper objects — rejected because it couples tests to generated/runtime internals.
  - B: Export handler functions and keep Convex wrappers thin — chosen because it tests backend behavior directly with minimal code changes.
- **Decision:** Export todo handler functions from `convex/todos.ts` and unit-test those handlers with small `ctx.db` mocks.

## Notes

- Frontend/Vitest setup remains intentionally excluded.
