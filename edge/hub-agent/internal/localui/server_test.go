package localui

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFreshInstallLockedUntilEnrolledWith15MinCode(t *testing.T) {
	// Mock Smart Property Gateway validating 15-minute single-use claim codes
	used := false
	gw := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/smart-property/v1/hubs/enroll" {
			http.NotFound(w, r)
			return
		}
		var req struct {
			ClaimCode string `json:"claim_code"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req.ClaimCode != "FB-9A2C4E" || used {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"Invalid, used, or expired claim code."}`))
			return
		}
		used = true
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"mtls_provisioned":true}`))
	}))
	defer gw.Close()

	state := NewState("hub_test_01", gw.URL, "ws://127.0.0.1:8123/api/websocket")
	mux := NewMux(state, nil)

	// 1. Fresh install must be unusable on all operational endpoints
	for _, path := range []string{"/api/inventory", "/api/controller/test", "/api/diagnostics/preview", "/api/ota/check"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 Forbidden on %s before enrollment, got %d", path, rec.Code)
		}
	}

	// 2. Root HTML presents the verification code gate matching Partner Dashboard tokens
	homeReq := httptest.NewRequest(http.MethodGet, "/", nil)
	homeRec := httptest.NewRecorder()
	mux.ServeHTTP(homeRec, homeReq)
	body := homeRec.Body.String()
	if !strings.Contains(body, `id="pair-gate"`) || !strings.Contains(body, "#101112") || !strings.Contains(body, "#B28A45") {
		t.Fatalf("expected Partner-matched verification gate UI on /")
	}

	// 3. Invalid claim code fails and keeps hub locked
	badReq := httptest.NewRequest(http.MethodPost, "/api/enroll", bytes.NewBufferString(`{"claim_code":"FB-WRONG1"}`))
	badRec := httptest.NewRecorder()
	mux.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on invalid claim code, got %d", badRec.Code)
	}

	// 3b. Unreachable cloud gateway fails closed (502) and keeps hub locked
	offlineState := NewState("hub_test_offline", "http://127.0.0.1:1", "ws://127.0.0.1:8123/api/websocket")
	offlineMux := NewMux(offlineState, nil)
	offlineReq := httptest.NewRequest(http.MethodPost, "/api/enroll", bytes.NewBufferString(`{"claim_code":"FB-9A2C4E"}`))
	offlineRec := httptest.NewRecorder()
	offlineMux.ServeHTTP(offlineRec, offlineReq)
	if offlineRec.Code != http.StatusBadGateway || offlineState.Enrolled {
		t.Fatalf("expected 502 fail-closed when cloud unreachable, got %d (enrolled=%v)", offlineRec.Code, offlineState.Enrolled)
	}

	// 4. Valid 15-minute claim code enrolls and unlocks hub
	okReq := httptest.NewRequest(http.MethodPost, "/api/enroll", bytes.NewBufferString(`{"claim_code":"FB-9A2C4E"}`))
	okRec := httptest.NewRecorder()
	mux.ServeHTTP(okRec, okReq)
	if okRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on valid claim code, got %d: %s", okRec.Code, okRec.Body.String())
	}

	// 5. Operational endpoints now return 200 OK
	invReq := httptest.NewRequest(http.MethodGet, "/api/inventory", nil)
	invRec := httptest.NewRecorder()
	mux.ServeHTTP(invRec, invReq)
	if invRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/inventory after enrollment, got %d", invRec.Code)
	}
}
