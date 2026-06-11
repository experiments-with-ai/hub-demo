# Exec Plan 001: Add architecture document

## Goal

Create a root `ARCHITECTURE.md` that describes the intended Hub monorepo shape,
main applications, core boundaries, and chosen technology stack.

## In Scope

- Add `ARCHITECTURE.md` at the repository root.
- Capture the planned monorepo layout for frontend, backend, and harness tooling.
- Document the current role model for the client application.
- Link the architecture doc from `AGENTS.md`.

## Out of Scope

- Implementing the monorepo structure itself.
- Final package naming or build tooling decisions beyond the current stated stack.
- Detailed API contracts, schema design, or deployment architecture.

## Acceptance Criteria

- [x] Root `ARCHITECTURE.md` exists and explains the planned monorepo structure.
- [x] The document names the frontend, backend, and harness-linter parts of the system.
- [x] The document captures the chosen stack and intended boundaries clearly enough for future tasks.
- [x] `AGENTS.md` links to the architecture doc.

## Steps

- [x] Create the execution plan for this documentation task.
- [x] Draft `ARCHITECTURE.md` with repo structure, responsibilities, and stack choices.
- [x] Update `AGENTS.md` so the document is discoverable from the repo entrypoint.

## Open Questions

- None for this initial architecture map.

## Decisions

- Use a root `ARCHITECTURE.md` as the top-level architecture map, aligned with the Harness Engineering guidance referenced by this repo.
- Keep the document high level and stable; detailed implementation docs can be added later under `docs/` as the system grows.

## Notes

- This plan covers documentation only and does not create code or packages yet.
