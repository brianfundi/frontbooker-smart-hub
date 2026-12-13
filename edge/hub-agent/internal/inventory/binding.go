package inventory

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// FrontbookerRoom represents an existing canonical room fetched from Frontbooker Cloud inventory.
type FrontbookerRoom struct {
	RoomID     string `json:"room_id"`
	PropertyID string `json:"property_id"`
	Name       string `json:"name"`
}

// DeviceBinding uniquely maps one local controller entity to exactly one Frontbooker Room.
// Carries the complete fault-traceability chain: Property -> Room -> Hub -> Controller -> Appliance.
type DeviceBinding struct {
	PropertyID       string `json:"property_id"`
	RoomID           string `json:"room_id"`
	HubID            string `json:"hub_id"`
	ControllerType   string `json:"controller_type"`
	ExternalEntityID string `json:"external_entity_id"`
	Capability       string `json:"capability"`
	DisplayName      string `json:"display_name"`
	HealthStatus     string `json:"health_status"` // online | offline | unresponsive | low_battery
	FaultReason      string `json:"fault_reason,omitempty"`
	UpdatedAtUTC     string `json:"updated_at_utc"`
}

type persistedState struct {
	HubID      string                   `json:"hub_id"`
	PropertyID string                   `json:"property_id"`
	Rooms      map[string]FrontbookerRoom `json:"rooms"`
	Bindings   map[string]DeviceBinding `json:"bindings"`
}

type Registry struct {
	mu         sync.RWMutex
	storePath  string
	propertyID string
	hubID      string
	rooms      map[string]FrontbookerRoom
	byEntityID map[string]DeviceBinding
}

func NewRegistry(hubID, propertyID string, rooms []FrontbookerRoom) *Registry {
	return NewPersistentRegistry("", hubID, propertyID, rooms)
}

// NewPersistentRegistry loads previously persisted room-to-entity bindings from disk
// so blackout reboots retain exact inventory bindings even before cloud connectivity returns.
func NewPersistentRegistry(storePath, hubID, propertyID string, rooms []FrontbookerRoom) *Registry {
	rm := make(map[string]FrontbookerRoom, len(rooms))
	for _, r := range rooms {
		rm[r.RoomID] = r
	}
	reg := &Registry{
		storePath:  storePath,
		propertyID: propertyID,
		hubID:      hubID,
		rooms:      rm,
		byEntityID: make(map[string]DeviceBinding),
	}
	if storePath != "" {
		if data, err := os.ReadFile(storePath); err == nil {
			var snap persistedState
			if json.Unmarshal(data, &snap) == nil && snap.PropertyID == propertyID {
				for k, v := range snap.Rooms {
					reg.rooms[k] = v
				}
				for k, v := range snap.Bindings {
					reg.byEntityID[k] = v
				}
			}
		}
	}
	return reg
}

func (r *Registry) persistLocked() error {
	if r.storePath == "" {
		return nil
	}
	_ = os.MkdirAll(filepath.Dir(r.storePath), 0700)
	snap := persistedState{
		HubID:      r.hubID,
		PropertyID: r.propertyID,
		Rooms:      r.rooms,
		Bindings:   r.byEntityID,
	}
	data, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	tmpPath := r.storePath + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmpPath, r.storePath)
}

// AssignEntity uniquely binds a local entity to an existing Frontbooker room.
// Rejects unknown rooms and prevents the same entity from being bound to two different rooms simultaneously.
func (r *Registry) AssignEntity(b DeviceBinding) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	room, exists := r.rooms[b.RoomID]
	if !exists || room.PropertyID != r.propertyID {
		return fmt.Errorf("room %q does not belong to assigned Frontbooker property %q", b.RoomID, r.propertyID)
	}
	if prev, taken := r.byEntityID[b.ExternalEntityID]; taken && prev.RoomID != b.RoomID {
		return fmt.Errorf("conflict: entity %q is already uniquely assigned to room %q; unassign first", b.ExternalEntityID, prev.RoomID)
	}
	if b.ExternalEntityID == "" || b.Capability == "" {
		return errors.New("external_entity_id and capability are required")
	}

	b.PropertyID = r.propertyID
	b.HubID = r.hubID
	if b.HealthStatus == "" {
		b.HealthStatus = "online"
	}
	b.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
	r.byEntityID[b.ExternalEntityID] = b
	return r.persistLocked()
}

// ReportFault records a traceable controller or appliance failure tied to its exact Property and Room.
func (r *Registry) ReportFault(externalEntityID, healthStatus, reason string) (DeviceBinding, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.byEntityID[externalEntityID]
	if !ok {
		return DeviceBinding{}, fmt.Errorf("entity %q is not bound to any Frontbooker room", externalEntityID)
	}
	b.HealthStatus = healthStatus
	b.FaultReason = reason
	b.UpdatedAtUTC = time.Now().UTC().Format(time.RFC3339)
	r.byEntityID[externalEntityID] = b
	_ = r.persistLocked()
	return b, nil
}

func (r *Registry) ListBindings() []DeviceBinding {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]DeviceBinding, 0, len(r.byEntityID))
	for _, b := range r.byEntityID {
		out = append(out, b)
	}
	return out
}

func (r *Registry) ListRooms() []FrontbookerRoom {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]FrontbookerRoom, 0, len(r.rooms))
	for _, rm := range r.rooms {
		out = append(out, rm)
	}
	return out
}
