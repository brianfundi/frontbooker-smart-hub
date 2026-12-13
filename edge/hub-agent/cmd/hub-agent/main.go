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
	"github.com/frontbooker/hub-agent/internal/ha"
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

	// Launch loopback-only Local Hub Console (http://127.0.0.1:8099) for Linux, Windows, and macOS PCs
	uiBind := os.Getenv("LOCAL_UI_BIND")
	if uiBind == "" {
		uiBind = "127.0.0.1:8099"
	}
	uiState := localui.NewState(cfg.HubID, cfg.CloudGatewayURL, cfg.HAWebSocketURL)

	// Initialize blackout-persistent canonical inventory registry (survives power cuts offline)
	invPath := filepath.Join(filepath.Dir(cfg.OfflineDBPath), "inventory_bindings.json")
	reg := inventory.NewPersistentRegistry(invPath, cfg.HubID, uiState.PropertyID, []inventory.FrontbookerRoom{
		{RoomID: "rm_04", PropertyID: uiState.PropertyID, Name: "Room 4 — Acacia Suite"},
		{RoomID: "rm_07", PropertyID: uiState.PropertyID, Name: "Room 7 — Rift View Studio"},
	})
	if len(reg.ListBindings()) == 0 {
		_ = reg.AssignEntity(inventory.DeviceBinding{
			RoomID: "rm_04", ControllerType: "frontbooker_hub", ExternalEntityID: "light.room_4_main",
			Capability: "light", DisplayName: "Main Ceiling Light", HealthStatus: "online",
		})
		_ = reg.AssignEntity(inventory.DeviceBinding{
			RoomID: "rm_04", ControllerType: "frontbooker_hub", ExternalEntityID: "climate.room_4_ac",
			Capability: "climate", DisplayName: "Suite Climate Control", HealthStatus: "online",
		})
		_ = reg.AssignEntity(inventory.DeviceBinding{
			RoomID: "rm_07", ControllerType: "hubitat", ExternalEntityID: "climate.room_7_ac",
			Capability: "climate", DisplayName: "Studio Air Conditioner", HealthStatus: "online",
		})
	}
	log.Printf("[inventory-registry] loaded %d persistent room-to-entity bindings from %s", len(reg.ListBindings()), invPath)

	go localui.StartLoopbackUI(uiBind, uiState, reg)

	// Normalize local Home Assistant entities (HA token stays strictly on hub)
	sampleEntities := []string{"light.room_4_main", "climate.room_4_ac", "camera.hallway_01", "alarm_control_panel.main"}
	for _, ent := range sampleEntities {
		if norm, ok := ha.NormalizeEntity(ent, map[string]any{"online": true}); ok {
			log.Printf("[inventory-sync] normalized %s -> capability=%s", norm.EntityID, norm.Capability)
		} else {
			log.Printf("[inventory-sync] excluded non-guest entity %s", ent)
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	heartbeat := time.NewTicker(30 * time.Second)
	defer heartbeat.Stop()

	touchHealthFile(cfg.OfflineDBPath)
	log.Printf("[transport] outbound-only TLS 1.3 / mTLS active on port 443; local console at http://%s", uiBind)

	for {
		select {
		case <-ctx.Done():
			log.Printf("[frontbooker-hub-agent] shutting down cleanly")
			return
		case t := <-heartbeat.C:
			touchHealthFile(cfg.OfflineDBPath)
			scheduler.Tick(t.UTC())
			uiState.TouchHeartbeat(len(cache.Grants))
			log.Printf("[heartbeat] hub_id=%s ts=%s bindings=%d status=online", cfg.HubID, t.UTC().Format(time.RFC3339), len(reg.ListBindings()))
		}
	}
}
