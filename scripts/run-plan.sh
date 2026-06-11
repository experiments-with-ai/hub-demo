#!/usr/bin/env bash
# Supervisor for running docs/PLAN-MVP.md slices via `claude -p`.
# - Self-contained: loads .env, ensures clean up-to-date main before each slice.
# - One pre-allocated session-id per slice (resumable on kill).
# - Watcher kills the worker if (jsonl mtime, log size) stay flat for
#   STALE_MIN minutes — then resumes via `claude --resume`.
# - After each successful exit, runs scripts/audit/check-rules.sh; on audit
#   FAIL resumes the worker with the explicit list of missing steps.
# - Telegram pings via scripts/notify-tg.sh (TG_BOT_TOKEN/TG_CHAT_ID).
#
# Usage (no pre-flight needed — just slice numbers):
#   scripts/run-plan.sh 1 2 3 4 5 6 7 8 9 10
#
# Env (all optional, sane defaults):
#   STALE_MIN     stagnation threshold, minutes (default 20)
#   MAX_RETRIES   retries per slice (default 3)

set -uo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/.." && pwd)"
cd "$ROOT"

# Auto-load .env (TG creds etc.) so the caller doesn't have to source it.
if [ -f "$ROOT/.env" ]; then
  set -a
  # shellcheck disable=SC1091
  . "$ROOT/.env"
  set +a
fi

PROJECT_ENCODED="$(pwd | sed 's:/:-:g')"
SESSIONS_DIR="$HOME/.claude/projects/$PROJECT_ENCODED"
LOG_DIR="$ROOT/.audit-logs"
mkdir -p "$LOG_DIR"

STALE_MIN="${STALE_MIN:-20}"
MAX_RETRIES="${MAX_RETRIES:-3}"

SLICES=("$@")
[ "${#SLICES[@]}" -gt 0 ] || { echo "usage: $0 <slice> [slice...]" >&2; exit 2; }

notify() { "$HERE/notify-tg.sh" "$@" || true; echo "[notify] $*"; }

# Bring the working tree to a clean, up-to-date main without destroying
# in-progress work: stash tracked modifications (untracked scripts/.env are
# left alone), checkout main, ff-pull. Returns non-zero only on hard failure.
prepare_main() {
  local cur
  cur="$(git rev-parse --abbrev-ref HEAD 2>/dev/null || echo unknown)"
  if ! git diff --quiet || ! git diff --cached --quiet; then
    git stash push -m "run-plan auto-stash ($cur, $(date '+%F %T'))" >/dev/null 2>&1 || true
  fi
  git checkout main >/dev/null 2>&1 || return 1
  git fetch origin main -q 2>/dev/null || true
  git merge --ff-only origin/main >/dev/null 2>&1 || true
  return 0
}

fmt_dur() {
  local s="$1" h m
  h=$((s / 3600)); m=$(((s % 3600) / 60)); s=$((s % 60))
  printf "%dh%02dm%02ds" "$h" "$m" "$s"
}

# Map an audit rule id (R1..R10) to a one-line remediation hint.
remediation() {
  case "$1" in
    R1) echo "Создай docs/exec-plans/active/NNN-<slug>.md из docs/exec-plans/template.md." ;;
    R2) echo "Создай feature-ветку feat/NNN-<slug> от main и переключись на неё." ;;
    R3) echo "Сделай хотя бы один commit на feature-ветке." ;;
    R4) echo "Выполни make fmt, make lint, make test, make build (или make ci) до зелёного." ;;
    R5) echo "UI-валидация через mcp__chrome-devtools__: navigate_page/new_page + take_screenshot или take_snapshot на ключевых экранах слайса." ;;
    R6) echo "Mobile-вьюпорт через mcp__chrome-devtools__resize_page или emulate с width < 500 (например 390)." ;;
    R7) echo 'Запусти reviewer: Bash `claude -p "follow instructions from this file docs/review/code-review-prompt.md"` и доведи до APPROVED.' ;;
    R8) echo "Перенеси exec-plan из docs/exec-plans/active/ в docs/exec-plans/completed/ (git mv) и закоммить." ;;
    R9) echo "Открой PR через Bash gh pr create. URL должен попасть в результат tool_call." ;;
    R10) echo "Дождись зелёного CI: gh pr checks <PR> --watch." ;;
    *) echo "Проверь требование $1 в scripts/audit/check-rules.sh." ;;
  esac
}

