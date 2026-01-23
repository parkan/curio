package bugtests

import (
	"errors"
	"testing"
)

// TestRollbackOverwritesCallbackError verifies that callback error is preserved.
//
// BUG: userfuncs.go:240-246 overwrites retErr with rollback error,
// losing the original callback error.
//
// This test FAILS until the bug is fixed.
// Fix: use errors.Join to preserve both errors.
func TestRollbackOverwritesCallbackError(t *testing.T) {
	callbackErr := errors.New("callback failed: constraint violation")
	rollbackErr := errors.New("rollback failed: connection lost")

	// simulate the buggy transactionInner
	transactionInner := func(f func() (commit bool, err error)) (didCommit bool, retErr error) {
		var commit bool

		defer func() {
			if !commit {
				tmp := rollbackErr
				if tmp != nil {
					retErr = tmp // BUG: overwrites original error
				}
			}
		}()

		commit, err := f()
		if err != nil {
			return false, err
		}
		return commit, nil
	}

	_, err := transactionInner(func() (bool, error) {
		return false, callbackErr
	})

	// we expect the callback error to be preserved
	// but buggy code returns only the rollback error
	if !errors.Is(err, callbackErr) {
		t.Errorf("callback error lost; got %v, want error containing %v", err, callbackErr)
	}
}
