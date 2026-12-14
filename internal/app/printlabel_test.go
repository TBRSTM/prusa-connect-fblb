package app

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/prusa3d/prusa-connect/internal/platform/devicestore"
	"github.com/prusa3d/prusa-connect/internal/transport/http/httpapi"
)

// The label a print was started with lands on the row that opens the print
// and on no other row, and it names one print only.
func TestALabelLandsOnTheRowThatOpensThePrint(t *testing.T) {
	t.Parallel()

	d := &devices{}
	label := printLabel{
		startedBy: "user:ada",
	}
	d.printLabels.note("p-alpha", label)
	d.printLabels.note("p-beta", label)

	rows := []devicestore.PrinterJob{
		{JobID: "a", DeviceID: "p-alpha"},
		{JobID: "b", DeviceID: "p-beta"},
	}
	owed := []jobFrames{{started: true}, {started: false}}

	claimed := d.claimPrintLabels(rows, owed)

	require.Equal(t, map[string]printLabel{"p-alpha": label}, claimed)
	require.Equal(t, "user:ada", rows[0].StartedBy)
	require.Empty(t, rows[1].StartedBy, "a row that opens no print took a label")

	_, held := d.printLabels.take("p-alpha")
	require.False(t, held, "a claimed label would name the next print too")

	_, held = d.printLabels.take("p-beta")
	require.True(t, held, "a label was dropped before its print opened")
}

// Only the person's own print starts carry a label. A start the machine
// refused drops it, so it cannot land on a print made at the machine.
func TestARefusedStartDropsItsLabel(t *testing.T) {
	t.Parallel()

	rig := newStickRig(t)
	rig.session.refusing("INVALID_STATE")

	held := httpapi.DevicePrint{Path: "usb/part.gcode"}

	result, err := rig.plane.Print(t.Context(), rig.owner, rig.id, held)
	require.NoError(t, err)
	require.False(t, result.Command.OK)

	_, kept := rig.plane.printLabels.take(rig.id)
	require.False(t, kept)
}
