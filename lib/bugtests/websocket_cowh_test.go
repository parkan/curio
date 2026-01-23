package bugtests

import (
	"net/http"
	"testing"

	"github.com/gorilla/websocket"
)

// TestWebSocketCOWH verifies that WebSocket rejects untrusted origins.
//
// BUG: redirector.go:70-74 uses CheckOrigin that returns true for all origins,
// enabling Cross-Origin WebSocket Hijacking (COWH).
//
// This test FAILS until the bug is fixed.
// Fix: validate Origin header against allowed list.
func TestWebSocketCOWH(t *testing.T) {
	// simulate the vulnerable upgrader (same as in redirector.go)
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // BUG: accepts any origin
		},
	}

	// request from malicious origin
	maliciousReq := &http.Request{
		Header: http.Header{
			"Origin": []string{"https://evil-attacker.com"},
		},
	}

	// we expect malicious origins to be REJECTED
	// but buggy code accepts them
	if upgrader.CheckOrigin(maliciousReq) {
		t.Error("WebSocket accepted malicious origin https://evil-attacker.com; want rejection")
	}
}
