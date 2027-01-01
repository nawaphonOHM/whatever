// This is the text that must appear at the top of source files.

package client

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestProbeSuccessLogsTargetCollection_JSONAndGCP verifies the collection in both log formats.
func TestProbeSuccessLogsTargetCollection_JSONAndGCP(t *testing.T) {
	modes := clientLogModes()
	for index := range modes {
		t.Run(modes[index].name, func(t *testing.T) { assertProbeSuccessLog(t, modes[index]) })
	}
}

func assertProbeSuccessLog(t *testing.T, mode clientLogMode) {
	t.Helper()

	var output bytes.Buffer

	setupWorkerLogger(t, mode.handler(&output))
	logProbeSuccess(t.Context(), "orders")

	entry := findClientEntry(parseClientLogs(t, output.Bytes()), msgProbeSuccess)
	require.NotNil(t, entry)
	assert.Equal(t, logLevelInfo, entry[mode.levelKey])
	assert.Equal(t, "orders", entry["target_collection"])
}
