package app

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/prusa3d/prusa-connect/internal/authz"
	"github.com/prusa3d/prusa-connect/internal/platform/devicestore"
	"github.com/prusa3d/prusa-connect/internal/transport/http/httpapi"
)

// summedRecords answers the sums the store would.
type summedRecords struct {
	records

	sums []devicestore.JobWeight
}

func (r summedRecords) JobWeights(
	context.Context, authz.Subject, time.Time, time.Time,
) ([]devicestore.JobWeight, error) {
	return r.sums, nil
}

// The store sums by device and label together. The answer carries both views
// and the whole, heaviest first.
func TestThePrintedFilamentIsFoldedByPrinterAndByLabel(t *testing.T) {
	t.Parallel()

	d := &devices{records: summedRecords{sums: []devicestore.JobWeight{
		{DeviceID: "a", ProjectType: "business", FilamentOwner: "business", Prints: 2, Grams: 30},
		{DeviceID: "a", ProjectType: "personal", FilamentOwner: "personal", Prints: 1, Grams: 5},
		{DeviceID: "b", ProjectType: "business", FilamentOwner: "business", Prints: 1, Grams: 50},
	}}}

	got, err := d.JobWeights(t.Context(), "user:ada", httpapi.JobWeightQuery{})
	require.NoError(t, err)

	require.EqualValues(t, 4, got.Prints)
	require.InDelta(t, 85, got.Grams, 0.0001)
	require.Equal(t, []httpapi.DeviceWeight{
		{DeviceID: "b", Prints: 1, Grams: 50},
		{DeviceID: "a", Prints: 3, Grams: 35},
	}, got.Devices)
	require.Equal(t, []httpapi.CategoryWeight{
		{ProjectType: "business", FilamentOwner: "business", Prints: 3, Grams: 80},
		{ProjectType: "personal", FilamentOwner: "personal", Prints: 1, Grams: 5},
	}, got.Categories)
}
