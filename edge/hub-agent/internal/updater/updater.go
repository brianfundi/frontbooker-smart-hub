package updater

import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
)

// ReleaseManifest is signed by Frontbooker Cloud for staged firmware rollouts (Section 4.6 & 11).
type ReleaseManifest struct {
	Version     string `json:"version"`
	Cohort      string `json:"cohort"` // canary | beta | stable
	ImageRef    string `json:"image_ref"`
	SHA256      string `json:"sha256"`
	PublishedAt string `json:"published_at"`
	Sig         string `json:"sig"`
}

type Verifier struct {
	pubKey ed25519.PublicKey
}

func NewVerifier(releasePubKeyPEM []byte) (*Verifier, error) {
	block, _ := pem.Decode(releasePubKeyPEM)
	if block == nil {
		return nil, errors.New("invalid release public key PEM")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	pub, ok := parsed.(ed25519.PublicKey)
	if !ok {
		return nil, errors.New("release key is not Ed25519")
	}
	return &Verifier{pubKey: pub}, nil
}

// VerifyManifest validates the Ed25519 signature and confirms cohort eligibility before pulling any update.
func (v *Verifier) VerifyManifest(m ReleaseManifest, hubCohort, currentVersion string) (bool, error) {
	if m.Version == currentVersion {
		return false, nil
	}
	if !cohortEligible(hubCohort, m.Cohort) {
		return false, nil
	}
	sigBytes, err := base64.StdEncoding.DecodeString(m.Sig)
	if err != nil {
		return false, fmt.Errorf("decode release sig: %w", err)
	}
	unsigned := map[string]any{
		"cohort":       m.Cohort,
		"image_ref":    m.ImageRef,
		"published_at": m.PublishedAt,
		"sha256":       m.SHA256,
		"version":      m.Version,
	}
	canonical, err := json.Marshal(unsigned)
	if err != nil {
		return false, err
	}
	if !ed25519.Verify(v.pubKey, canonical, sigBytes) {
		return false, errors.New("release manifest Ed25519 signature verification failed")
	}
	return true, nil
}

// VerifyArtifactHash verifies the downloaded binary/image digest before atomic swap.
func VerifyArtifactHash(payload []byte, expectedHex string) error {
	sum := sha256.Sum256(payload)
	actual := hex.EncodeToString(sum[:])
	if actual != expectedHex {
		return fmt.Errorf("artifact SHA-256 mismatch: got %s, expected %s", actual, expectedHex)
	}
	return nil
}

func cohortEligible(hubCohort, releaseCohort string) bool {
	switch releaseCohort {
	case "stable":
		return true
	case "beta":
		return hubCohort == "canary" || hubCohort == "beta"
	case "canary":
		return hubCohort == "canary"
	default:
		return false
	}
}
