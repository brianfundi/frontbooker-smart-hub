package config

import "os"

// HubConfig holds local-only hub configuration.
// IMPORTANT: HALocalToken NEVER leaves the hub.
type HubConfig struct {
	HubID           string
	CloudGatewayURL string
	ClientCertPath  string
	ClientKeyPath   string
	CACertPath      string
	HAWebSocketURL  string
	HALocalToken    string
	OfflineDBPath   string
}

func Load() HubConfig {
	return HubConfig{
		HubID:           envOr("HUB_ID", "hub_unpaired"),
		CloudGatewayURL: envOr("CLOUD_GATEWAY_URL", "https://frontbooker-smart-property-gateway-production.frontbooker.workers.dev"),
		ClientCertPath:  envOr("MTLS_CERT_PATH", "/data/hub-client.crt"),
		ClientKeyPath:   envOr("MTLS_KEY_PATH", "/data/hub-client.key"),
		CACertPath:      envOr("MTLS_CA_PATH", "/data/frontbooker-ca.crt"),
		HAWebSocketURL:  envOr("HA_WS_URL", "ws://127.0.0.1:8123/api/websocket"),
		HALocalToken:    os.Getenv("HA_LOCAL_TOKEN"),
		OfflineDBPath:   envOr("OFFLINE_DB_PATH", "/data/hub-offline.json"),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
