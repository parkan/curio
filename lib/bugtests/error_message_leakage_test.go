package bugtests

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/filecoin-project/curio/harmony/harmonydb"
)

// TestErrorMessageLeakage proves harmonydb errors contain credentials and that
// the handler pattern in pdp/handlers.go exposes them to HTTP clients.
//
// Attack chain:
// 1. DB goes down (network issue, restart, OOM kill)
// 2. Client calls POST /pdp/proof-sets
// 3. getSenderAddress() fails with connection error containing password
// 4. Handler returns verbatim: "Failed to get sender address: postgresql://user:PASS@host/db..."
// 5. Attacker gets DB credentials from HTTP response
// 6. Attacker connects to DB, reads eth_keys.private_key (plaintext!)
// 7. ETH private key -> derive FIL key -> full SP takeover
//
// This test FAILS until the bug is fixed.
func TestErrorMessageLeakage(t *testing.T) {
	password := "supersecretpassword123"

	// fact 1: harmonydb embeds password in error
	_, err := harmonydb.New(
		[]string{"nonexistent.invalid"},
		"curio_user",
		password,
		"curio",
		"5432",
		false,
		"",
	)
	if err == nil {
		t.Skip("unexpectedly connected to DB")
	}

	errMsg := err.Error()
	if !strings.Contains(errMsg, password) {
		t.Fatalf("precondition failed: password not in error (got: %s)", errMsg)
	}
	t.Logf("harmonydb error contains password: %s", errMsg)

	// fact 2: handler pattern leaks error to client
	// this is the exact pattern from pdp/handlers.go:194
	handler := func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Failed to get sender address: "+errMsg, http.StatusInternalServerError)
	}

	req := httptest.NewRequest("POST", "/pdp/proof-sets", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	body := rec.Body.String()

	// password should NOT be in HTTP response - but buggy code leaks it
	if strings.Contains(body, password) {
		t.Errorf("password leaked to HTTP client!\nresponse: %s", strings.TrimSpace(body))
	}
	if strings.Contains(body, "postgresql://") {
		t.Errorf("connection string leaked to HTTP client!\nresponse: %s", strings.TrimSpace(body))
	}
}

// TestErrorMessageLeakageLive makes real HTTP requests to a running curio instance.
//
// Set CURIO_TEST_ENDPOINT to the base URL (e.g., http://localhost:12300)
// and optionally CURIO_TEST_AUTH for bearer token.
//
// Run during DB outage or with DB killed to observe leaked credentials.
//
// Usage:
//
//	CURIO_TEST_ENDPOINT=http://localhost:12300 go test -v -run TestErrorMessageLeakageLive ./lib/bugtests/
func TestErrorMessageLeakageLive(t *testing.T) {
	endpoint := os.Getenv("CURIO_TEST_ENDPOINT")
	if endpoint == "" {
		t.Skip("set CURIO_TEST_ENDPOINT to run live test")
	}

	client := &http.Client{Timeout: 5 * time.Second}

	// endpoints that trigger DB queries (from pdp/handlers.go)
	endpoints := []struct {
		method string
		path   string
	}{
		{"POST", "/pdp/proof-sets"},
		{"GET", "/pdp/proof-sets/1"},
		{"GET", "/pdp/proof-sets/created/0x1234"},
	}

	// patterns that should NEVER appear in HTTP responses
	sensitivePatterns := []string{
		"postgresql://",
		"postgres://",
		"password=",
		":5432/",
		"@localhost:",
		"@127.0.0.1:",
		"connection refused",
		"unable to connect to db",
		"failed to connect to",
	}

	for _, ep := range endpoints {
		t.Run(ep.method+" "+ep.path, func(t *testing.T) {
			req, err := http.NewRequest(ep.method, endpoint+ep.path, nil)
			if err != nil {
				t.Fatalf("failed to create request: %v", err)
			}

			if auth := os.Getenv("CURIO_TEST_AUTH"); auth != "" {
				req.Header.Set("Authorization", "Bearer "+auth)
			}

			resp, err := client.Do(req)
			if err != nil {
				t.Logf("request failed (expected if endpoint down): %v", err)
				return
			}
			defer resp.Body.Close()

			body, _ := io.ReadAll(resp.Body)
			bodyStr := string(body)

			// check for sensitive info leakage
			for _, pattern := range sensitivePatterns {
				if strings.Contains(strings.ToLower(bodyStr), strings.ToLower(pattern)) {
					t.Errorf("sensitive pattern %q found in response!\nstatus: %d\nbody: %s",
						pattern, resp.StatusCode, bodyStr)
				}
			}
		})
	}
}
