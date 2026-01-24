package bugtests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/filecoin-project/curio/harmony/harmonydb"
)

// TestErrorMessageLeakage verifies that DB connection errors leak credentials.
//
// BUG: pdp/handlers.go returns raw err.Error() to HTTP clients at lines:
// 194, 202, 209, 227, 367, 405, 425, 442, 488, 513, 525, 561, 618, 650, etc.
//
// Attack chain:
// 1. DB goes down temporarily
// 2. PDP handler calls getSenderAddress() which queries eth_keys
// 3. Connection error contains postgresql://user:PASSWORD@host/db
// 4. Error is returned verbatim to HTTP client
// 5. Attacker gets DB credentials
// 6. eth_keys table contains private keys -> full takeover
//
// This test FAILS until the bug is fixed.
func TestErrorMessageLeakage(t *testing.T) {
	// try to connect to non-existent DB with known credentials
	// this simulates what happens when DB is temporarily unreachable
	password := "supersecretpassword123"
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

	// simulate what pdp/handlers.go does at line 194:
	// http.Error(w, "Failed to get sender address: "+err.Error(), http.StatusInternalServerError)
	handler := func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "Failed to get sender address: "+errMsg, http.StatusInternalServerError)
	}

	req := httptest.NewRequest("POST", "/pdp/proof-sets", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	body := rec.Body.String()

	// password should NOT be in HTTP response
	// but buggy code leaks it via connection string in error
	if strings.Contains(errMsg, password) || strings.Contains(body, password) {
		t.Errorf("DB password leaked to client!\nerror: %s\nresponse: %s", errMsg, strings.TrimSpace(body))
	}
}
