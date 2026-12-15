package devicestore

// The filament the fleet printed, summed by device and by what the person who
// started each print said about it. The permission is resolved inside the
// statement, for the reason printerjobhistory.go gives.

import (
	"context"
	"time"

	"github.com/prusa3d/prusa-connect/internal/authz"
)

// selectJobWeightsSQL sums the finished prints that ended inside the range.
// A print that failed or was cancelled is left out, because its file's weight
// is not what it used.
const selectJobWeightsSQL = `SELECT j.device_id, j.project_type, j.filament_owner,
		COUNT(*), COALESCE(SUM(j.filament_g), 0)
	FROM printer_job j
	JOIN device_access a ON a.device_id = j.device_id
	WHERE a.subject_type = ? AND a.subject_id = ? AND (a.actions & ?) <> 0
		AND j.ended IS NOT NULL AND j.outcome = 'finished'
		AND j.ended >= ? AND j.ended <= ?
	GROUP BY j.device_id, j.project_type, j.filament_owner`

// JobWeight is the finished prints of one device under one label, and the
// grams of filament they took. A print started with no weight counts as a
// print and adds no grams.
type JobWeight struct {
	DeviceID      string
	ProjectType   string
	FilamentOwner string
	Prints        int64
	Grams         float64
}

// JobWeights sums the finished prints that ended between from and to on every
// device the subject may observe. The zero value of either bound is no bound.
func (s *Store) JobWeights(
	ctx context.Context, subject authz.Subject, from, to time.Time,
) ([]JobWeight, error) {
	subjectType, subjectID, mask, err := authz.DeviceAccessKey(ctx, subject, authz.ActionObserve)
	if err != nil {
		return nil, err
	}

	upper := to.UTC()
	if to.IsZero() {
		upper = endOfTime
	}

	rows, err := s.db.QueryContext(ctx, s.q(selectJobWeightsSQL),
		subjectType, subjectID, mask, from.UTC(), upper)
	if err != nil {
		return nil, failure("sum the printed filament", err)
	}

	defer func() { _ = rows.Close() }() // the scan error below is the one worth reporting

	var out []JobWeight

	for rows.Next() {
		var weight JobWeight

		if err = rows.Scan(&weight.DeviceID, &weight.ProjectType, &weight.FilamentOwner,
			&weight.Prints, &weight.Grams); err != nil {
			return nil, failure("scan the printed filament", err)
		}

		out = append(out, weight)
	}

	if err = rows.Err(); err != nil {
		return nil, failure("sum the printed filament", err)
	}

	return out, nil
}
