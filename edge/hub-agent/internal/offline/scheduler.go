package offline

import (
	"log"
	"time"
)

// SceneRunner runs pre-authorized check-in welcome and checkout reset scenes even when internet is down (Section 4.5).
type SceneRunner func(roomID, scene string) error

type Scheduler struct {
	cache  *Cache
	runner SceneRunner
	fired  map[string]bool
}

func NewScheduler(cache *Cache, runner SceneRunner) *Scheduler {
	return &Scheduler{cache: cache, runner: runner, fired: make(map[string]bool)}
}

// Tick evaluates all locally cached grants against current time and fires due welcome/checkout scenes once.
func (s *Scheduler) Tick(now time.Time) {
	s.cache.mu.RLock()
	grants := make([]CachedGrant, 0, len(s.cache.Grants))
	for _, g := range s.cache.Grants {
		grants = append(grants, g)
	}
	s.cache.mu.RUnlock()

	for _, g := range grants {
		welcomeKey := g.GrantID + ":welcome"
		if !s.fired[welcomeKey] && !now.Before(g.ValidFrom) && now.Before(g.ValidTo) {
			if err := s.runner(g.RoomID, "welcome"); err == nil {
				s.fired[welcomeKey] = true
				log.Printf("[offline-scheduler] fired welcome scene for room=%s grant=%s", g.RoomID, g.GrantID)
			}
		}

		checkoutKey := g.GrantID + ":checkout"
		if !s.fired[checkoutKey] && !now.Before(g.ValidTo) {
			if err := s.runner(g.RoomID, "checkout"); err == nil {
				s.fired[checkoutKey] = true
				log.Printf("[offline-scheduler] fired checkout scene for room=%s grant=%s", g.RoomID, g.GrantID)
			}
		}
	}
}
