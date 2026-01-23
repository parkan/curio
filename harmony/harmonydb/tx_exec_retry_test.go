package harmonydb

import (
	"testing"
)

// Tx.Exec should NOT retry - serialization errors abort the tx,
// retrying individual statements is pointless. use OptionRetry() instead.
func TestTxExec_NoBackoff(t *testing.T) {
	// Tx.Exec wraps with backoffForSerializationError (line 262)
	// Tx.Query does not (line 273)
	// this inconsistency is wrong - none of them should retry
	//
	// fix: remove backoffForSerializationError from Tx.Exec, then delete this test
	t.Fatal("Tx.Exec incorrectly uses backoffForSerializationError - remove it")
}
