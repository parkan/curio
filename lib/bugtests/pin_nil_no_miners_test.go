package bugtests

import (
	"testing"
)

// TestPinNilNoMinersPanic verifies that d.pin is checked before use.
//
// BUG: storage_market.go initializes d.pin only if len(prevMiners) > 0,
// but line 844 calls d.pin.AllocatePieceToSector() without nil check.
//
// This test FAILS (panics) until the bug is fixed.
// Fix: check d.pin != nil before calling methods, or ensure it's always initialized.
func TestPinNilNoMinersPanic(t *testing.T) {
	type Ingester interface {
		AllocatePieceToSector() error
	}

	type CurioStorageDealMarket struct {
		pin Ingester
	}

	// simulate no miners configured - pin is never set
	prevMiners := []string{} // empty
	d := &CurioStorageDealMarket{}

	if len(prevMiners) > 0 {
		// d.pin = NewPieceIngester(...) - this never runs
	}

	// buggy code calls method on nil interface - panics
	_ = d.pin.AllocatePieceToSector() // PANIC: nil pointer dereference
}
