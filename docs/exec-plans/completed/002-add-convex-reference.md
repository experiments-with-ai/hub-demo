# Exec Plan 002: Add Convex reference

## Goal

Add the provided Convex LLM reference listing to `docs/references/` as a durable
repository-local source, and add the `shadcn/ui` LLM reference as well.

## In Scope

- Create a Convex reference file under `docs/references/`.
- Create a `shadcn/ui` reference file under `docs/references/`.
- Preserve the provided content as reference artifacts.

## Out of Scope

- Editing or curating the referenced Convex documentation.
- Adding new repo rules or architecture guidance based on the reference.

## Acceptance Criteria

- [x] `docs/references/convex-llms.txt` exists.
- [x] The file contains the provided Convex documentation listing.
- [x] `docs/references/shadcn-ui-llms.txt` exists.
- [x] The file contains the fetched `shadcn/ui` documentation listing.

## Steps

- [x] Create the execution plan.
- [x] Add the Convex reference file.
- [x] Add the `shadcn/ui` reference file.

## Open Questions

- None.

## Decisions

- Store this artifact in `docs/references/` because it is source material, not an adopted repo principle.

## Notes

- This task adds a reference document only.
