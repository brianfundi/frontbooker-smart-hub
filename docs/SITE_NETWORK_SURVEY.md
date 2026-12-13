# Frontbooker Smart Property — Mandatory Site Network Survey & Hub Support Matrix

Complete this checklist **before** shipping or installing a Frontbooker Property Hub. Matter discovery relies on link-local multicast and IPv6, which fail silently on isolated hotel Wi-Fi or split VLANs.

## 1. Narrowed Hub OS Support Matrix
| Platform | Support Tier | Packaging | Notes |
| :--- | :--- | :--- | :--- |
| **Home Assistant OS (HAOS)** on Raspberry Pi 4/5 (2 GB+ RAM, SSD/eMMC recommended) | **Primary** | Official HAOS + Frontbooker Add-on (`edge/hub-addon/`) | Tested for Matter, Thread, Z-Wave, and Home Assistant Ingress UI. |
| **Home Assistant OS (HAOS)** on x86-64 Mini PC (Intel N100/N95) | **Primary (Larger Properties)** | Official HAOS USB image + Frontbooker Add-on | Same appliance behavior with higher room capacity. |
| **Home Assistant Green** (pre-flashed HAOS) | **Scale Path (Phase 5)** | Pre-installed Frontbooker Add-on | Eliminates custom OS maintenance overhead. |
| **Home Assistant Container on Linux** | **Secondary** | `docker-compose.hub.yml` (`network_mode: host`) | No HAOS add-ons or out-of-the-box Thread/Z-Wave; self-managed updates. |
| **Windows / macOS Hosts** | **Not Supported (Cut)** | — | HA runs only in a VM on Windows/macOS, introducing multicast/IPv6 failure risk. |

## 2. Mandatory Same-Segment Network Rules
- [ ] **Dedicated IoT Segment per Hub:** Each Hub (and any Thread border router, Matter/Zigbee devices, and commissioning phone) sits on the same Layer-2 network segment.
- [ ] **No Client Isolation on IoT Segment:** AP client isolation / wireless isolation is **disabled** between the Hub and smart devices.
- [ ] **Guest Isolation:** Guest Wi-Fi stays on a separate VLAN; Guest phones **never** join the IoT segment (all guest control routes through Frontbooker Cloud → outbound mTLS Hub).
- [ ] **IPv6 Enabled:** IPv6 link-local addressing is active on the Hub's wired Ethernet interface (required for Matter & Thread).
- [ ] **Link-Local Multicast Allowed:** mDNS / link-local multicast (`ff02::/16`, `224.0.0.251`) is permitted on the IoT segment.
- [ ] **Wired Ethernet + UPS:** Hub, router, and Thread border router are wired over Ethernet and backed by a compact UPS (prevents SD/storage corruption and blackout drops).
- [ ] **Outbound TCP 443 Verified:** No captive portal or TLS-intercepting proxy blocks outbound mTLS on port 443 to `gateway.af-south-1.frontbooker.io`.
- [ ] **Clock Sync Gate Verified:** On Raspberry Pi hubs (no battery RTC), high-risk commands (`unlock_door`) stay blocked after power cuts until NTP/cloud time offset synchronizes.

## 3. Lock Access & Early-Departure Policy (igloohome algoPIN)
- **Exact-Window Hourly Codes:** Stays up to 28 days (672 hours) receive an exact check-in-to-check-out hourly algoPIN.
- **24-Hour Activation Rule:** Codes valid >24 hours must be used on the lock within the first 24 hours of validity; guest arrival messaging must state *"Please use your door code on arrival day."*
- **Revocation Reality:** Deleting an algoPIN requires Bluetooth range of the lock (remote API deletion is not supported). Properties must select an explicit early-departure policy:
  1. `accept_expiry_window` (standard properties: code expires naturally at checkout), or
  2. `staff_bluetooth_reset_required` (high-risk properties: staff clears code at the door via Bluetooth).
- **Late Checkout / Extensions:** Always issue a **new** algoPIN and notify the guest—never attempt to stretch an existing code.
- **Remote Live Unlock:** Disabled (`allow_remote_unlock: false`) by default per property.
