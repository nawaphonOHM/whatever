// This is the text that must appear at the top of source files.

package mongodb_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/mongo"

	"github.com/nawaphonOHM/whatever/v3/pkg/testing/mongodb"
)

type (
	// The mockTB records failures and cleanup callbacks without stopping the test.
	mockTB struct {
		testing.TB
		fatalfMsg    string
		cleanups     []func()
		fatalfCalled bool
	}
)

// Fatalf records the formatted failure without terminating execution.
func (m *mockTB) Fatalf(format string, args ...any) {
	m.fatalfCalled = true
	m.fatalfMsg = fmt.Sprintf(format, args...)
}

// Cleanup records a callback for the test to execute explicitly.
func (m *mockTB) Cleanup(f func()) {
	m.cleanups = append(m.cleanups, f)
}

// Helper implements the helper marker required by [testing.TB].
func (*mockTB) Helper() {}

// Logf discards log messages from the fixture.
func (*mockTB) Logf(string, ...any) {}

func TestNewTestClient_NilTB(t *testing.T) {
	assert.PanicsWithError(t, mongodb.ErrNilTestingTB.Error(), func() {
		mongodb.NewTestClient(nil)
	})
	assert.PanicsWithError(t, mongodb.ErrNilTestingTB.Error(), func() {
		mongodb.NewTestClientURI(nil, "mongodb://localhost:27017")
	})
}

func TestNewTestClient_SuccessAndCleanup(t *testing.T) {
	setMockConnectionSuccess(t)

	mock := &mockTB{TB: t}
	client := mongodb.NewTestClient(mock, mongodb.WithDatabase("test_db"))
	require.NotNil(t, client)
	assert.False(t, mock.fatalfCalled)
	require.Len(t, mock.cleanups, 1)

	mock.cleanups[0]()
}

func TestNewTestClientURI_SuccessAndCleanup(t *testing.T) {
	setMockConnectionSuccess(t)

	mock := &mockTB{TB: t}
	client := mongodb.NewTestClientURI(mock, "mongodb://localhost:27017/uri_db")
	require.NotNil(t, client)
	assert.False(t, mock.fatalfCalled)
	require.Len(t, mock.cleanups, 1)

	mock.cleanups[0]()
}

func TestNewTestClient_Failure(t *testing.T) {
	mock := &mockTB{TB: t}
	client := mongodb.NewTestClient(mock, mongodb.WithPort(-1))
	assert.Nil(t, client)
	assert.True(t, mock.fatalfCalled)
	assert.Contains(t, mock.fatalfMsg, "failed to connect to mongodb")
}

func TestNewTestClientURI_Failure(t *testing.T) {
	mock := &mockTB{TB: t}
	client := mongodb.NewTestClientURI(mock, "")
	assert.Nil(t, client)
	assert.True(t, mock.fatalfCalled)
	assert.Contains(t, mock.fatalfMsg, "failed to connect to mongodb uri")
}

func TestSetMockProbe_NewTestClient_Failure(t *testing.T) {
	t.Cleanup(mongodb.SetMockPing(func(context.Context, *mongo.Client) error {
		return nil
	}))

	probeErr := errors.New("probe failure during NewTestClient")
	restore := mongodb.SetMockProbe(func(context.Context, *mongodb.Client, string) error {
		return probeErr
	})

	defer restore()

	mock := &mockTB{TB: t}
	client := mongodb.NewTestClient(mock, mongodb.WithDatabase("probe_fail_db"))
	assert.Nil(t, client)
	assert.True(t, mock.fatalfCalled)
	assert.Contains(t, mock.fatalfMsg, "probe failure during NewTestClient")
}

// setMockConnectionSuccess installs successful ping and probe mocks for the test.
func setMockConnectionSuccess(t *testing.T) {
	t.Helper()
	t.Cleanup(mongodb.SetMockPing(func(context.Context, *mongo.Client) error {
		return nil
	}))
	t.Cleanup(mongodb.SetMockProbe(func(context.Context, *mongodb.Client, string) error {
		return nil
	}))
}
