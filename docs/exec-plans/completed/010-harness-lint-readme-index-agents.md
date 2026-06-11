# Exec Plan 010: Forbid Nested Readme and Index Files

## Goal

Update the harness linter so non-root `README.md` or `index.md` files are rejected
and contributors are directed to place that directory guidance in `AGENTS.md`
instead.

## In Scope

- Add a lint rule for case-insensitive non-root `README.md` and `index.md` files.
- Provide a descriptive lint message that explains the migration to `AGENTS.md`.
- Update harness linter tests for the new rule.
- Migrate current repo offenders into directory-local `AGENTS.md` and `CLAUDE.md`
  files so the repo remains lint-clean.

## Out of Scope

- Auto-merging or auto-fixing nested `README.md` and `index.md` files.
- Changing root-level `README.md`.
- Broader documentation restructuring beyond the directories that currently
  violate the new rule.

## Acceptance Criteria

- [x] `harnesslint` reports an error for any non-root `README.md` or `index.md`
      file regardless of filename casing.
- [x] The lint message tells contributors to move the content into a local
      `AGENTS.md` and merge with an existing `AGENTS.md` when present.
- [x] The current repository contains no non-root `README.md` or `index.md`
      files, with their guidance migrated into `AGENTS.md`.
- [x] Harness linter tests cover the new behavior and the repo smoke test passes.

## Steps

- [x] Add the nested readme/index detection to the linter walk.
- [x] Add tests for nested `README.md`, nested `index.md`, root exceptions, and
      case-insensitive matching.
- [x] Replace current non-root `README.md` files with local `AGENTS.md` and
      matching `CLAUDE.md`.
- [x] Run the required repo validation sequence.

## Open Questions

- None.

## Decisions

- The rule will be lint-only for now; no automatic fix will attempt content
  merges.

## Notes

- Existing nested `README.md` files in app and package placeholder directories
  need to move so the new rule does not immediately fail the repo smoke test.
- Completed in commit `5fe523b` (`Add harness rule for nested guide files`).
