# Exec Plan 006: Add Chrome DevTools MCP setup

## Goal

Add a durable repo-local setup guide and reference for Chrome DevTools MCP, wire
it into `AGENTS.md`, and configure it for OpenCode on this machine.

## In Scope

- Add a setup guide for Chrome DevTools MCP under `docs/tooling/`.
- Add a reference doc under `docs/references/` based on the upstream README.
- Update `AGENTS.md` to mention Chrome DevTools MCP in the repo tooling.
- Configure OpenCode user config to register the MCP server.

## Out of Scope

- Adding browser validation to every workflow doc.
- Writing frontend-specific validation prompts or task recipes.
- Configuring other MCP clients on this machine.

## Acceptance Criteria

- [x] A repo-local setup guide explains how to enable Chrome DevTools MCP quickly.
- [x] A repo-local reference captures the upstream usage model for the tool.
- [x] `AGENTS.md` points to the setup guide in the tooling section.
- [x] OpenCode user config includes a `chrome-devtools` MCP server entry.

## Steps

- [x] Create the execution plan.
- [x] Add the Chrome DevTools MCP setup guide.
- [x] Add the Chrome DevTools MCP reference doc.
- [x] Update `AGENTS.md`.
- [x] Update OpenCode config and verify the MCP registration.

## Open Questions

- None for the initial OpenCode setup.

## Decisions

- Use the upstream default local MCP command: `npx -y chrome-devtools-mcp@latest`.
- Keep the setup client-agnostic in the docs, while documenting OpenCode first.

## Notes

- This task makes browser-legible validation setup discoverable in-repo.
