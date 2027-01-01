// This is the text that must appear at the top of source files.

package mongodb

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	// The testCustomPort is a nondefault MongoDB port.
	testCustomPort = 27018
)

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()
	require.NotNil(t, opts)
	assert.Equal(t, DefaultHost, opts.Host)
	assert.Equal(t, DefaultPort, opts.Port)
	assert.Equal(t, DefaultProtocol, opts.Protocol)
	assert.Equal(t, DefaultUUIDRepresentation, opts.UUIDRepresentation)
	assert.Equal(t, DefaultConnectTimeout, opts.ConnectTimeout)
	assert.False(t, opts.EnableTLS)
	assert.False(t, opts.DirectConnection)
}

func TestNewOptions_NilSafe(t *testing.T) {
	opts := NewOptions(nil, nil)
	require.NotNil(t, opts)
	assert.Equal(t, DefaultHost, opts.Host)
	assert.Equal(t, DefaultPort, opts.Port)
	assert.Equal(t, DefaultConnectTimeout, opts.ConnectTimeout)
}

func TestWithOptions_Endpoints(t *testing.T) {
	opts := NewOptions(
		WithHost("mongo.test.local"),
		WithPort(testCustomPort),
		WithProtocol("mongodb+srv"),
		WithDatabase("integration_test"),
	)
	assert.Equal(t, "mongo.test.local", opts.Host)
	assert.Equal(t, testCustomPort, opts.Port)
	assert.Equal(t, "mongodb+srv", opts.Protocol)
	assert.Equal(t, "integration_test", opts.Database)
}

func TestWithOptions_AuthAndApp(t *testing.T) {
	opts := NewOptions(
		WithUsername("testuser"),
		WithPassword("testpass"),
		WithAuthSource("admin"),
		WithAppName("test-suite"),
		WithURI("mongodb://localhost:27017/test"),
	)
	assert.Equal(t, "testuser", opts.Username)
	assert.Equal(t, "testpass", opts.Password)
	assert.Equal(t, "admin", opts.AuthSource)
	assert.Equal(t, "test-suite", opts.AppName)
	assert.Equal(t, "mongodb://localhost:27017/test", opts.URI)
}

func TestErrors(t *testing.T) {
	tests := []struct {
		err  error
		name string
	}{
		{ErrNilClient, "nil client"},
		{ErrNilConfig, "nil config"},
		{ErrEmptyURI, "empty URI"},
		{ErrInvalidPort, "invalid port"},
		{ErrNilTestingTB, "nil testing TB"},
	}
	for i := range tests {
		tt := &tests[i]
		t.Run(tt.name, func(t *testing.T) {
			require.Error(t, tt.err)
		})
	}
}
