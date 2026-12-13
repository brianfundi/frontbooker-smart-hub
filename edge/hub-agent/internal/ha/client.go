package ha

import "strings"

// NormalizedEntity maps Home Assistant entity IDs into Frontbooker's normalized capability model (Section 4.2).
// Cameras, microphones, and alarm panels are dropped and never exposed to guests.
type NormalizedEntity struct {
	EntityID   string         `json:"external_entity_id"`
	Capability string         `json:"capability"`
	State      map[string]any `json:"last_state"`
}

var allowedDomains = map[string]string{
	"light":        "light",
	"climate":      "climate",
	"cover":        "cover",
	"switch":       "switch",
	"lock":         "lock",
	"media_player": "media_player",
	"sensor":       "sensor",
}

// NormalizeEntity returns (entity, true) if supported, or (_, false) if excluded (e.g. camera, alarm_control_panel).
func NormalizeEntity(entityID string, rawState map[string]any) (NormalizedEntity, bool) {
	parts := strings.SplitN(entityID, ".", 2)
	if len(parts) != 2 {
		return NormalizedEntity{}, false
	}
	capName, ok := allowedDomains[parts[0]]
	if !ok {
		return NormalizedEntity{}, false
	}
	return NormalizedEntity{
		EntityID:   entityID,
		Capability: capName,
		State:      rawState,
	}, true
}
