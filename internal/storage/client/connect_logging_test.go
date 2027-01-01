// This is the text that must appear at the top of source files.

package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
)

const (
	// storageConnectionFailureTestError is the error text expected in the structured record.
	storageConnectionFailureTestError = "storage connection failed"
)

var (
	// errStorageConnectionFailureTest allows the test to check error identity.
	errStorageConnectionFailureTest = errors.New(storageConnectionFailureTestError)
)

func TestHandleConnectionErrorLogsErrorOnlyAsAttribute(t *testing.T) {
	var output bytes.Buffer

	worker := central.DefaultWorker()
	previousExit := SetExitFunc(func(int) {})

	worker.SetLogger(slog.New(slog.NewJSONHandler(&output, nil)))
	t.Cleanup(func() {
		worker.ResetLogger()
		SetExitFunc(previousExit)
	})

	require.ErrorIs(
		t, handleConnectionError(t.Context(), errStorageConnectionFailureTest), errStorageConnectionFailureTest,
	)
	assertStorageConnectionFailureRecord(t, output.Bytes())
}

// assertStorageConnectionFailureRecord checks that the error is a separate log attribute.
func assertStorageConnectionFailureRecord(t *testing.T, output []byte) {
	t.Helper()

	var record map[string]any

	require.NoError(t, json.Unmarshal(output, &record))

	message := "failed to connect to storage; exiting abnormally"
	loggedMessage, ok := record["msg"].(string)
	require.True(t, ok)
	assert.Equal(t, message, loggedMessage)
	assert.NotContains(t, loggedMessage, storageConnectionFailureTestError)
	assert.Equal(t, storageConnectionFailureTestError, record["error"])
}
