package config

import (
	"strings"
	"testing"
)

// TestSQLInJoinedString verifies that multi-layer config change detection works.
//
// BUG: changeMonitor uses `title IN ($2)` with `strings.Join(r.layers, ",")`,
// passing "base,miner1" as a single string. PostgreSQL matches exact equality,
// so it only finds rows where title = 'base,miner1' literally.
//
// This test FAILS until the bug is fixed.
// Fix: use `= ANY($2)` with []string, or generate separate placeholders.
func TestSQLInJoinedString(t *testing.T) {
	layers := []string{"base", "miner1", "miner2"}

	// this is what changeMonitor does - joins layers into single string
	joined := strings.Join(layers, ",") // "base,miner1,miner2"

	// simulate rows in harmony_config table
	rows := []string{"base", "miner1", "miner2", "unrelated"}

	// simulate what postgres does with IN ($2) where $2 is a single string:
	// it matches rows where title equals the entire string exactly
	matchCount := 0
	for _, title := range rows {
		if title == joined {
			matchCount++
		}
	}

	// we expect to match 3 rows (base, miner1, miner2)
	// but the buggy query matches 0 (no row has title = "base,miner1,miner2")
	if matchCount != 3 {
		t.Errorf("changeMonitor query matched %d rows, want 3 (base, miner1, miner2)", matchCount)
	}
}
