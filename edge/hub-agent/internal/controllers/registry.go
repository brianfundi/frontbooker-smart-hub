package controllers

import (
	"errors"
	"fmt"
	"strings"
)

// ControllerType represents local-LAN controllers bridged by the Frontbooker Hub Agent (Section 2).
type ControllerType string

const (
	ControllerFrontbookerHA    ControllerType = "frontbooker_hub"     // Tier 1: Bundled Home Assistant + Matter/Thread/Zigbee/Z-Wave
	ControllerHostHomeAssist   ControllerType = "home_assistant_host" // Tier 2: Existing host-run Home Assistant on LAN
	ControllerHubitatLocal     ControllerType = "hubitat"             // Tier 2: Hubitat Elevation Local Maker API
)

// CutControllers are explicitly unsupported as direct controllers (Section 2 Tier 3).
var cutControllers = map[string]string{
	"apple_home":  "Apple Home has no general server-side API; pair devices via Matter multi-admin to Frontbooker Hub.",
	"google_home": "Google Home has no general server-side API; pair devices via Matter multi-admin to Frontbooker Hub.",
	"alexa":       "Alexa has no general server-side API; pair devices via Matter multi-admin to Frontbooker Hub.",
}

// NormalizedDevice is the single brand-agnostic model emitted to Frontbooker Cloud (Principle 3).
type NormalizedDevice struct {
	ExternalID string         `json:"external_entity_id"`
	Controller ControllerType `json:"source_adapter"`
	Capability string         `json:"capability"`
	State      map[string]any `json:"last_state"`
}

// LocalControllerAdapter abstracts local LAN bridges (Home Assistant WebSocket, Host HA, Hubitat Maker API).
type LocalControllerAdapter interface {
	Type() ControllerType
	Normalize(rawID string, rawType string, rawState map[string]any) (NormalizedDevice, bool)
}

// ValidateControllerType enforces Section 2 Tier 1/2/3 cut rules.
func ValidateControllerType(kind string, usesConsumerPassword bool) error {
	if usesConsumerPassword {
		return errors.New("rejected by Principle 6: consumer-account passwords are never accepted")
	}
	lower := strings.ToLower(strings.TrimSpace(kind))
	if reason, isCut := cutControllers[lower]; isCut {
		return fmt.Errorf("Tier 3 cut rule: %s", reason)
	}
	switch ControllerType(lower) {
	case ControllerFrontbookerHA, ControllerHostHomeAssist, ControllerHubitatLocal:
		return nil
	default:
		return fmt.Errorf("unsupported local controller %q: must have a local protocol or documented API", kind)
	}
}

// HubitatAdapter normalizes Hubitat Elevation Maker API devices into Frontbooker capabilities.
type HubitatAdapter struct{}

func (h HubitatAdapter) Type() ControllerType { return ControllerHubitatLocal }

func (h HubitatAdapter) Normalize(rawID string, rawType string, rawState map[string]any) (NormalizedDevice, bool) {
	mapping := map[string]string{
		"Dimmer":     "light",
		"ColorBulb":  "light",
		"Thermostat": "climate",
		"WindowShade":"cover",
		"Switch":     "switch",
		"Lock":       "lock",
		"MediaPlayer":"media_player",
		"Sensor":     "sensor",
	}
	capName, ok := mapping[rawType]
	if !ok {
		return NormalizedDevice{}, false // Automatically drops Camera, Alarm, Siren, Microphone, etc.
	}
	return NormalizedDevice{
		ExternalID: "hubitat:" + rawID,
		Controller: ControllerHubitatLocal,
		Capability: capName,
		State:      rawState,
	}, true
}
