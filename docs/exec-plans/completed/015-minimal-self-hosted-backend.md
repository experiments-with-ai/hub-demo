# Exec Plan 015: Minimal Self-Hosted Backend

## Goal

Set up the Hub backend so it can run locally in a minimal self-hosted Convex configuration.

## In Scope

- Add a minimal Docker Compose setup for self-hosted Convex.
- Add backend commands needed to run against the local self-hosted instance.
- Document the local bootstrap flow, including env file expectations.

## Out of Scope

- Product-specific backend schema or functions.
- Frontend integration work beyond documenting the backend URL.
- Production deployment setup.

## Acceptance Criteria

- [x] The repo contains a minimal local self-hosted Convex Compose setup.
- [x] `packages/backend` contains the commands needed to deploy/codegen against the self-hosted backend.
- [x] The repo documents how to start the backend, generate an admin key, configure `.env.local`, and deploy the cold-start backend.

## Steps

- [x] Review the current backend bootstrap and the reference self-hosted setup.
- [x] Add the minimal self-hosted backend infrastructure and commands.
- [x] Document the local setup flow and usage.
- [x] Run required repo validation commands.

## Open Questions

- None.

## Decisions

- Keep the first slice backend-only and minimal.
- Use Docker Compose for the self-hosted Convex runtime, following the reference project pattern.

## Notes

- The backend package is intentionally still a cold-start scaffold; this task only makes that scaffold runnable locally.
- `INSTANCE_SECRET` for the self-hosted Convex container must be hex-encoded.
