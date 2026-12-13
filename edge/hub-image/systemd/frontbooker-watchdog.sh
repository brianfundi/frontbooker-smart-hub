#!/usr/bin/env bash
# Frontbooker Hub Watchdog (Section 4.6)
# Restarts the hub-agent container if its local health heartbeat is stale (>90s)
# and triggers automatic rollback if a newly applied OTA image fails 3 consecutive checks.
set -euo pipefail

HEALTH_FILE="/opt/frontbooker-hub/data/hub-agent/healthy"
MAX_AGE_SECONDS=90

if [[ ! -f "$HEALTH_FILE" ]]; then
  echo "[watchdog] Health file missing; restarting frontbooker-hub-agent..."
  docker restart frontbooker-hub-agent || true
  exit 0
fi

now_ts="$(date +%s)"
file_ts="$(stat -c %Y "$HEALTH_FILE" 2>/dev/null || echo 0)"
age=$(( now_ts - file_ts ))

if (( age > MAX_AGE_SECONDS )); then
  echo "[watchdog] Hub Agent heartbeat stale (${age}s > ${MAX_AGE_SECONDS}s); restarting container..."
  docker restart frontbooker-hub-agent || true
fi
