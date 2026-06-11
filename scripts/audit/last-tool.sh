#!/usr/bin/env bash
# Print the last tool_use from a session jsonl.
# Prefer the most recent tool_use that has no matching tool_result —
# that's where execution stopped. Falls back to the last tool_use overall.
#
# Usage: last-tool.sh <session-jsonl>

set -euo pipefail

JSONL="${1:-}"
[ -f "$JSONL" ] || { echo "(no jsonl)"; exit 0; }

HERE="$(cd "$(dirname "$0")" && pwd)"
TRACE="$(mktemp -t hub-lasttool.XXXXXX)"
trap 'rm -f "$TRACE"' EXIT
"$HERE/extract-tools.sh" "$JSONL" > "$TRACE" 2>/dev/null || { echo "(extract failed)"; exit 0; }

DONE_IDS="$(jq -r 'select(.type=="tool_result") | .tool_use_id' "$TRACE")"

UNMATCHED_LAST="$(
  jq -r 'select(.type=="tool_use") | .id' "$TRACE" \
  | awk -v done_ids="$DONE_IDS" '
      BEGIN { n=split(done_ids, arr, "\n"); for (i=1;i<=n;i++) d[arr[i]]=1 }
      { if (!($0 in d)) last=$0 } END { print last }
    '
)"

if [ -n "$UNMATCHED_LAST" ]; then
  jq -r --arg id "$UNMATCHED_LAST" '
    select(.type=="tool_use" and .id==$id)
    | "\(.name) " + ((.input // {}) | tostring | .[0:240])
  ' "$TRACE"
else
  jq -r '
    select(.type=="tool_use")
    | "\(.name) " + ((.input // {}) | tostring | .[0:240])
  ' "$TRACE" | tail -1
fi
