# Exec Plan 018: Harden Harnesslint Exec Plan Invariants

## Goal

Extend `harnesslint` so it enforces execution-plan lifecycle invariants and broken operational doc paths with descriptive failure messages, then align the repo state to pass the stricter checks.

## In Scope

- Add harnesslint rules for execution plan IDs and lifecycle state
- Add harnesslint coverage for broken paths in operational docs
- Update workflow docs to match the stricter lint invariant
- Clean up current execution plans and stale operational doc paths so repo lint passes

## Out of Scope

- Product feature work outside repo workflow and lint enforcement
- New autofix behavior for the added harnesslint rules

## Acceptance Criteria

- [x] `harnesslint` reports duplicate execution plan IDs with a descriptive message
- [x] `harnesslint` reports any active execution plan at lint time with a descriptive message
- [x] `harnesslint` reports fully complete plans left in `active/`
- [x] `harnesslint` reports open checkboxes in `completed/`
- [x] `harnesslint` reports broken operational doc paths with a descriptive message
- [x] Harness linter tests cover the new rules and current repo smoke test passes
- [x] Repo workflow/docs and execution plan state align with the stricter lint rules

## Steps

- [x] Add an execution plan record for this harnesslint change
- [x] Implement execution-plan and operational-doc lint rules with descriptive messages
- [x] Add targeted harnesslint tests for each new rule
- [x] Update workflow docs to reflect the final lint invariant
- [x] Clean up current plan/doc state so the repo satisfies the new rules
- [x] Run required validation and complete the plan record

## Open Questions

- None

## Decisions

- Treat root `README.md`, all `AGENTS.md` and `CLAUDE.md`, and `docs/workflow/*.md` as operational docs for path validation
- Check inline code path references in operational docs and keep AGENTS markdown-link validation under the existing broken-link rule
- Require zero files in `docs/exec-plans/active/` during the final harness lint run

## Notes

- Repo cleanup included moving finished plans out of `active/`, renumbering the todo UI plan to avoid a duplicate `015`, and fixing stale workflow/backend path references.
