package offline

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

// CachedGrant allows the hub to enforce room allowlists and run check-in/checkout scenes offline (Section 4.5).
type CachedGrant struct {
	GrantID          string    `json:"grant_id"`
	RoomID           string    `json:"room_id"`
	ValidFrom        time.Time `json:"valid_from"`
	ValidTo          time.Time `json:"valid_to"`
	AllowedDeviceIDs []string  `json:"allowed_device_ids"`
}

type Cache struct {
	path   string
	mu     sync.RWMutex
	Grants map[string]CachedGrant `json:"grants"`
}

func NewCache(path string) *Cache {
	c := &Cache{
		path:   path,
		Grants: make(map[string]CachedGrant),
	}
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &c.Grants)
	}
	return c
}

func (c *Cache) UpsertGrant(g CachedGrant) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Grants[g.RoomID] = g
	data, err := json.MarshalIndent(c.Grants, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(c.path, data, 0600)
}

func (c *Cache) IsAllowed(roomID, deviceID string, now time.Time) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	grant, ok := c.Grants[roomID]
	if !ok {
		return false
	}
	if now.Before(grant.ValidFrom) || now.After(grant.ValidTo) {
		return false
	}
	for _, id := range grant.AllowedDeviceIDs {
		if id == deviceID {
			return true
		}
	}
	return false
}
