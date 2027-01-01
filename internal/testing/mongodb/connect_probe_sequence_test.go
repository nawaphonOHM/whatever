// This is the text that must appear at the top of source files.

package mongodb

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/client"
)

const (
	// The errProbePrefix identifies the outer connection probe failure.
	errProbePrefix = "failed to probe mongodb"
	// The errStep2Substr identifies the first collection-listing failure.
	errStep2Substr = "failed to list collections without maxTimeMS"
	// The errStep3Substr identifies the collection-listing command failure.
	errStep3Substr = "failed to list collections with maxTimeMS"
	// The errStep4Substr identifies the document probe failure.
	errStep4Substr = "failed to probe document in collection"
)

func TestConnect_ProbeSequence_Step2_Failure(t *testing.T) {
	cleanup := setupMockProbeSequence(errors.New(errStep2Substr + ": deadline"))
	defer cleanup()

	tc, err := Connect(context.Background())
	assert.Nil(t, tc)
	assertProbeError(t, err, errStep2Substr)
}

func TestConnect_ProbeSequence_Step3_Failure(t *testing.T) {
	cleanup := setupMockProbeSequence(errors.New(errStep3Substr + ": server error"))
	defer cleanup()

	tc, err := Connect(context.Background())
	assert.Nil(t, tc)
	assertProbeError(t, err, errStep3Substr)
}

func TestConnect_ProbeSequence_Step4_Failure(t *testing.T) {
	cleanup := setupMockProbeSequence(errors.New(errStep4Substr + " \"users\": err"))
	defer cleanup()

	tc, err := Connect(context.Background())
	assert.Nil(t, tc)
	assertProbeError(t, err, errStep4Substr)
}

func TestConnect_ProbeSequence_Success(t *testing.T) {
	cleanup := setupMockProbeSequence(nil)
	defer cleanup()

	tc, err := Connect(context.Background())
	require.NoError(t, err)
	require.NotNil(t, tc)
	assert.NoError(t, tc.Close())
}

func TestConnectURI_ProbeSequence_Failure(t *testing.T) {
	cleanup := setupMockProbeSequence(errors.New(errStep2Substr + ": context canceled"))
	defer cleanup()

	tc, err := ConnectURI(context.Background(), "mongodb://127.0.0.1:27017/testdb")
	assert.Nil(t, tc)
	assertProbeError(t, err, errStep2Substr)
}

// setupMockProbeSequence installs ping and probe mocks and returns their restoration function.
func setupMockProbeSequence(expectedErr error) func() {
	prevPing := SetMockPing(func(context.Context, *mongo.Client) error {
		return nil
	})
	prevProbe := SetMockProbe(func(context.Context, *client.Client, string) error {
		return expectedErr
	})

	return func() {
		prevProbe()
		prevPing()
	}
}

// assertProbeError checks the wrapper and underlying probe failure messages.
func assertProbeError(t *testing.T, err error, substr string) {
	t.Helper()
	require.Error(t, err)
	assert.Contains(t, err.Error(), errProbePrefix)
	assert.Contains(t, err.Error(), substr)
}
