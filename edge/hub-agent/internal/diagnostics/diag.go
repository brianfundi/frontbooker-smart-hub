package diagnostics

import (
	"errors"
	"regexp"
	"strings"
	"time"
)

// ApprovalToken represents explicit, time-limited host approval for remote log pull (Section 4.6 & 16.1).
type ApprovalToken struct {
	TokenID   string
	HubID     string
	ExpiresAt time.Time
}

var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(HA_LOCAL_TOKEN\s*=\s*)(\S+)`),
	regexp.MustCompile(`(?i)(Bearer\s+)([A-Za-z0-9\-._~+/]+=*)`),
	regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?-----END [A-Z ]*PRIVATE KEY-----`),
}

// CollectRedactedLogs enforces host approval and strips local HA tokens and private keys before upload.
func CollectRedactedLogs(hubID string, approval *ApprovalToken, rawLines []string, now time.Time) ([]string, error) {
	if approval == nil || approval.TokenID == "" {
		return nil, errors.New("remote diagnostics refused: explicit host approval required")
	}
	if approval.HubID != hubID {
		return nil, errors.New("remote diagnostics refused: approval token is scoped to a different hub")
	}
	if now.After(approval.ExpiresAt) {
		return nil, errors.New("remote diagnostics refused: host approval token expired")
	}

	joined := strings.Join(rawLines, "\n")
	for idx, re := range secretPatterns {
		if idx == 2 {
			joined = re.ReplaceAllString(joined, "[REDACTED_PRIVATE_KEY]")
		} else {
			joined = re.ReplaceAllString(joined, "${1}[REDACTED]")
		}
	}
	return strings.Split(joined, "\n"), nil
}
