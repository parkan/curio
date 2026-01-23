package config

import (
	"sync"
	"testing"
)

// TestOnChangeDataRace demonstrates a data race between OnChange and Unlock.
//
// Bug location: deps/config/dynamic.go:42-53, 256
//   OnChange reads/writes dynamicLocker.notifier[p] without any lock
//   Unlock reads c.notifier[k] while holding cdmx, but OnChange doesn't acquire cdmx
//
// Run with: go test -race -run TestOnChangeDataRace ./deps/config/
func TestOnChangeDataRace(t *testing.T) {
	d := NewDynamic(42)

	var wg sync.WaitGroup
	wg.Add(2)

	// goroutine 1: repeatedly call OnChange
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			d.OnChange(func() {})
		}
	}()

	// goroutine 2: repeatedly call Set (which triggers Unlock -> reads notifier)
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			d.Set(i)
		}
	}()

	wg.Wait()
	// if -race is enabled, this should report a data race
	t.Log("if run with -race flag and no race detected, bug may be fixed or race is timing-dependent")
}
