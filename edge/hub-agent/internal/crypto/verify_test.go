package crypto_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"testing"
	"time"

	hubcrypto "github.com/frontbooker/hub-agent/internal/crypto"
)

func signCmd(t *testing.T, priv ed25519.PrivateKey, cmd hubcrypto.SignedCommand) hubcrypto.SignedCommand {
	t.Helper()
	unsigned := map[string]any{
		"actor":      cmd.Actor,
		"cmd_id":     cmd.CmdID,
		"expires_at": cmd.ExpiresAt,
		"hub_id":     cmd.HubID,
		"issued_at":  cmd.IssuedAt,
		"params":     cmd.Params,
		"risk":       cmd.Risk,
		"target": map[string]any{
			"capability": cmd.Target.Capability,
			"device_id":  cmd.Target.DeviceID,
			"room_id":    cmd.Target.RoomID,
		},
	}
	raw, err := json.Marshal(unsigned)
	if err != nil {
		t.Fatal(err)
	}
	cmd.Sig = base64.StdEncoding.EncodeToString(ed25519.Sign(priv, raw))
	return cmd
}

func TestVerifierAcceptsValidAndRejectsReplayAndExpired(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, _ := x509.MarshalPKIXPublicKey(pub)
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der})

	v, err := hubcrypto.NewVerifier("hub_nbo_01", pemBytes)
	if err != nil {
		t.Fatal(err)
	}

	now := time.Now().UTC()
	cmd := signCmd(t, priv, hubcrypto.SignedCommand{
		CmdID:     "01JTEST001",
		HubID:     "hub_nbo_01",
		IssuedAt:  now.Format(time.RFC3339),
		ExpiresAt: now.Add(20 * time.Second).Format(time.RFC3339),
		Actor:     map[string]any{"type": "guest", "id": "usr_9"},
		Target:    hubcrypto.CommandTarget{RoomID: "rm_04", DeviceID: "dev_light_04", Capability: "light.set"},
		Params:    map[string]any{"on": true, "brightness": 60},
		Risk:      "low",
	})

	if err := v.Verify(cmd, now); err != nil {
		t.Fatalf("expected valid command to pass, got: %v", err)
	}
	if err := v.Verify(cmd, now); err == nil {
		t.Fatal("expected replay of same cmd_id to be rejected")
	}
	if err := v.Verify(cmd, now.Add(30*time.Second)); err == nil {
		t.Fatal("expected expired command to be rejected")
	}
}
