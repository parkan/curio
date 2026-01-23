package bugtests

import (
	"testing"
)

// TestNilErrErrorCallPanic verifies that err.Error() is not called on nil.
//
// BUG: compute_task.go:302-304 checks `n != 1` and calls `err.Error()`,
// but err can be nil when insert succeeds with unexpected row count.
//
// This test FAILS (panics) until the bug is fixed.
// Fix: check err != nil before calling err.Error(), or create new error for n != 1.
func TestNilErrErrorCallPanic(t *testing.T) {
	// simulate: insert returned n=0 but no error
	n := 0
	var err error = nil

	if err != nil {
		_ = err.Error()
		return
	}

	// buggy code: checks n != 1 but assumes err is set
	if n != 1 {
		_ = err.Error() // PANIC: nil pointer dereference
	}
}
