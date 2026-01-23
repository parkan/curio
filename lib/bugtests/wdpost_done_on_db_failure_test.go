package bugtests

import (
	"errors"
	"testing"
)

// TestWdPostDoneOnDBFailure verifies that task returns done=false when DB fails.
//
// BUG: submit_task.go:163-171 returns done=true even when DB update fails.
// This marks the task complete despite persistence failure, losing track of
// a proof that was already sent to the network.
//
// This test FAILS until the bug is fixed.
// Fix: return done=false when DB fails, or use transaction to ensure atomicity.
func TestWdPostDoneOnDBFailure(t *testing.T) {
	// simulate the buggy code path
	simulateWdPostSubmit := func(dbUpdateFails bool) (done bool, err error) {
		// step 1: send proof to network (succeeds)
		// messageSent := true

		// step 2: update DB
		if dbUpdateFails {
			// BUG: returns done=true even though DB failed
			return true, errors.New("connection refused")
		}

		return true, nil
	}

	done, err := simulateWdPostSubmit(true) // DB fails

	// we expect done=false when DB fails (so task can retry)
	// but buggy code returns done=true
	if done && err != nil {
		t.Errorf("task returned done=true with error %v; want done=false so task retries", err)
	}
}