# Build a resume prompt from a list of failed rule ids ("R5 R6").
build_resume_prompt() {
  local fails="$1"
  local lines=""
  for rid in $fails; do
    lines+="- $rid: $(remediation "$rid")"$'\n'
  done
  cat <<EOF
Аудит твоей предыдущей сессии выявил пропущенные шаги workflow. Они обязательны
и проверяются детерминированно — без них слайс не считается выполненным.

Невыполненные требования:
${lines}
Сделай ровно эти шаги. Уже выполненную работу не переделывай и не откатывай.
Прочее не трогай. После выполнения отрапортуй кратко списком.
EOF
}

last_tool() {
  local jsonl="$1"
  [ -f "$jsonl" ] || { echo "(no session yet)"; return; }
  "$HERE/audit/last-tool.sh" "$jsonl" 2>/dev/null || echo "(extract failed)"
}

build_prompt() {
  local slice="$1"
  cat <<EOF
@docs/PLAN-MVP.md выполняй задачу $slice.

Следуй workflow из AGENTS.md (canonical source of truth) без пропусков —
весь pipeline целиком, включая UI-валидацию на desktop+mobile при изменениях
в apps/hub-web/ и reviewer-agent до APPROVED. Выполнение проверяется
детерминированным аудитом по тем же шагам, без него слайс не засчитан.

Работай автономно, не задавай уточняющих вопросов — все решения фиксируй
в Decisions exec-plan'а.
EOF
}

# Stagnation watcher. Polls every 60s. Kills $pid if both signals (session jsonl
# mtime AND log file size) stay flat for STALE_MIN minutes. CPU time isn't a
# useful signal — claude tiks API keepalives at ms-precision and the value
# never stabilises. mtime + log size are concrete proof of new tool events.
watch_for_stagnation() {
  local pid="$1" sid="$2" log="$3" marker="$4"
  local jsonl="$SESSIONS_DIR/$sid.jsonl"
  local last_m=-1 last_s=-1 flat=0
  while kill -0 "$pid" 2>/dev/null; do
    sleep 60
    local m=0 s=0
    if [ -f "$jsonl" ]; then
      m="$(stat -f %m "$jsonl" 2>/dev/null || stat -c %Y "$jsonl" 2>/dev/null || echo 0)"
    fi
    [ -f "$log" ] && s="$(wc -c < "$log" | tr -d ' ')"
    if [ "$m" = "$last_m" ] && [ "$s" = "$last_s" ] && [ "$last_m" != "-1" ]; then
      flat=$((flat + 60))
      if [ "$flat" -ge $((STALE_MIN * 60)) ]; then
        echo stagnation > "$marker"
        pkill -TERM -P "$pid" 2>/dev/null || true
        kill -TERM "$pid" 2>/dev/null || true
        sleep 10
        pkill -KILL -P "$pid" 2>/dev/null || true
        kill -KILL "$pid" 2>/dev/null || true
        return
      fi
    else
      flat=0
    fi
    last_m="$m"; last_s="$s"
  done
}

