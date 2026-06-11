# Exec Plan 019: Harnesslint Coverage Gate

## Goal

Require 100% unit-test coverage for the repository-specific harness linter tooling.

## In Scope

- Add a Make target that verifies harnesslint Go coverage is exactly 100%.
- Wire the coverage gate into `make test`.
- Update root agent workflow documentation with the new command and coverage expectation.
- Add or adjust harnesslint tests until the coverage gate passes.

## Out of Scope

- Frontend tests and Vitest setup.
- Product application coverage requirements outside `packages/harness-linter`.

## Acceptance Criteria

- [x] `make test` fails if harnesslint coverage drops below 100%.
- [x] Root `AGENTS.md` documents the harnesslint coverage command and expectation.
- [x] Harnesslint tests pass with 100% coverage.
- [x] Required local checks pass: `make fmt`, `make lint`, `make test`, `make build`.

## Steps

- [x] Inspect current harnesslint coverage gaps.
- [x] Add a Make coverage gate for harnesslint.
- [x] Add tests for uncovered harnesslint behavior.
- [x] Update root workflow documentation.
- [x] Run and fix required local checks.

## Open Questions

- None.

## Decisions

### D-1: Use Go's built-in coverage tooling (2026-04-29)

- **Context:** The requested coverage target is for Go harnesslint tooling, not the frontend.
- **Options considered:**
  - A: Add a third-party coverage tool — rejected because Go already provides coverage profiles and function totals without another dependency.
  - B: Use `go test` and `go tool cover` — chosen because it is standard, dependency-free, and easy to wire into Make.
- **Decision:** Implement the gate with `go test -coverprofile` and `go tool cover -func`, enforcing `total: 100.0%`.

## Notes

- Frontend/Vitest coverage is intentionally excluded for this plan.
