package devicestore

import (
	"testing"

	"github.com/stretchr/testify/require"
)

// TestAPrintKeepsTheLabelItOpenedWith holds the label to the first write that
// carries it. The flush writes the row again on every reading and none of those
// writes carries a label.
func TestAPrintKeepsTheLabelItOpenedWith(t *testing.T) {
	t.Parallel()

	forEachEngine(t, func(t *testing.T, e engine) {
		store := newStore(t, e)
		aRegisteredDevice(t, store, "p-alpha", "Alpha")

		opened := aRunningJob("p-alpha", "7")
		opened.StartedBy = "user:ada"
		require.NoError(t, store.SaveDeviceJobs(t.Context(), opened))

		restated := aRunningJob("p-alpha", "7")
		restated.Progress = 80
		require.NoError(t, store.SaveDeviceJobs(t.Context(), restated))

		found, held, err := store.PrinterJobByID(t.Context(), opened.JobID)
		require.NoError(t, err)
		require.True(t, held)
		require.Equal(t, "user:ada", found.StartedBy)
		require.InDelta(t, 80, found.Progress, 0.0001)
	})
}
