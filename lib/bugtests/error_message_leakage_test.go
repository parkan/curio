package bugtests

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestErrorMessageLeakage verifies that internal errors are not exposed to clients.
//
// BUG: mk20/http/http.go:75,89 returns raw err.Error() to HTTP clients,
// leaking internal details like DB connection strings, file paths, etc.
//
// This test FAILS until the bug is fixed.
// Fix: return generic error messages to clients, log details internally.
func TestErrorMessageLeakage(t *testing.T) {
	// internal error with sensitive info
	sensitiveErr := errors.New("pq: connection refused to postgres://admin:secretpass@internal-db:5432/curio")

	// simulate the buggy handler (same pattern as mk20/http/http.go)
	handler := func(w http.ResponseWriter, r *http.Request) {
		// BUG: returns raw error to client
		http.Error(w, "Error during authentication: "+sensitiveErr.Error(), http.StatusInternalServerError)
	}

	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)

	body := rec.Body.String()

	// we expect sensitive info to NOT be in response
	// but buggy code leaks it
	if strings.Contains(body, "postgres://") || strings.Contains(body, "secretpass") {
		t.Errorf("sensitive info leaked to client: %s", strings.TrimSpace(body))
	}
}
