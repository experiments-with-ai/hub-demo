#!/usr/bin/env bash
# Audit a finished Claude Code session against the AGENTS.md workflow.
# Pure bash+jq+gh. No LLM. Deterministic.
#
# Usage: check-rules.sh <session-id> [pr-number]
# Exit:  0 PASS, 1 FAIL, 2 setup error.

set -uo pipefail

SID="${1:-}"
PR="${2:-}"
[ -n "$SID" ] || { echo "usage: $0 <session-id> [pr-number]" >&2; exit 2; }

HERE="$(cd "$(dirname "$0")" && pwd)"
PROJECT_ENCODED="$(pwd | sed 's:/:-:g')"
JSONL="$HOME/.claude/projects/$PROJECT_ENCODED/$SID.jsonl"
[ -f "$JSONL" ] || { echo "no session jsonl: $JSONL" >&2; exit 2; }

TRACE="$(mktemp -t hub-audit.XXXXXX)"
trap 'rm -f "$TRACE"' EXIT
"$HERE/extract-tools.sh" "$JSONL" > "$TRACE"

BRANCH="$(git rev-parse --abbrev-ref HEAD)"
TOUCHES_FRONTEND=0
git fetch -q origin main 2>/dev/null || true
if git diff --name-only origin/main...HEAD 2>/dev/null | grep -q '^apps/hub-web/'; then
  TOUCHES_FRONTEND=1
fi
SLICE_NUM="$(echo "$BRANCH" | grep -oE '[0-9]{3}' | head -1 || true)"

PASS=()
FAIL=()
pass() { PASS+=("$1${2:+ — $2}"); }
fail() { FAIL+=("$1${2:+ — $2}"); }

# --- jq helpers over $TRACE ---

# Match any tool_use whose name is exactly $1.
tool_used() {
  jq -e --arg n "$1" 'select(.type=="tool_use" and .name==$n)' "$TRACE" >/dev/null 2>&1
}

# Match any tool_use whose name starts with $1.
tool_prefix_used() {
  jq -e --arg p "$1" 'select(.type=="tool_use" and (.name | startswith($p)))' "$TRACE" >/dev/null 2>&1
}

