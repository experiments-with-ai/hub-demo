# Exec Plan 007: Set up Codex Chrome DevTools MCP

## Goal

Set up Chrome DevTools MCP for Codex on this machine and update the repo docs so
the Codex workflow is discoverable from `AGENTS.md`.

## In Scope

- Create the execution plan for this task.
- Update the Chrome DevTools MCP setup guide to cover Codex.
- Update `AGENTS.md` to point at the Codex-aware setup doc.
- Register `chrome-devtools` in the local Codex MCP config.
- Verify the MCP server is listed in Codex after setup.

## Out of Scope

- Reworking the broader workflow docs.
- Adding browser validation prompts for every UI task.
- Updating unrelated MCP client configs beyond Codex.

## Acceptance Criteria

- [x] An active execution plan exists for this task.
- [x] `docs/tooling/chrome-devtools-mcp.md` explains Codex setup and verification.
- [x] `AGENTS.md` no longer frames the setup doc as OpenCode-only.
- [x] Local Codex config registers a `chrome-devtools` MCP server.
- [x] The configured MCP server is visible via Codex CLI.

## Steps

- [x] Read the task-start workflow and the existing Chrome DevTools MCP docs.
- [x] Update the repo docs for Codex.
- [x] Add the MCP server to local Codex config.
- [x] Verify the Codex MCP registration.
- [x] Run the required repo validation commands.
- [x] Move the finished plan to `docs/exec-plans/completed/`.

## Open Questions

- None.

## Decisions

- Prefer Codex's built-in `codex mcp add` flow over hand-editing `~/.codex/config.toml`.
- Point the Codex MCP entry at `/Users/tony/.nvm/versions/node/v20.19.0/bin/npx`
  so it does not depend on the app's inherited shell PATH.

## Notes

- `chrome-devtools-mcp` rejected the machine's original Node.js `v20.18.3`,
  so Node `v20.19.0` was installed via `nvm` and used for the MCP entry.
- Validation results:
  - `make fmt`
  - `make lint`
  - `make test`
  - `make build`
