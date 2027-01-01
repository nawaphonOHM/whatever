/* This is the text that must appear at the top of source files. */

package central

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorker_CloseLifecycle(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		var nilWorker *Worker

		require.NoError(t, nilWorker.Close())
		require.NoError(t, nilWorker.Stop())
	})

	t.Run("synchronous", func(t *testing.T) {
		syncWorker := New(nil, 0, nil)
		require.NoError(t, syncWorker.Close())
		require.NoError(t, syncWorker.Stop())
	})

	t.Run("unstarted", func(t *testing.T) {
		unstartedWorker := New(nil, 1, nil)
		require.NoError(t, unstartedWorker.Close())
		unstartedWorker.Start()
		assert.False(t, unstartedWorker.isRunning())
		require.NoError(t, unstartedWorker.Stop())
	})
}

func TestWorker_CloseDrainsPendingEvents(t *testing.T) {
	buf := &bytes.Buffer{}
	worker := New(newJSONLogger(buf), testBufferSize, nil)
	worker.Start()
	assert.True(t, worker.Enqueue(&LogEvent{Message: "pending event", Level: slog.LevelInfo}))

	require.NoError(t, worker.Close())
	assert.Contains(t, buf.String(), "pending event")
	assert.False(t, worker.isRunning())
	require.NoError(t, worker.Stop())
}
