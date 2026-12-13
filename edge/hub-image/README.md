# Frontbooker Property Hub — Supported Rollout Guide

Frontbooker supports **Home Assistant OS (HAOS)** as the primary property hub platform and **Linux Container (`network_mode: host`)** as a secondary option. Windows and macOS host installers have been removed to eliminate VM multicast/IPv6 failures.

## Primary Path — Home Assistant OS (HAOS) App (Add-on)
1. Flash official **Home Assistant OS** onto a **Raspberry Pi 4/5** (2 GB+ RAM, SSD/eMMC recommended) or **x86-64 Mini PC** (or use a pre-flashed **Home Assistant Green**).
2. Add the Frontbooker Add-on Repository (`edge/hub-addon/repository.yaml`) in Home Assistant → **Settings → Add-ons → Add-on Store → Repositories**.
3. Install **Frontbooker Hub Agent**, open the **Frontbooker Hub** sidebar panel (served securely via **Home Assistant Ingress** — zero public ports), and enter your 15-minute claim code.
4. Run the built-in **Site Network Self-Check** (verifies IPv6, multicast, outbound TCP 443, and NTP clock sync).

## Secondary Path — Linux Docker Container (Host Networking)
For dedicated Debian/Ubuntu Linux hosts (note: Container installs lack HAOS apps and out-of-the-box Thread/Z-Wave support):
```bash
sudo ./install.sh
```
Uses `docker-compose.hub.yml` with `network_mode: host` (required by Matter server), builds `hub-agent` locally with a live progress spinner, and starts the locked pairing console at `http://127.0.0.1:8099`.

## Hardware & Power Checklist
- Complete `docs/SITE_NETWORK_SURVEY.md` before commissioning.
- Power the Hub, router, and any Thread border router via a small **UPS** and prefer **SSD/eMMC** over microSD for durability.
- On Raspberry Pi hubs (no battery-backed RTC), the Hub Agent's **Clock-Sync Gate** automatically blocks high-risk `unlock_door` commands after a blackout until NTP/cloud time synchronizes.
