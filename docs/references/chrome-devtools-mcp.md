# Chrome DevTools MCP

## Purpose

Use Chrome DevTools MCP to let agents inspect and validate real browser behavior
instead of reasoning only from code.

This gives agents direct access to page navigation, DOM snapshots, screenshots,
console output, network activity, and performance traces.

## Why Hub Uses It

This follows the same direction described in `docs/references/harness-engineering.md`:

- make the UI legible to agents
- tighten the validate-observe-fix loop for frontend work
- reduce purely manual browser QA for routine checks

## Requirements

- Node.js `20.19+`
- `npm`/`npx`
- Google Chrome
- an MCP-capable agent client

## Codex Setup

Codex has built-in MCP management and stores user config in
`~/.codex/config.toml`.

Register Chrome DevTools MCP with the CLI:

```bash
codex mcp add chrome-devtools -- npx -y chrome-devtools-mcp@latest
```

If you prefer to edit the config directly, Codex will store an equivalent entry
under the MCP server section in `~/.codex/config.toml`.

## Codex Quick Verification

1. Run `codex mcp list`.
2. Confirm that `chrome-devtools` appears in the configured server list.
3. Restart Codex if it was already open before the MCP server was added.
4. Use a browser task prompt such as:

```text
Open https://example.com, take a snapshot, and report any console errors.
```

The browser starts automatically when the first MCP tool that needs Chrome is
used.

## OpenCode Setup

OpenCode reads user config from `~/.config/opencode/opencode.json`.

Add this MCP entry:

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "chrome-devtools": {
      "type": "local",
      "command": ["npx", "-y", "chrome-devtools-mcp@latest"]
    }
  }
}
```

If your config already contains other fields, merge the `mcp.chrome-devtools`
entry into the existing JSON instead of replacing the file.

## Quick Verification

1. Restart OpenCode after updating the config.
2. Run `opencode mcp list`.
3. Confirm that `chrome-devtools` appears in the configured server list.
4. Use a browser task prompt such as:

```text
Open https://example.com, take a snapshot, and report any console errors.
```

The browser starts automatically when the first MCP tool that needs Chrome is
used.

## Agent-Agnostic Pattern

Chrome DevTools MCP is not specific to OpenCode.

Any MCP-capable agent can use the same server. The reusable setup pattern is:

1. Install or invoke `chrome-devtools-mcp`.
2. Register it in the client's MCP config.
3. Restart the client.
4. Verify that browser tools are exposed.

The main thing that changes between agent clients is the configuration format.
The server command stays the same in most cases:

```json
{
  "command": "npx",
  "args": ["-y", "chrome-devtools-mcp@latest"]
}
```

## Useful Modes

### Default Mode

Use the default config when the agent can launch its own Chrome instance.

### Headless Or Slim Mode

For lighter browser tasks, you can run a smaller tool surface:

```json
{
  "command": "npx",
  "args": ["-y", "chrome-devtools-mcp@latest", "--slim", "--headless"]
}
```

### Connect To A Running Browser

If the agent should attach to an already running Chrome instance instead of
launching its own, use `--browser-url` and start Chrome with a debugging port.

Example MCP args:

```json
{
  "command": "npx",
  "args": [
    "-y",
    "chrome-devtools-mcp@latest",
    "--browser-url=http://127.0.0.1:9222"
  ]
}
```

## Safety Notes

- Do not browse sensitive accounts in a browser session you expose to MCP tools.
- If you open a remote debugging port manually, use a separate Chrome user data
  directory.
- Prefer isolated or task-specific browsing sessions when validating app flows.

## Related Docs

- `docs/references/chrome-devtools-mcp.md`
- `docs/references/harness-engineering.md`
