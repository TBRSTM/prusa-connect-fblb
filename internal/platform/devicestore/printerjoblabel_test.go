package devicestore

import (
	"testing"
	"time"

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
		opened.ProjectType = "business"
		opened.FilamentOwner = "personal"
		opened.FilamentG = 12.5
		require.NoError(t, store.SaveDeviceJobs(t.Context(), opened))

		restated := aRunningJob("p-alpha", "7")
		restated.Progress = 80
		require.NoError(t, store.SaveDeviceJobs(t.Context(), restated))

		found, held, err := store.PrinterJobByID(t.Context(), opened.JobID)
		require.NoError(t, err)
		require.True(t, held)
		require.Equal(t, "user:ada", found.StartedBy)
		require.Equal(t, "business", found.ProjectType)
		require.Equal(t, "personal", found.FilamentOwner)
		require.InDelta(t, 12.5, found.FilamentG, 0.0001)
		require.InDelta(t, 80, found.Progress, 0.0001)
	})
}

// TestClearingTheJobsKeepsRunningAndNewestPrints deletes the ended prints
// before an instant and keeps a running print, a print that ended after it,
// and the newest print of each device whatever its end.
func TestClearingTheJobsKeepsRunningAndNewestPrints(t *testing.T) {
	t.Parallel()

	forEachEngine(t, func(t *testing.T, e engine) {
		store := newStore(t, e)
		aRegisteredDevice(t, store, "p-alpha", "Alpha")
		aRegisteredDevice(t, store, "p-beta", "Beta")

		ended := func(device, number string, offset time.Duration) PrinterJob {
			job := aRunningJob(device, number)
			job.Started = startedAt.Add(offset)
			job.Ended = startedAt.Add(offset + time.Hour)

			return job
		}

		oldest := ended("p-alpha", "1", 0)
		older := ended("p-alpha", "2", 2*time.Hour)
		late := ended("p-alpha", "3", 48*time.Hour)
		running := aRunningJob("p-alpha", "4")
		running.Started = startedAt.Add(72 * time.Hour)
		onlyBeta := ended("p-beta", "1", 0)

		require.NoError(t, store.SaveDeviceJobs(t.Context(), oldest, older, late, running, onlyBeta))

		removed, err := store.DeleteEndedJobs(t.Context(), startedAt.Add(24*time.Hour))
		require.NoError(t, err)
		require.EqualValues(t, 2, removed)

		for _, gone := range []PrinterJob{oldest, older} {
			_, held, readErr := store.PrinterJobByID(t.Context(), gone.JobID)
			require.NoError(t, readErr)
			require.False(t, held, "%s ended before the instant and is still there", gone.JobID)
		}

		for _, kept := range []PrinterJob{late, running, onlyBeta} {
			_, held, readErr := store.PrinterJobByID(t.Context(), kept.JobID)
			require.NoError(t, readErr)
			require.True(t, held, "%s was deleted", kept.JobID)
		}
	})
}
