package app

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"github.com/prusa3d/prusa-connect/internal/authz"
	"github.com/prusa3d/prusa-connect/internal/transport/http/httpapi"
)

// JobWeights sums the filament the finished prints took, in all, by printer
// and by label. The store resolves the permission inside its statement, so a
// printer the caller cannot observe adds nothing.
func (d *devices) JobWeights(
	ctx context.Context, principal string, query httpapi.JobWeightQuery,
) (httpapi.JobWeights, error) {
	who, err := authz.ParseSubject(principal)
	if err != nil {
		return httpapi.JobWeights{}, fmt.Errorf("read the caller's principal: %w", err)
	}

	sums, err := d.records.JobWeights(ctx, who, query.From, query.To)
	if err != nil {
		return httpapi.JobWeights{}, err
	}

	type label struct{ project, owner string }

	byDevice := map[string]*httpapi.DeviceWeight{}
	byLabel := map[label]*httpapi.CategoryWeight{}
	out := httpapi.JobWeights{Devices: []httpapi.DeviceWeight{}, Categories: []httpapi.CategoryWeight{}}

	for _, sum := range sums {
		out.Prints += sum.Prints
		out.Grams += sum.Grams

		device, held := byDevice[sum.DeviceID]
		if !held {
			device = &httpapi.DeviceWeight{DeviceID: sum.DeviceID}
			byDevice[sum.DeviceID] = device
		}

		device.Prints += sum.Prints
		device.Grams += sum.Grams

		key := label{sum.ProjectType, sum.FilamentOwner}

		category, held := byLabel[key]
		if !held {
			category = &httpapi.CategoryWeight{ProjectType: key.project, FilamentOwner: key.owner}
			byLabel[key] = category
		}

		category.Prints += sum.Prints
		category.Grams += sum.Grams
	}

	for _, device := range byDevice {
		out.Devices = append(out.Devices, *device)
	}

	for _, category := range byLabel {
		out.Categories = append(out.Categories, *category)
	}

	slices.SortFunc(out.Devices, func(a, b httpapi.DeviceWeight) int {
		return cmp.Or(cmp.Compare(b.Grams, a.Grams), cmp.Compare(a.DeviceID, b.DeviceID))
	})
	slices.SortFunc(out.Categories, func(a, b httpapi.CategoryWeight) int {
		return cmp.Or(cmp.Compare(b.Grams, a.Grams),
			cmp.Compare(a.ProjectType, b.ProjectType), cmp.Compare(a.FilamentOwner, b.FilamentOwner))
	})

	return out, nil
}
