# Exec Plan 011: Bootstrap web and backend

## Goal

Bootstrap the reserved `apps/web` and `packages/backend` workspaces into real
starter projects that match Hub's documented architecture, design, and product
direction.

## In Scope

- Create the initial web workspace structure with Vite, React, TypeScript, and
  Feature-Sliced Design folders.
- Create the initial backend workspace structure for a Convex-based TypeScript
  project.
- Add minimal starter source files, config, and docs that make each workspace
  legible to the next engineer or agent.
- Keep root validation commands usable while frontend dependencies are not yet
  installed locally.

## Out of Scope

- Implementing real product flows, routing, authentication, or Convex business
  logic.
- Installing npm packages or generating a lockfile from the network.
- Adding shadcn/ui components beyond the design-token and styling baseline.

## Acceptance Criteria

- [x] `apps/web` contains a real starter app structure with `src/app`,
      `src/pages`, `src/widgets`, `src/features`, `src/entities`, and
      `src/shared`.
- [x] `packages/backend` contains a real Convex-oriented starter structure with
      a schema/config baseline and domain placeholders.
- [x] The repo includes the configuration files needed to understand how the
      new workspaces are intended to build and evolve.
- [x] Root validation commands remain usable in an environment where frontend
      dependencies have not been installed yet.

## Steps

- [x] Create and track the execution plan.
- [x] Scaffold the web workspace and align its styling baseline with repo docs.
- [x] Scaffold the backend workspace and encode initial domain placeholders.
- [x] Update repo wiring or docs affected by the new workspaces.
- [x] Run required validation, fix issues, and complete the plan record.

## Open Questions

- None. This task will add starter structure only and leave runtime dependency
  installation for a later step.

## Decisions

- Use a manual scaffold instead of generator output so the bootstrap stays
  reviewable and does not depend on network access.
- Prefer `corepack pnpm` as the repo-safe pnpm entrypoint because `pnpm` is not
  guaranteed to be installed globally.

## Notes

- Validation may need to degrade gracefully for frontend architecture checks
  until workspace dependencies are installed.
- Validation completed with `make fmt`, `make lint`, `make test`, and
  `make build`.
- `make lint` now skips `steiger` until `apps/web/node_modules` exists, which
  keeps the repo usable before the frontend workspace is installed locally.
- `make build` emitted a non-fatal Go stat-cache warning because the sandbox
  cannot write to the global module cache, but the build still exited
  successfully.
