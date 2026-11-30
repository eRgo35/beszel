package records

import (
	"testing"

	"github.com/henrygd/beszel/internal/entities/system"
)

// Fork patch: power averages skip records without a plug reading.
func TestPowerAverageAvailableSamples(t *testing.T) {
	result := AverageSystemStatsSlice([]system.Stats{{Power: 100}, {}, {Power: 50.5}})
	if result.Power != 75.25 {
		t.Fatalf("got %v, want 75.25", result.Power)
	}
	if AverageSystemStatsSlice([]system.Stats{{}, {}}).Power != 0 {
		t.Fatal("invented power")
	}
}
