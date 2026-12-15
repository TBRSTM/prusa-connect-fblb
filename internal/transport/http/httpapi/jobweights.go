package httpapi

// The filament the fleet printed, summed by printer and by what each print was
// for. It is what a report on who used how much filament reads.

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

// jobWeightsPath is the sums. It sits under the prints it sums.
const jobWeightsPath = "/api/v1/jobs/weights"

// JobWeightQuery bounds when the summed prints ended. The zero value of either
// end is no bound.
type JobWeightQuery struct {
	From time.Time
	To   time.Time
}

// DeviceWeight is the finished prints of one printer and the filament they took.
type DeviceWeight struct {
	DeviceID string  `json:"device_id" doc:"The printer, as the listing reports it."`
	Prints   int64   `json:"prints"    doc:"How many prints finished on it."`
	Grams    float64 `json:"grams"     doc:"The grams of filament those prints took, as given when each was started."`
}

// CategoryWeight is the finished prints under one label and the filament they
// took. A print started without a label is under two empty values.
type CategoryWeight struct {
	//nolint:lll // the huma tag is one field's whole contract and does not wrap.
	ProjectType string `json:"project_type" doc:"What the prints were for: business, personal, or empty for prints started without a label, such as from the printer's own screen."`
	//nolint:lll // the huma tag is one field's whole contract and does not wrap.
	FilamentOwner string  `json:"filament_owner" doc:"Whose filament the prints used: business, personal, or empty for prints started without a label."`
	Prints        int64   `json:"prints"         doc:"How many prints finished under this label."`
	Grams         float64 `json:"grams"          doc:"The grams of filament those prints took."`
}

// JobWeights is the filament the fleet printed, three ways: in all, by printer
// and by label.
type JobWeights struct {
	Prints int64   `json:"prints" doc:"How many prints finished in the range, on the printers the caller may observe."`
	Grams  float64 `json:"grams"  doc:"The grams of filament those prints took."`
	//nolint:lll // the huma tag is one field's whole contract and does not wrap.
	Devices []DeviceWeight `json:"devices" doc:"One row per printer that finished a print in the range, heaviest first."`
	//nolint:lll // the huma tag is one field's whole contract and does not wrap.
	Categories []CategoryWeight `json:"categories" doc:"One row per pair of project type and filament owner, heaviest first."`
}

type jobWeightsInput struct {
	//nolint:lll // the huma tag is one field's whole contract and does not wrap.
	From time.Time `query:"from" doc:"Only prints that ended at or after this instant, as RFC 3339. Omitted is no lower bound." example:"2026-09-01T00:00:00Z"`
	//nolint:lll // the huma tag is one field's whole contract and does not wrap.
	To time.Time `query:"to" doc:"Only prints that ended at or before this instant, as RFC 3339. Omitted is no upper bound." example:"2026-10-01T00:00:00Z"`
}

type jobWeightsOutput struct {
	Body JobWeights
}

func registerJobWeights(api huma.API, fleet DeviceFleet) {
	register(api, huma.Operation{
		OperationID: "get-job-weights",
		Method:      http.MethodGet,
		Path:        jobWeightsPath,
		Summary:     "The filament the fleet printed",
		Description: "The grams of filament the finished prints took, in all, by printer and by project " +
			"type and filament owner. A print counts by the weight given when it was started, and a " +
			"print that failed or was cancelled is left out, because that weight is not what it used." +
			paragraphBreak +
			"`from` and `to` bound when the prints ended. A `from` after a `to` is refused." + paragraphBreak +
			"It takes observe on each device, resolved inside the query, so a printer the caller " +
			"reaches nothing on adds nothing to any sum.",
		Tags:   []string{"devices"},
		Errors: []int{http.StatusBadRequest},
	}, func(ctx context.Context, in *jobWeightsInput) (*jobWeightsOutput, error) {
		if err := validJobRange(in.From, in.To); err != nil {
			return nil, err
		}

		sums, err := fleet.JobWeights(ctx, principalFrom(ctx), JobWeightQuery{From: in.From, To: in.To})
		if err != nil {
			return nil, err
		}

		return &jobWeightsOutput{Body: sums}, nil
	})
}
