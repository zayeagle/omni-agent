#!/usr/bin/env bash
# Rolling analysis of the newest omnidev-agent process run log.
# Usage: watch-runlog.sh [log_path] [interval_sec]
set -euo pipefail

LOG_DIR="${OMNIDEV_LOG_DIR:-$HOME/.local/share/omnidev-agent/logs}"
LOG="${1:-}"
INTERVAL="${2:-5}"

if [[ -z "$LOG" ]]; then
  LOG="$(ls -t "$LOG_DIR"/omnidev-agent-*.log 2>/dev/null | head -1)"
fi
if [[ -z "$LOG" || ! -f "$LOG" ]]; then
  echo "no log file" >&2
  exit 1
fi

LAST_LINE=0
echo "=== watch-runlog: $LOG (every ${INTERVAL}s) ==="

while true; do
  TOTAL="$(wc -l <"$LOG" | tr -d ' ')"
  if (( TOTAL > LAST_LINE )); then
    {
      echo ""
      echo "--- $(date '+%H:%M:%S') lines=$TOTAL (+$((TOTAL-LAST_LINE))) ---"
      tail -n +"$((LAST_LINE+1))" "$LOG"
      echo "[stats] turns=$(grep -c '\[turn\]' "$LOG" || true)"
      echo "[stats] read_file=$(grep -c '\[tool\].*read_file' "$LOG" || true)"
      echo "[stats] search_code=$(grep -c '\[tool\].*search_code' "$LOG" || true)"
      echo "[stats] edit_file=$(grep -c '\[tool\].*edit_file' "$LOG" || true)"
      if grep -q '\[shutdown\]' "$LOG"; then
        echo "[stats] PROCESS ENDED"
        exit 0
      fi
      echo "[stats] latest_turn: $(grep '\[turn\]' "$LOG" | tail -1)"
    } | tee -a "${LOG%.log}.watch.txt"
    LAST_LINE=$TOTAL
  fi
  sleep "$INTERVAL"
done
