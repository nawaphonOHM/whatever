// This is the text that must appear at the top of source files.

package azurite

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestContainerServiceURLs checks all three mapped emulator endpoints.
func TestContainerServiceURLs(t *testing.T) {
	ctx := t.Context()
	container, _ := newTestContainer(true)
	tests := []struct {
		name     string
		endpoint func(context.Context) (string, error)
		want     string
	}{
		{name: "blob", endpoint: container.BlobServiceURL, want: "http://127.0.0.1:49100"},
		{name: "queue", endpoint: container.QueueServiceURL, want: "http://127.0.0.1:49101"},
		{name: "table", endpoint: container.TableServiceURL, want: "http://127.0.0.1:49102"},
	}

	for i := range tests {
		test := &tests[i]
		t.Run(test.name, func(t *testing.T) {
			got, err := test.endpoint(ctx)
			require.NoError(t, err)
			assert.Equal(t, test.want, got)
		})
	}
}

// TestContainerServiceURLs_NilAndUnavailable checks errors for unusable containers.
func TestContainerServiceURLs_NilAndUnavailable(t *testing.T) {
	ctx := t.Context()

	var nilContainer *Container

	_, err := nilContainer.BlobServiceURL(ctx)
	require.ErrorIs(t, err, ErrNilContainer)

	c, _ := newTestContainer(false)

	_, err = c.BlobServiceURL(ctx)
	require.ErrorIs(t, err, ErrContainerUnavailable)

	// Raw access on a nil receiver is safe as well.
	assert.Nil(t, (*Container)(nil).RawContainer())
}

// TestContainerTerminate checks that termination makes service endpoints unavailable.
func TestContainerTerminate(t *testing.T) {
	c, raw := newTestContainer(true)
	require.NoError(t, c.Terminate(t.Context()))
	assert.True(t, raw.terminateInvoked)

	_, err := c.BlobServiceURL(t.Context())
	require.ErrorIs(t, err, ErrContainerUnavailable)
}

// TestContainerTerminate_ErrorKeepsContainerAvailable checks failed termination state.
func TestContainerTerminate_ErrorKeepsContainerAvailable(t *testing.T) {
	terminateErr := errTerminate
	container, raw := newTestContainer(true)

	raw.terminateErr = terminateErr

	err := container.Terminate(t.Context())
	require.ErrorIs(t, err, terminateErr)

	_, err = container.BlobServiceURL(t.Context())
	require.NoError(t, err)
}
