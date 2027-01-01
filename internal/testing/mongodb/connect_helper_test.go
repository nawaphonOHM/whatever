// This is the text that must appear at the top of source files.

package mongodb

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
	assert.PanicsWithError(t, ErrNilTestingTB.Error(), func() {
		NewTestClient(nil)
	})
	assert.PanicsWithError(t, ErrNilTestingTB.Error(), func() {
		NewTestClientURI(nil, "mongodb://localhost:27017")
	})
}

func TestNewTestClient_SuccessAndCleanup(t *testing.T) {
	setMockPingSuccess(t, nil)

	mock := &mockTB{TB: t}
	client := NewTestClient(mock, WithDatabase("test_db"))
	require.NotNil(t, client)
	assert.False(t, mock.fatalfCalled)
	require.Len(t, mock.cleanups, 1)

	mock.cleanups[0]()
}

func TestNewTestClient_Failure(t *testing.T) {
	mock := &mockTB{TB: t}
	client := NewTestClient(mock, WithPort(-1))
	assert.Nil(t, client)
	assert.True(t, mock.fatalfCalled)
	assert.Contains(t, mock.fatalfMsg, "failed to connect to mongodb")
}

func TestNewTestClientURI_Failure(t *testing.T) {
	mock := &mockTB{TB: t}
	client := NewTestClientURI(mock, "")
	assert.Nil(t, client)
	assert.True(t, mock.fatalfCalled)
	assert.Contains(t, mock.fatalfMsg, "failed to connect to mongodb uri")
}

func TestConnectURI_EmptyURI(t *testing.T) {
	ctx := context.Background()
	client, err := ConnectURI(ctx, "")
	require.ErrorIs(t, err, ErrEmptyURI)
	assert.Nil(t, client)

	client, err = ConnectURI(ctx, "   ")
	require.ErrorIs(t, err, ErrEmptyURI)
	assert.Nil(t, client)
}

func TestConnectURI_ExtractDatabase(t *testing.T) {
	setMockPingSuccess(t, nil)

	ctx := context.Background()
	client, err := ConnectURI(ctx, "mongodb://localhost:27017/extracted_db")
	require.NoError(t, err)
	require.NotNil(t, client)
	assert.Equal(t, "extracted_db", client.Database().Name())
}

func TestConnectURI_OverrideDatabase(t *testing.T) {
	setMockPingSuccess(t, nil)

	ctx := context.Background()
	client, err := ConnectURI(
		ctx,
		"mongodb://localhost:27017/extracted_db",
		WithDatabase("overridden_db"),
	)
	require.NoError(t, err)
	require.NotNil(t, client)
	assert.Equal(t, "overridden_db", client.Database().Name())
}
