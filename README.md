# Frontbooker Smart Property Host

Official local edge host agent and Home Assistant OS (HAOS) Add-on connecting your property's local network (Matter, Home Assistant, Hubitat, SmartThings, igloohome) to the **Frontbooker Smart Property Cloud** (`frontbooker-smart-property-gateway`).

- **Documentation:** [https://developers.frontbooker.com/docs/smart-property/](https://developers.frontbooker.com/docs/smart-property/)
- **Partner Setup:** [https://partners.frontbooker.com/settings/smart-property](https://partners.frontbooker.com/settings/smart-property)

## Architecture Highlights

- **Outbound-only connectivity (Port 443):** Initiates outbound TLS 1.3 / mTLS connections to Frontbooker's Smart Property Gateway. Zero inbound firewall ports or port-forwarding required.
- **Ed25519 Signed Commands & Replay Protection:** Verifies cloud command signatures, short TTLs (20s default), and `cmd_id` replay caches locally before executing on Home Assistant / Matter.
- **Local-first Offline Resilience:** Caches active booking `AccessGrant` allowlists and check-in/checkout scenes locally so properties remain controllable during ISP outages.
- **Excluded Device Guardrails:** Cameras, microphones, security alarms, and uninterlocked cooking appliances are strictly blocked from guest and Delli AI exposure.

## Installation

### Option 1: Home Assistant OS (HAOS) Add-on (Recommended)

Supported on Raspberry Pi 4/5, x86-64 mini PCs, and Home Assistant Green:

1. In Home Assistant, navigate to **Settings → Add-ons → Add-on Store → ⋮ → Repositories**.
2. Add this public repository URL:
   ```text
   https://github.com/brianfundi/frontbooker-smart-hub
   ```
3. Install **Frontbooker Hub Agent** (`edge/hub-addon/frontbooker-hub-agent`).
4. Open the **Ingress Web UI**, run the **Site Network Self-Check** (IPv6, mDNS, outbound 443, NTP clock-sync), and paste your 15-minute claim code from [Partner Smart Property Settings](https://partners.frontbooker.com/settings/smart-property).

### Option 2: Linux Docker (`network_mode: host`)

```bash
git clone https://github.com/brianfundi/frontbooker-smart-hub.git
cd frontbooker-smart-hub/edge/hub-image
sudo ./install.sh
```

> `network_mode: host` is required on Linux so mDNS/multicast (UDP 5353) and IPv6 link-local discovery can reach Matter and local hubs.

### Unsupported Platforms

**Windows and macOS host installers are not supported and have been removed.** Docker Desktop VMs on Windows and macOS break `network_mode: host`, mDNS/multicast, and IPv6 link-local discovery, and property hubs must remain on-site 24/7.

## Repository Layout

- `edge/hub-addon/` — Home Assistant OS Add-on repository & Ingress configuration
- `edge/hub-agent/` — Go 1.22 static edge binary (`cmd/hub-agent`, Ed25519 verifier, HA WebSocket bridge, offline cache, local Ingress UI, site network self-check)
- `edge/hub-image/` — Linux Docker Compose (`network_mode: host`), `install.sh`, and `systemd` watchdog
- `docs/SITE_NETWORK_SURVEY.md` — Pre-deployment IPv6, multicast, and NTP checklist
