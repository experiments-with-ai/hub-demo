#!/usr/bin/env bash
# Send a message to Telegram. No-op if TG_BOT_TOKEN or TG_CHAT_ID unset.
# Usage: notify-tg.sh "any text"

set -e

[ -n "${TG_BOT_TOKEN:-}" ] && [ -n "${TG_CHAT_ID:-}" ] || exit 0

MSG="${*:-(empty)}"

curl -s -o /dev/null \
  -X POST "https://api.telegram.org/bot${TG_BOT_TOKEN}/sendMessage" \
  --data-urlencode chat_id="${TG_CHAT_ID}" \
  --data-urlencode text="${MSG}"
