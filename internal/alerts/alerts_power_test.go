//go:build testing

package alerts_test

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/henrygd/beszel/internal/entities/system"
	beszelTests "github.com/henrygd/beszel/internal/tests"

	"ganigeorgiev.com/pocketbase/dbx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestPowerAlert covers the fork patch Power alert: triggers above the
// threshold in watts, resolves below it, and ignores missing readings.
func TestPowerAlert(t *testing.T) {
	hub, user := beszelTests.GetHubWithUser(t)
	defer hub.Cleanup()

	systems, err := beszelTests.CreateSystems(hub, 1, user.Id, "paused")
	require.NoError(t, err)
	systemRecord := systems[0]

	powerAlert, err := beszelTests.CreateRecord(hub, "alerts", map[string]any{
		"name":   "Power",
		"system": systemRecord.Id,
		"user":   user.Id,
		"value":  150, // watts
		"min":    1,
	})
	require.NoError(t, err)

	am := hub.GetAlertManager()
	check := func(watts float64) bool {
		systemRecord.Set("updated", time.Now().UTC())
		data := &system.CombinedData{Stats: system.Stats{Power: watts}, Info: system.Info{AgentVersion: "0.21.2"}}
		synctest.Test(t, func(t *testing.T) {
			require.NoError(t, am.HandleSystemAlerts(systemRecord, data))
		})
		powerAlert, err = hub.FindFirstRecordByFilter("alerts", "id={:id}", dbx.Params{"id": powerAlert.Id})
		require.NoError(t, err)
		return powerAlert.GetBool("triggered")
	}

	assert.False(t, check(80), "80 W is below 150 W")
	assert.True(t, check(240), "240 W is above 150 W")
	assert.True(t, check(0), "a missing reading must not resolve the alert")
	assert.False(t, check(120), "120 W resolves the alert")
}