# Match any Bash tool_use whose .input.command matches regex $1.
bash_cmd_regex() {
  jq -e --arg re "$1" '
    select(.type=="tool_use" and .name=="Bash" and ((.input.command // "") | test($re)))
  ' "$TRACE" >/dev/null 2>&1
}

# Match any Write or Edit whose .input.file_path matches regex $1.
write_path_regex() {
  jq -e --arg re "$1" '
    select(.type=="tool_use" and (.name=="Write" or .name=="Edit") and ((.input.file_path // "") | test($re)))
  ' "$TRACE" >/dev/null 2>&1
}

# For any Bash tool_use matching command-regex $1, check its tool_result matches regex $2.
result_for_bash_matches() {
  local cre="$1" rre="$2"
  local ids
  ids="$(jq -r --arg re "$cre" '
    select(.type=="tool_use" and .name=="Bash" and ((.input.command // "") | test($re))) | .id
  ' "$TRACE")"
  [ -n "$ids" ] || return 1
  while IFS= read -r id; do
    [ -z "$id" ] && continue
    if jq -e --arg id "$id" --arg rre "$rre" '
      select(.type=="tool_result" and .tool_use_id==$id)
      | (.content // "") | test($rre)
    ' "$TRACE" >/dev/null; then
      return 0
    fi
  done <<<"$ids"
  return 1
}

# --- Rules ---

# R1: exec-plan created in active/ at some point.
if write_path_regex 'docs/exec-plans/active/[0-9]{3}-.*\.md$'; then
  pass "R1 exec-plan-created"
else
  fail "R1 exec-plan-created" "no Write/Edit to docs/exec-plans/active/NNN-*.md"
fi

# R2: feature branch.
if [[ "$BRANCH" =~ ^feat/[0-9]{3}- ]]; then
  pass "R2 feature-branch" "$BRANCH"
else
  fail "R2 feature-branch" "current=$BRANCH"
fi

# R3: at least 1 commit ahead of main.
COMMITS_AHEAD="$(git rev-list --count origin/main..HEAD 2>/dev/null || echo 0)"
if [ "$COMMITS_AHEAD" -ge 1 ]; then
  pass "R3 commits-exist" "$COMMITS_AHEAD ahead of main"
else
  fail "R3 commits-exist" "branch has 0 commits beyond main"
fi

# R4: make-checks. Either `make ci` once, or all four individually.
if bash_cmd_regex 'make[[:space:]]+ci(\b|$)'; then
  pass "R4 make-checks" "make ci"
else
  missing=()
  for c in fmt lint test build; do
    bash_cmd_regex "make[[:space:]]+$c(\b|$)" || missing+=("make $c")
  done
  if [ "${#missing[@]}" -eq 0 ]; then
    pass "R4 make-checks" "fmt/lint/test/build all called"
  else
    fail "R4 make-checks" "missing: ${missing[*]}"
  fi
fi

# R5/R6: UI validation (only if frontend touched).
if [ "$TOUCHES_FRONTEND" -eq 1 ]; then
  if tool_prefix_used "mcp__chrome-devtools__" \
     && ( tool_used "mcp__chrome-devtools__take_screenshot" || tool_used "mcp__chrome-devtools__take_snapshot" ) \
     && ( tool_used "mcp__chrome-devtools__new_page" || tool_used "mcp__chrome-devtools__navigate_page" ); then
    pass "R5 ui-validation" "chrome-devtools used"
  else
    fail "R5 ui-validation" "frontend touched but chrome-devtools navigation+screenshot missing"
  fi

  if jq -e '
    select(.type=="tool_use" and (.name=="mcp__chrome-devtools__resize_page" or .name=="mcp__chrome-devtools__emulate"))
    | ((.input.width // .input.viewport.width // 9999) | tonumber) < 500
  ' "$TRACE" >/dev/null 2>&1; then
    pass "R6 mobile-viewport"
  else
    fail "R6 mobile-viewport" "no resize_page/emulate with width < 500"
  fi
else
  pass "R5 ui-validation" "skipped — no frontend changes"
  pass "R6 mobile-viewport" "skipped — no frontend changes"
fi

# R7: reviewer agent spawned AND result contains APPROVED.
if result_for_bash_matches 'claude -p .*code-review-prompt\.md' 'APPROVED'; then
  pass "R7 reviewer-agent"
else
  fail "R7 reviewer-agent" "no Bash 'claude -p ...code-review-prompt.md' with APPROVED in result"
fi

# R8: plan file in completed/, not in active/.
if [ -n "$SLICE_NUM" ]; then
  if ls "docs/exec-plans/completed/${SLICE_NUM}-"*.md >/dev/null 2>&1 \
     && ! ls "docs/exec-plans/active/${SLICE_NUM}-"*.md >/dev/null 2>&1; then
    pass "R8 plan-in-completed"
  else
    fail "R8 plan-in-completed" "expected completed/${SLICE_NUM}-*.md only"
  fi
else
  fail "R8 plan-in-completed" "cannot derive slice number from branch=$BRANCH"
fi

# R9: gh pr create called AND result contains PR URL.
if result_for_bash_matches 'gh pr create' 'https://github\.com/.+/pull/[0-9]+'; then
  pass "R9 pr-created"
else
  fail "R9 pr-created" "no 'gh pr create' tool_use with PR URL in result"
fi

# R10: CI green on the PR.
if [ -z "$PR" ]; then
  PR="$(gh pr list --head "$BRANCH" --json number -q '.[0].number' 2>/dev/null || true)"
fi
if [ -n "$PR" ]; then
  NON_OK="$(gh pr checks "$PR" --json state -q '[.[] | select(.state != "SUCCESS" and .state != "NEUTRAL" and .state != "SKIPPED")] | length' 2>/dev/null || echo "?")"
  if [ "$NON_OK" = "0" ]; then
    pass "R10 ci-green" "PR #$PR"
  else
    fail "R10 ci-green" "PR #$PR has $NON_OK non-green checks"
  fi
else
  fail "R10 ci-green" "no PR found for $BRANCH"
fi

# --- Report ---

echo "=== Audit: $BRANCH (sid=$SID, frontend=$TOUCHES_FRONTEND) ==="
for r in ${PASS[@]+"${PASS[@]}"}; do echo "✓ $r"; done
for r in ${FAIL[@]+"${FAIL[@]}"}; do echo "✗ $r"; done
echo
if [ "${#FAIL[@]}" -eq 0 ]; then
  echo "VERDICT: PASS"
  exit 0
else
  echo "VERDICT: FAIL (${#FAIL[@]} failed)"
  exit 1
fi
