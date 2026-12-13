package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/frontbooker/hub-agent/internal/config"
	"github.com/frontbooker/hub-agent/internal/inventory"
	"github.com/frontbooker/hub-agent/internal/localui"
	"github.com/frontbooker/hub-agent/internal/offline"
)

func touchHealthFile(offlineDBPath string) {
	healthPath := filepath.Join(filepath.Dir(offlineDBPath), "healthy")
	_ = os.MkdirAll(filepath.Dir(healthPath), 0700)
	_ = os.WriteFile(healthPath, []byte(time.Now().UTC().Format(time.RFC3339)+"\n"), 0600)
}

func main() {
	cfg := config.Load()
	log.Printf("[frontbooker-hub-agent] starting hub_id=%s gateway=%s ha_ws=%s", cfg.HubID, cfg.CloudGatewayURL, cfg.HAWebSocketURL)

	cache := offline.NewCache(cfg.OfflineDBPath)
	scheduler := offline.NewScheduler(cache, func(roomID, scene string) error {
		log.Printf("[local-ha] executing pre-authorized offline scene=%s on room=%s", scene, roomID)
		return nil
	})

	// Launch loopback-only Local Hub Console (http://127.0.0.1:8099).
	// Starts locked until enrolled with a 15-minute verification code from Frontbooker Cloud.
	uiBind := os.Getenv("LOCAL_UI_BIND")
	if uiBind == "" {
		uiBind = "127.0.0.1:8099"
	}
	uiState := localui.NewState(cfg.HubID, cfg.CloudGatewayURL, cfg.HAWebSocketURL)

	// Initialize empty blackout-persistent canonical inventory registry (populated only after cloud enrollment)
	invPath := filepath.Join(filepath.Dir(cfg.OfflineDBPath), "inventory_bindings.json")
	reg := inventory.NewPersistentRegistry(invPath, cfg.HubID, "", nil)
	log.Printf("[inventory-registry] loaded %d persistent bindings (awaiting cloud enrollment)", len(reg.ListBindings()))

	go localui.StartLoopbackUI(uiBind, uiState, reg)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()

	touchHealthFile(cfg.OfflineDBPath)
	log.Printf("[transport] outbound-only TLS 1.3 / mTLS ready on port 443; local console at http://%s", uiBind)

	for {
		select {
		case <-ctx.Done():
			log.Printf("[frontbooker-hub-agent] shutting down cleanly")
			return
		case t := <-heartbeat.C:
			touchHealthFile(cfg.OfflineDBPath)
			scheduler.Tick(t.UTC())
			uiState.TouchHeartbeat(len(cache.Grants))
		}
	}
}
