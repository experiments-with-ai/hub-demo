# Exec Plan 012: Simplify bootstrap to cold start

## Goal

Reduce the new web and backend bootstraps to empty cold-start scaffolds without
product-domain routes, schema, or domain-specific placeholder content.

## In Scope

- Remove domain-specific frontend pages, entities, features, and copy.
- Remove backend domain folders, constants, and product schema details.
- Keep only minimal starter wiring, config, and agent guidance for each
  workspace.

## Out of Scope

- Installing or changing JavaScript dependencies.
- Adding new product behavior.

## Acceptance Criteria

- [x] `apps/web` remains a valid minimal starter without role or product domain
      content.
- [x] `packages/backend` remains a valid minimal starter without product schema
      or domain folders.
- [x] Repo validation still passes with the reduced cold-start scaffolds.

## Steps

- [x] Record the follow-up plan.
- [x] Strip the web workspace to a generic starter surface.
- [x] Strip the backend workspace to a generic Convex starter surface.
- [x] Re-run required validation and complete the plan.

## Open Questions

- None.

## Decisions

- Keep the workspace/tooling shell in place, but remove application semantics so
  the next implementation task starts from a clean base.

## Notes

- Validation completed with `make fmt`, `make lint`, `make test`, and
  `make build`.
- `harnesslint.json` now ignores dependency trees under `node_modules` so repo
  policy checks stay focused on source files.
- `make lint` skips `steiger` until the web workspace has an explicit
  `steiger.config.ts`, which keeps the cold start non-interactive in CI and
  terminal automation.
- `make build` emitted a non-fatal Go stat-cache warning because the sandbox
  cannot write to the global module cache, but the build still exited
  successfully.
