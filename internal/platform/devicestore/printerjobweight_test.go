package devicestore

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// The sums carry only finished prints, only on the devices the subject may
// observe, and only those that ended inside the range.
func TestThePrintedFilamentIsSummedByDeviceAndLabel(t *testing.T) {
	t.Parallel()

	forEachEngine(t, func(t *testing.T, e engine) {
		store := newStore(t, e)
		aRegisteredDevice(t, store, "p-alpha", "Alpha")
		aRegisteredDevice(t, store, "p-beta", "Beta")
		require.NoError(t, store.Write(t.Context(), mustTuple(t, "device:p-alpha#viewer@user:ivy")))

		labelled := func(number string, offset time.Duration, project string, grams float64, outcome string) PrinterJob {
			job := endedAt("p-alpha", number, offset)
			job.ProjectType, job.FilamentOwner, job.FilamentG, job.Outcome = project, "business", grams, outcome

			return job
		}

		hidden := endedAt("p-beta", "9", 0)
		hidden.Outcome, hidden.FilamentG = "finished", 99

		require.NoError(t, store.SaveDeviceJobs(t.Context(),
			labelled("1", 0, "business", 10, "finished"),
			labelled("2", time.Hour, "business", 5.5, "finished"),
			labelled("3", 2*time.Hour, "personal", 7, "finished"),
			labelled("4", 3*time.Hour, "personal", 40, "cancelled"),
			labelled("5", 48*time.Hour, "personal", 3, "finished"),
			hidden,
		))

		sums, err := store.JobWeights(t.Context(), subjectOf(t, "user:ivy"), time.Time{}, startedAt.Add(24*time.Hour))
		require.NoError(t, err)

		got := map[string]JobWeight{}
		for _, sum := range sums {
			got[sum.DeviceID+"/"+sum.ProjectType] = sum
		}

		require.Len(t, got, 2, "a device the subject may not observe, or a print outside the range, was summed")
		require.EqualValues(t, 2, got["p-alpha/business"].Prints)
		require.InDelta(t, 15.5, got["p-alpha/business"].Grams, 0.0001)
		require.EqualValues(t, 1, got["p-alpha/personal"].Prints, "a cancelled print was summed")
		require.InDelta(t, 7, got["p-alpha/personal"].Grams, 0.0001)
	})
}
