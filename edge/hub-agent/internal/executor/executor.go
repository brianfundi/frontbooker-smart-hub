package executor

import (
	"fmt"
	"time"

	hubcrypto "github.com/frontbooker/hub-agent/internal/crypto"
	"github.com/frontbooker/hub-agent/internal/offline"
)

// CommandAck matches Section 6.3 acknowledgement returned by the hub after local execution.
type CommandAck struct {
	CmdID          string         `json:"cmd_id"`
	HubID          string         `json:"hub_id"`
	Outcome        string         `json:"outcome"` // acked | rejected | failed
	Reason         string         `json:"reason,omitempty"`
	ResultingState map[string]any `json:"resulting_state,omitempty"`
	LatencyMs      int64          `json:"latency_ms"`
	AckedAt        string         `json:"acked_at"`
}

// LocalDeviceBridge abstracts Home Assistant local WebSocket execution.
type LocalDeviceBridge interface {
	Execute(roomID, deviceID, capability string, params map[string]any) (map[string]any, error)
}

// CommandExecutor verifies Ed25519 signature + TTL + replay + local allowlist before executing locally.
type CommandExecutor struct {
	hubID    string
	verifier *hubcrypto.Verifier
	cache    *offline.Cache
	bridge   LocalDeviceBridge
}

func NewCommandExecutor(hubID string, verifier *hubcrypto.Verifier, cache *offline.Cache, bridge LocalDeviceBridge) *CommandExecutor {
	return &CommandExecutor{hubID: hubID, verifier: verifier, cache: cache, bridge: bridge}
}

func (e *CommandExecutor) Handle(cmd hubcrypto.SignedCommand, now time.Time) CommandAck {
	start := time.Now()
	if err := e.verifier.Verify(cmd, now); err != nil {
		return CommandAck{
			CmdID:     cmd.CmdID,
			HubID:     e.hubID,
			Outcome:   "rejected",
			Reason:    fmt.Sprintf("signature/replay check failed: %v", err),
			LatencyMs: time.Since(start).Milliseconds(),
			AckedAt:   now.UTC().Format(time.RFC3339),
		}
	}

	if actorType, _ := cmd.Actor["type"].(string); actorType == "guest" {
		if !e.cache.IsAllowed(cmd.Target.RoomID, cmd.Target.DeviceID, now) {
			return CommandAck{
				CmdID:     cmd.CmdID,
				HubID:     e.hubID,
				Outcome:   "rejected",
				Reason:    "target device is not on local cached room allowlist or grant expired",
				LatencyMs: time.Since(start).Milliseconds(),
				AckedAt:   now.UTC().Format(time.RFC3339),
			}
		}
	}

	state, err := e.bridge.Execute(cmd.Target.RoomID, cmd.Target.DeviceID, cmd.Target.Capability, cmd.Params)
	if err != nil {
		return CommandAck{
			CmdID:     cmd.CmdID,
			HubID:     e.hubID,
			Outcome:   "failed",
			Reason:    err.Error(),
			LatencyMs: time.Since(start).Milliseconds(),
			AckedAt:   now.UTC().Format(time.RFC3339),
		}
	}

	return CommandAck{
		CmdID:          cmd.CmdID,
		HubID:          e.hubID,
		Outcome:        "acked",
		ResultingState: state,
		LatencyMs:      time.Since(start).Milliseconds(),
		AckedAt:        now.UTC().Format(time.RFC3339),
	}
}
