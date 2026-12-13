package diagnostics

import (
	"context"
	"net"
	"time"
)

// NetworkCheckResult captures the mandatory pre-commissioning and runtime site survey checks:
// Matter requires IPv6, link-local multicast on the same L2 segment, and outbound TCP 443.
// Signed short-lived commands also require synchronized wall-clock time (critical on Pi without RTC).
type NetworkCheckResult struct {
	IPv6Enabled        bool   `json:"ipv6_enabled"`
	MulticastCapable   bool   `json:"multicast_capable"`
	Outbound443OK      bool   `json:"outbound_443_ok"`
	ClockSynced        bool   `json:"clock_synced"`
	ClockOffsetSeconds int64  `json:"clock_offset_seconds"`
	CheckedAtUTC       string `json:"checked_at_utc"`
	Guidance           string `json:"guidance"`
}

func RunSiteSelfCheck(ctx context.Context, gatewayHost string, clockSynced bool, offsetSec int64) NetworkCheckResult {
	res := NetworkCheckResult{
		ClockSynced:        clockSynced,
		ClockOffsetSeconds: offsetSec,
		CheckedAtUTC:       time.Now().UTC().Format(time.RFC3339),
	}

	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			if iface.Flags&net.FlagMulticast != 0 {
				res.MulticastCapable = true
			}
			addrs, _ := iface.Addrs()
			for _, addr := range addrs {
				if ipNet, ok := addr.(*net.IPNet); ok && ipNet.IP.To4() == nil && ipNet.IP.To16() != nil {
					res.IPv6Enabled = true
				}
			}
		}
	}

	if gatewayHost != "" {
		d := net.Dialer{Timeout: 3 * time.Second}
		conn, dialErr := d.DialContext(ctx, "tcp", gatewayHost+":443")
		if dialErr == nil {
			res.Outbound443OK = true
			_ = conn.Close()
		}
	}

	switch {
	case !res.IPv6Enabled:
		res.Guidance = "Enable IPv6 on the IoT VLAN/host interface for Matter and Thread discovery."
	case !res.MulticastCapable:
		res.Guidance = "Disable AP client isolation and allow link-local multicast on the IoT segment."
	case !res.ClockSynced:
		res.Guidance = "Wall clock unsynced after power loss; high-risk commands (unlock_door) blocked until NTP/cloud sync."
	case !res.Outbound443OK:
		res.Guidance = "Outbound TCP 443 to Frontbooker Cloud blocked; verify firewall/captive portal rules."
	default:
		res.Guidance = "All network and clock-sync checks passed."
	}
	return res
}
