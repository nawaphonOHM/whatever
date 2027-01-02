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
	connectionFailureTestError = "mongodb connection failed"
)

var (
	// ErrConnectionFailure is the error returned by the test connection attempt.
	errConnectionFailure = errors.New(connectionFailureTestError)
)

// TestHandleConnectionErrorLogsErrorOnlyAsAttribute verifies the error is a structured log field.
func TestHandleConnectionErrorLogsErrorOnlyAsAttribute(t *testing.T) {
	var output bytes.Buffer

	worker := central.DefaultWorker()
	previousExit := SetExitFunc(func(int) {})

	worker.SetLogger(slog.New(slog.NewJSONHandler(&output, nil)))
	t.Cleanup(func() {
		worker.ResetLogger()
		SetExitFunc(previousExit)
	})

	require.ErrorIs(t, handleConnectionError(t.Context(), errConnectionFailure), errConnectionFailure)
	assertMongoConnectionFailureRecord(t, output.Bytes())
}

func assertMongoConnectionFailureRecord(t *testing.T, output []byte) {
	t.Helper()

	var record map[string]any

	require.NoError(t, json.Unmarshal(output, &record))

	message := "failed to connect to mongodb; exiting abnormally"
	loggedMessage, ok := record["msg"].(string)
	require.True(t, ok)
	assert.Equal(t, message, loggedMessage)
	assert.NotContains(t, loggedMessage, connectionFailureTestError)
	assert.Equal(t, connectionFailureTestError, record["error"])
}
