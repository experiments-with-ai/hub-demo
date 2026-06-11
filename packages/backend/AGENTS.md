# Backend Workspace

This directory contains the cold-start bootstrap for the Hub backend package.

## Local expectations:

- Keep the scaffold generic until a task explicitly introduces backend behavior.
- Prefer small, explicit starter files over speculative domain structure.
- Add schema and functions only when a concrete backend slice is being built.

## Testing expectations:

- Keep unit-testable backend code at 100% unit-test coverage.
- Prefer testing exported handler functions with small unit mocks instead of coupling tests to Convex runtime internals.

## Development

Determine the active backend by inspecting `packages/backend/.env.local` before running anything — the variables present there name the deployment (cloud vs self-hosted). Do not assume; if it's ambiguous, read the Convex docs the CLI points to.

For self-hosted bootstrap, see `docs/references/backend-self-hosted.md`.
