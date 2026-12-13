package config

import "os"

// HubConfig holds local-only hub configuration.
// IMPORTANT (Section 6.4): HALocalToken NEVER leaves the hub.
type HubConfig struct {
	HubID           string
	CloudGatewayURL string
	ClaimCode       string
	ClientCertPath  string
	ClientKeyPath   string
	CACertPath      string
	HAWebSocketURL  string
	HALocalToken    string
	OfflineDBPath   string
}

func Load() HubConfig {
	return HubConfig{
		HubID:           envOr("HUB_ID", "hub_nbo_01"),
		CloudGatewayURL: envOr("CLOUD_GATEWAY_URL", "https://gateway.frontbooker.local"),
		ClaimCode:       os.Getenv("HUB_CLAIM_CODE"),
		ClientCertPath:  envOr("MTLS_CERT_PATH", "/data/hub-client.crt"),
		ClientKeyPath:   envOr("MTLS_KEY_PATH", "/data/hub-client.key"),
		CACertPath:      envOr("MTLS_CA_PATH", "/data/frontbooker-ca.crt"),
		HAWebSocketURL:  envOr("HA_WS_URL", "ws://homeassistant.local:8123/api/websocket"),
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
