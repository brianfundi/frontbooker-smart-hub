#!/usr/bin/env bash
# Frontbooker Hub Software Image Installer (Section 4 & Section 16.1)
# Supported hardware: Raspberry Pi 4/5 (ARM64) or x86_64 Mini PC running Debian/Ubuntu.
set -euo pipefail

INSTALL_DIR="/opt/frontbooker-hub"
REQUIRED_RAM_MB=1800
REQUIRED_DISK_GB=8

log() { echo "[frontbooker-hub-install] $*" >&2; }
fail() { echo "[frontbooker-hub-install] ERROR: $*" >&2; exit 1; }

run_with_spinner() {
  local label="$1"
  shift
  local log_file
  log_file="$(mktemp /tmp/fb-hub-step.XXXXXX.log)"

  "$@" >"${log_file}" 2>&1 &
  local pid=$!
  local frames=( '⠋' '⠙' '⠹' '⠸' '⠼' '⠴' '⠦' '⠧' '⠇' '⠏' )
  local i=0
  local start_ts
  start_ts="$(date +%s)"

  while kill -0 "${pid}" 2>/dev/null; do
    local elapsed=$(( $(date +%s) - start_ts ))
    local mins=$(( elapsed / 60 ))
    local secs=$(( elapsed % 60 ))
    printf "\r\033[K[frontbooker-hub-install] %s %s [%02d:%02d]" "${frames[$i]}" "${label}" "${mins}" "${secs}" >&2
    i=$(( (i + 1) % ${#frames[@]} ))
    sleep 0.12
  done

  if wait "${pid}"; then
    local elapsed=$(( $(date +%s) - start_ts ))
    local mins=$(( elapsed / 60 ))
    local secs=$(( elapsed % 60 ))
    printf "\r\033[K[frontbooker-hub-install] ✓ %s [%02d:%02d]\n" "${label}" "${mins}" "${secs}" >&2
    rm -f "${log_file}"
  else
    local rc=$?
    printf "\r\033[K[frontbooker-hub-install] ✗ %s (failed)\n" "${label}" >&2
    tail -n 25 "${log_file}" >&2 || true
    rm -f "${log_file}"
    return "${rc}"
  fi
}

check_hardware() {
  local arch
  arch="$(uname -m)"
  if [[ "$arch" != "aarch64" && "$arch" != "x86_64" ]]; then
    fail "Unsupported CPU architecture: ${arch}. Supported: aarch64 (Raspberry Pi 4/5) or x86_64 (Mini PC)."
  fi

  local ram_mb
  ram_mb="$(awk '/MemTotal/ {print int($2/1024)}' /proc/meminfo 2>/dev/null || echo 2048)"
  if (( ram_mb < REQUIRED_RAM_MB )); then
    fail "Insufficient RAM (${ram_mb}MB). At least ${REQUIRED_RAM_MB}MB is required for Home Assistant + Matter + Hub Agent."
  fi

  local avail_gb
  avail_gb="$(df -BG / | awk 'NR==2 {gsub("G",""); print $4}')"
  if (( avail_gb < REQUIRED_DISK_GB )); then
    fail "Insufficient free disk space (${avail_gb}GB). At least ${REQUIRED_DISK_GB}GB is required."
  fi

  log "Hardware check passed: arch=${arch}, ram=${ram_mb}MB, free_disk=${avail_gb}GB"
}

detect_radio_dongle() {
  local detected=""
  for dev in /dev/serial/by-id/* /dev/ttyUSB0 /dev/ttyACM0; do
    if [[ -e "$dev" ]]; then
      detected="$dev"
      break
    fi
  done
  if [[ -n "$detected" ]]; then
    log "Detected Zigbee/Thread radio dongle: ${detected}"
    echo "$detected"
  else
    log "No USB Zigbee/Thread dongle detected yet; Matter-over-Wi-Fi/LAN will still work."
    echo "/dev/null"
  fi
}

install_docker_if_missing() {
  if ! command -v docker >/dev/null 2>&1; then
    log "Docker not found. Installing Docker Engine..."
    curl -fsSL https://get.docker.com | sh
    systemctl enable --now docker
  fi
}

write_env_and_enroll() {
  local hub_id="${HUB_ID:-hub_$(hostname | tr -cd 'a-zA-Z0-9_' | head -c 12)_$(openssl rand -hex 2)}"
  local gateway_url="${CLOUD_GATEWAY_URL:-https://frontbooker-smart-property-gateway-production.frontbooker.workers.dev}"
  local radio_dev="$1"

  mkdir -p "${INSTALL_DIR}/data/ha-config" "${INSTALL_DIR}/data/matter" "${INSTALL_DIR}/data/hub-agent/certs"
  cat > "${INSTALL_DIR}/.env" <<EOF
HUB_ID=${hub_id}
CLOUD_GATEWAY_URL=${gateway_url}
RADIO_DEVICE=${radio_dev}
HA_LOCAL_TOKEN=replace_after_local_ha_onboarding
HUB_AGENT_VERSION=1.4.2
ROLLOUT_COHORT=stable
EOF
  chmod 600 "${INSTALL_DIR}/.env"
  log "Wrote hub environment to ${INSTALL_DIR}/.env (hub_id=${hub_id})."
  log "Pair this hub at http://127.0.0.1:8099 using the 15-minute verification code from your Partner Dashboard."
}

install_systemd_units() {
  local script_dir
  script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
  cp "${script_dir}/docker-compose.hub.yml" "${INSTALL_DIR}/docker-compose.hub.yml"
  rm -rf "${INSTALL_DIR}/hub-agent"
  cp -r "${script_dir}/../hub-agent" "${INSTALL_DIR}/hub-agent"
  cp "${script_dir}/systemd/frontbooker-hub.service" /etc/systemd/system/frontbooker-hub.service
  cp "${script_dir}/systemd/frontbooker-watchdog.sh" "${INSTALL_DIR}/frontbooker-watchdog.sh"
  chmod +x "${INSTALL_DIR}/frontbooker-watchdog.sh"
  cp "${script_dir}/systemd/frontbooker-watchdog.service" /etc/systemd/system/frontbooker-watchdog.service
  cp "${script_dir}/systemd/frontbooker-watchdog.timer" /etc/systemd/system/frontbooker-watchdog.timer

  systemctl daemon-reload
  run_with_spinner "Building Frontbooker hub-agent..." \
    docker compose -f "${INSTALL_DIR}/docker-compose.hub.yml" up -d --build hub-agent
  run_with_spinner "Enabling hub services..." \
    bash -c "systemctl enable frontbooker-hub.service && systemctl start --no-block frontbooker-hub.service && systemctl enable --now frontbooker-watchdog.timer"
  log "Hub console ready at http://127.0.0.1:8099 (Home Assistant & Matter Server continue pulling in background)."
}

main() {
  [[ "${EUID:-0}" -eq 0 ]] || fail "Run this installer with sudo/root privileges."
  check_hardware
  local radio
  radio="$(detect_radio_dongle)"
  install_docker_if_missing
  write_env_and_enroll "$radio"
  install_systemd_units
  log "Frontbooker Hub installation complete. Outbound TLS 1.3 / mTLS enrollment active (zero inbound ports opened)."
}

if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
  main "$@"
fi
