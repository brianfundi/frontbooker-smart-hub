package crypto

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"sync"
	"time"
)

type SignedCommand struct {
	CmdID            string         `json:"cmd_id"`
	TenantID         string         `json:"tenant_id"`
	PropertyID       string         `json:"property_id"`
	RoomID           string         `json:"room_id"`
	DeviceID         string         `json:"device_id"`
	CapabilityAction string         `json:"capability_action"`
	Params           map[string]any `json:"params"`
	IssuedAt         string         `json:"issued_at"`
	ExpiresAt        string         `json:"expires_at"`
	HighRisk         bool           `json:"high_risk"`
	SignatureB64     string         `json:"signature_b64"`
}

// Verifier enforces Ed25519 command integrity, replay protection, and a Clock-Sync Gate.
// Raspberry Pi hubs lack a battery-backed RTC; after a power cut, high-risk commands
// (e.g. unlock_door) are blocked until NTP or cloud time offset synchronization succeeds.
type Verifier struct {
	pubKey          ed25519.PublicKey
	mu              sync.Mutex
	seen            map[string]time.Time
	clockSynced     bool
	cloudTimeOffset time.Duration
}

func NewVerifier(publicKeyPEM string) (*Verifier, error) {
	block, _ := pem.Decode([]byte(publicKeyPEM))
	if block == nil {
		return nil, errors.New("invalid Ed25519 public key PEM")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	pub, ok := parsed.(ed25519.PublicKey)
	if !ok {
		return nil, errors.New("public key is not Ed25519")
	}
	return &Verifier{
		pubKey:      pub,
		seen:        make(map[string]time.Time),
		clockSynced: true,
	}, nil
}

// SetClockSync updates the hub's time synchronization status and cloud-provided offset.
func (v *Verifier) SetClockSync(synced bool, offset time.Duration) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.clockSynced = synced
	v.cloudTimeOffset = offset
}

func (v *Verifier) Verify(cmd SignedCommand, now time.Time) error {
	v.mu.Lock()
	synced := v.clockSynced
	offset := v.cloudTimeOffset
	v.mu.Unlock()

	if !synced && (cmd.HighRisk || cmd.CapabilityAction == "unlock_door") {
		return errors.New("clock unsynced after power loss: high-risk commands blocked until NTP/cloud time sync")
	}

	effectiveNow := now.Add(offset)
	exp, err := time.Parse(time.RFC3339, cmd.ExpiresAt)
	if err != nil || effectiveNow.After(exp) {
		return errors.New("command expired (TTL exceeded)")
	}

	v.mu.Lock()
	defer v.mu.Unlock()
	if _, replay := v.seen[cmd.CmdID]; replay {
		return errors.New("replay detected: cmd_id already executed")
	}

	unsigned := map[string]any{
		"cmd_id":            cmd.CmdID,
		"tenant_id":         cmd.TenantID,
		"property_id":       cmd.PropertyID,
		"room_id":           cmd.RoomID,
		"device_id":         cmd.DeviceID,
		"capability_action": cmd.CapabilityAction,
		"params":            cmd.Params,
		"issued_at":         cmd.IssuedAt,
		"expires_at":        cmd.ExpiresAt,
		"high_risk":         cmd.HighRisk,
	}
	payload, err := json.Marshal(unsigned)
	if err != nil {
		return err
	}
	sig, err := base64.StdEncoding.DecodeString(cmd.SignatureB64)
	if err != nil {
		return errors.New("invalid base64 signature")
	}
	if !ed25519.Verify(v.pubKey, payload, sig) {
		return errors.New("invalid Ed25519 signature")
	}

	v.seen[cmd.CmdID] = exp
	return nil
}
