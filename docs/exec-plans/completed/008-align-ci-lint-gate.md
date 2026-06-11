# Exec Plan 008: Align CI lint gate

## Goal

Make the GitHub Actions lint gate match the repository's canonical local lint
gate so local and CI validation do not drift when `apps/web` is added.

## In Scope

- Create the execution plan for this task.
- Update the CI workflow so the lint job uses the repo's canonical lint entrypoint.
- Run the required validation commands after the workflow change.

## Out of Scope

- Splitting lint into multiple separate CI jobs.
- Reworking unrelated build or test jobs.
- Adding frontend dependencies before `apps/web` exists.

## Acceptance Criteria

- [x] An active execution plan exists for this task.
- [x] The GitHub Actions lint job calls the same canonical lint gate used locally.
- [x] The CI workflow no longer duplicates only part of `make lint`.
- [x] Required repo validation passes after the change.

## Steps

- [x] Inspect the current CI workflow and local lint entrypoint.
- [x] Update the CI workflow.
- [x] Run required validation.
- [x] Move the completed plan to `docs/exec-plans/completed/`.

## Open Questions

- None.

## Decisions

- Treat `make lint` as the single source of truth for the lint gate.

## Notes

- The current CI job runs `golangci-lint` and `make lint-harness`, but it does
  not invoke the conditional frontend architecture lint inside `make lint`.
- Validation results:
  - `make fmt`
  - `make lint`
  - `make test`
  - `make build`
