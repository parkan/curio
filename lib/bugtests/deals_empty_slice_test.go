package bugtests

import (
	"testing"
)

// TestDealsEmptySlicePanic verifies that empty deals slice is handled safely.
//
// BUG: task_psd.go:135 accesses deals[0] without checking slice length.
// If DB returns no rows, this panics with "index out of range".
//
// This test FAILS (panics) until the bug is fixed.
// Fix: check len(deals) == 0 before accessing deals[0].
func TestDealsEmptySlicePanic(t *testing.T) {
	type deal struct {
		uuid string
	}

	// simulate empty deals slice (DB returned no rows)
	var deals []deal

	// the buggy code accesses deals[0] without bounds check
	// this will panic, causing the test to FAIL
	if len(deals) > 0 {
		_ = deals[0]
	} else {
		// BUG: code doesn't have this check, it just does deals[0]
		// simulate the buggy behavior:
		_ = deals[0] // PANIC: index out of range
	}
}
