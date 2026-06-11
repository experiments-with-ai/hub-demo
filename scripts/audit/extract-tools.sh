#!/usr/bin/env bash
# Extract tool_use + tool_result events from a Claude Code session jsonl.
# Output: one JSON per line:
#   {"type":"tool_use","name":"Bash","input":{...},"id":"toolu_..."}
#   {"type":"tool_result","tool_use_id":"toolu_...","content":"..."}
#
# Usage: extract-tools.sh path/to/<sid>.jsonl

set -euo pipefail

JSONL="$1"
[ -f "$JSONL" ] || { echo "missing jsonl: $JSONL" >&2; exit 2; }

jq -c '
  if .type == "assistant" then
    (.message.content // []) | .[]?
    | select(.type == "tool_use")
    | {type: "tool_use", name: .name, input: .input, id: .id}
  elif .type == "user" then
    (.message.content // []) | .[]?
    | select(.type == "tool_result")
    | {
        type: "tool_result",
        tool_use_id: .tool_use_id,
        content: (
          if (.content | type) == "string" then .content
          else (.content // []) | map(.text? // "") | join("\n")
          end
        )
      }
  else empty end
' "$JSONL"
