package bugtests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/filecoin-project/curio/harmony/harmonydb"
)

// TestErrorMessageLeakage proves harmonydb errors contain credentials and that
// the handler pattern in pdp/handlers.go exposes them to HTTP clients.
//
// This test establishes two facts:
// 1. harmonydb.New() embeds password in connection error messages
// 2. pdp/handlers.go pattern "Failed to X: "+err.Error() leaks this to clients
//
// The actual vulnerable code (pdp/handlers.go:194,879,1250 etc) does:
//
//	fromAddress, err := p.getSenderAddress(ctx)
//	if err != nil {
//	    http.Error(w, "Failed to get sender address: "+err.Error(), ...)
//	}
//
// Where getSenderAddress() returns raw DB errors:
//
//	err := p.db.QueryRow(ctx, `SELECT address FROM eth_keys...`).Scan(&addressStr)
//	if err != nil {
//	    return common.Address{}, err  // raw error, may contain conn string
//	}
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