run_slice() {
  local slice="$1"
  local sid
  sid="$(uuidgen | tr 'A-Z' 'a-z')"
  local sid_short="${sid:0:8}"
  local log="$LOG_DIR/slice-$slice.$sid.log"
  local jsonl="$SESSIONS_DIR/$sid.jsonl"
  local prompt
  prompt="$(build_prompt "$slice")"

  prepare_main || { notify "❌ slice $slice — не удалось переключиться на чистый main"; return 1; }

  local slice_start=$SECONDS
  local attempt=1
  local resume_prompt=""
  while [ "$attempt" -le "$MAX_RETRIES" ]; do
    notify "▶️ slice $slice — attempt $attempt/$MAX_RETRIES — sid=$sid_short"
    echo "--- attempt $attempt at $(date '+%F %T') ---" >>"$log"
    local marker
    marker="$(mktemp -t hub-marker.XXXXXX)"
    if [ "$attempt" -eq 1 ]; then
      claude -p \
        --session-id "$sid" \
        --output-format stream-json \
        --verbose \
        --dangerously-skip-permissions \
        "$prompt" >>"$log" 2>&1 &
    else
      claude -p \
        --resume "$sid" \
        --output-format stream-json \
        --verbose \
        --dangerously-skip-permissions \
        "$resume_prompt" >>"$log" 2>&1 &
    fi
    local pid=$!
    watch_for_stagnation "$pid" "$sid" "$log" "$marker" &
    local watcher=$!
    wait "$pid"
    local rc=$?
    kill "$watcher" 2>/dev/null || true
    wait "$watcher" 2>/dev/null || true

    local cause="ok" detail=""
    if [ -s "$marker" ]; then
      cause="$(cat "$marker")"
    elif [ "$rc" -ne 0 ]; then
      cause="crash"
      detail="rc=$rc"
    fi
    rm -f "$marker"

    if [ "$cause" != "ok" ]; then
      local lt
      lt="$(last_tool "$jsonl")"
      local next
      if [ "$attempt" -lt "$MAX_RETRIES" ]; then
        next="будет resume (attempt $((attempt+1))/$MAX_RETRIES)"
        resume_prompt="Предыдущая итерация прервана ($cause${detail:+ — $detail}). Последний tool_use: $lt. Продолжи с этой точки: доведи начатый шаг до конца, затем продолжи по workflow."
      else
        next="попытки исчерпаны"
      fi
      notify "⚠️ slice $slice — $cause${detail:+ ($detail)}
last tool: $lt
$next"
      attempt=$((attempt + 1))
      continue
    fi

    # Worker exited cleanly — audit.
    local audit_out="$log.audit"
    if "$HERE/audit/check-rules.sh" "$sid" >"$audit_out" 2>&1; then
      local elapsed=$((SECONDS - slice_start))
      local pr_url
      pr_url="$(grep -oE 'https://github\.com/[^ "]+/pull/[0-9]+' "$log" | tail -1)"
      notify "✅ slice $slice — PASS (${attempt}/${MAX_RETRIES}, $(fmt_dur $elapsed))
${pr_url:-(PR URL не найден в логе)}
audit: all rules ✓"
      return 0
    fi

    local fails fail_ids
    fails="$(grep '^✗' "$audit_out" | head -10)"
    fail_ids="$(grep -oE '^✗ R[0-9]+' "$audit_out" | awk '{print $2}' | tr '\n' ' ')"
    if [ "$attempt" -lt "$MAX_RETRIES" ]; then
      resume_prompt="$(build_resume_prompt "$fail_ids")"
      notify "⚠️ slice $slice — audit FAIL (attempt $attempt/$MAX_RETRIES)
$fails
будет resume с явным указанием невыполненных шагов"
    else
      notify "❌ slice $slice — audit FAIL, попытки исчерпаны
$fails
log: $audit_out"
      return 1
    fi
    attempt=$((attempt + 1))
  done

  return 1
}

# --- Chain ---

chain_start=$SECONDS
notify "🚀 chain start — slices: ${SLICES[*]}
logs: $LOG_DIR
stale=${STALE_MIN}m retries=${MAX_RETRIES}"

OVERALL=0
PASSED=()
FAILED=""
for s in "${SLICES[@]}"; do
  if run_slice "$s"; then
    PASSED+=("$s")
  else
    OVERALL=1
    FAILED="$s"
    break
  fi
done

chain_elapsed=$((SECONDS - chain_start))
if [ "$OVERALL" -eq 0 ]; then
  notify "🎉 chain done — slices: ${PASSED[*]:-(none)} ($(fmt_dur $chain_elapsed))"
else
  notify "🛑 chain stopped at slice $FAILED — passed: ${PASSED[*]:-(none)} ($(fmt_dur $chain_elapsed))"
fi
exit "$OVERALL"
