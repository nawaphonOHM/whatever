package client

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	testErrMsgNonTLS = "connection refused by peer"
	testErrMsgTLS    = "server requires TLS connection"
	testErrMsgSSL    = "SSL handshake failed"
	testErrMsgClosed = "connection closed"
)

var (
	// ErrTestIOTimeout represents a generic I/O timeout.
	errTestIOTimeout = errors.New("i/o timeout")
	// ErrTestSSL represents an SSL handshake error.
	errTestSSL = errors.New(testErrMsgSSL)
	// ErrTestConnectionClosed represents a closed connection error.
	errTestConnectionClosed = errors.New(testErrMsgClosed)
	// ErrTestFirstRecord represents a TLS handshake record error.
	errTestFirstRecord = errors.New("tls: first record does not look like a tls handshake")
	// ErrTestCommandRequiresSSL represents a command SSL requirement error.
	errTestCommandRequiresSSL = errors.New("command requires ssl")
	// ErrTestRequiresTLS represents a TLS requirement error.
	errTestRequiresTLS = errors.New("requires tls")
	// ErrTestSSLRequired represents an SSL requirement error.
	errTestSSLRequired = errors.New("ssl required")
	// ErrTestConnectionReset represents a reset connection error.
	errTestConnectionReset = errors.New("connection reset by peer")
	// ErrTestIncompleteRead represents an incomplete read error.
	errTestIncompleteRead = errors.New("incomplete read of full message")
	// ErrTestBrokenPipe represents a broken pipe error.
	errTestBrokenPipe = errors.New("broken pipe")
	// ErrTestServerSelection represents a server selection error.
	errTestServerSelection = errors.New("server selection error")
	// ErrTestReadReset represents a read error caused by a connection reset.
	errTestReadReset = errors.New("read: connection reset by peer")
	// ErrTestReadIncomplete represents an incomplete TCP read error.
	errTestReadIncomplete = errors.New("incomplete read of full message: read tcp: connection reset by peer")
	// ErrTestServerSelectionTimeout represents a server selection timeout.
	errTestServerSelectionTimeout = errors.New("server selection error: context deadline exceeded")
	// ErrTestWriteBrokenPipe represents a broken pipe during a write.
	errTestWriteBrokenPipe = errors.New("write: broken pipe")
	// ErrTestConnectionFailure represents a test connection failure.
	errTestConnectionFailure = errors.New("test connection error")
	// ErrTestExit represents an error passed to the exit hook test.
	errTestExit = errors.New("test exit err")
)

// Test_isTLSError tests TLS requirement error pattern matching.
func Test_isTLSError(t *testing.T) {
	assert.False(t, isTLSError(nil))
	assert.False(t, isTLSError(errTestNonTLS))
	assert.False(t, isTLSError(errTestIOTimeout))
	assert.True(t, isTLSError(errTestTLS))
	assert.True(t, isTLSError(errTestSSL))
	assert.True(t, isTLSError(errTestConnectionClosed))
	assert.True(t, isTLSError(errTestFirstRecord))
	assert.True(t, isTLSError(errTestCommandRequiresSSL))
	assert.True(t, isTLSError(errTestRequiresTLS))
	assert.True(t, isTLSError(errTestSSLRequired))
}

// Test_isTLSError_NetworkAndResetPatterns tests network reset patterns that indicate TLS requirements.
func Test_isTLSError_NetworkAndResetPatterns(t *testing.T) {
	assert.True(t, isTLSError(errTestConnectionReset))
	assert.True(t, isTLSError(errTestIncompleteRead))
	assert.True(t, isTLSError(errTestBrokenPipe))
	assert.True(t, isTLSError(errTestServerSelection))
	assert.True(t, isTLSError(errTestReadReset))
	assert.True(t, isTLSError(errTestReadIncomplete))
	assert.True(t, isTLSError(errTestServerSelectionTimeout))
	assert.True(t, isTLSError(errTestWriteBrokenPipe))
}

// Test_handleConnectionError tests connection error logging and exit hook execution.
func Test_handleConnectionError(t *testing.T) {
	assert.Nil(t, handleConnectionError(t.Context(), nil))

	var exitCode int

	restore := SetExitFunc(func(code int) {
		exitCode = code
	})

	defer func() { SetExitFunc(restore) }()

	returnedErr := handleConnectionError(t.Context(), errTestConnectionFailure)
	assert.Equal(t, errTestConnectionFailure, returnedErr)
	assert.Equal(t, 1, exitCode)
}

// Test_SetExitFunc tests swapping the package-level exitFunc.
func Test_SetExitFunc(t *testing.T) {
	var customCalled bool

	customFunc := func(int) {
		customCalled = true
	}

	prev := SetExitFunc(customFunc)
	defer func() { SetExitFunc(prev) }()

	err := handleConnectionError(t.Context(), errTestExit)
	assert.Error(t, err)
	assert.True(t, customCalled)
}
