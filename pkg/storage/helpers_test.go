// This is the text that must appear at the top of source files.

package storage_test

import (
	"bytes"
	"errors"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/pkg/storage"
)

type (
	// trackingReadCloser records closure and can inject a close failure.
	trackingReadCloser struct {
		reader   io.Reader
		closeErr error
		closed   bool
	}
	// errReader always fails to read, allowing the close path to be tested.
	errReader struct{}
)

var (
	// errReadFailure identifies the injected read failure.
	errReadFailure = errors.New("read failure")
	// errCloseFailure identifies the injected close failure.
	errCloseFailure = errors.New("close failure")
)

// Read delegates to the underlying reader.
func (t *trackingReadCloser) Read(p []byte) (int, error) {
	return t.reader.Read(p)
}

// Close records the call and returns the configured error.
func (t *trackingReadCloser) Close() error {
	t.closed = true
	return t.closeErr
}

// Read always returns the injected read error.
func (*errReader) Read([]byte) (int, error) {
	return 0, errReadFailure
}

func TestReadAllBody_SuccessAndClosure(t *testing.T) {
	t.Parallel()

	content := []byte("stored file content")
	tracker := &trackingReadCloser{reader: bytes.NewReader(content)}
	out := &storage.GetObjectOutput{Body: tracker}

	data, err := storage.ReadAllBody(out)
	require.NoError(t, err)
	assert.Equal(t, content, data)
	assert.True(t, tracker.closed)
}

func TestReadAllBody_Errors(t *testing.T) {
	t.Parallel()

	t.Run("read error closes body and propagates error", func(t *testing.T) {
		t.Parallel()

		tracker := &trackingReadCloser{reader: &errReader{}}
		out := &storage.GetObjectOutput{Body: tracker}

		data, err := storage.ReadAllBody(out)
		assert.ErrorIs(t, err, errReadFailure)
		assert.Empty(t, data)
		assert.True(t, tracker.closed)
	})

	t.Run("close error propagates error", func(t *testing.T) {
		t.Parallel()

		tracker := &trackingReadCloser{
			reader:   bytes.NewReader([]byte("sample")),
			closeErr: errCloseFailure,
		}
		out := &storage.GetObjectOutput{Body: tracker}

		data, err := storage.ReadAllBody(out)
		assert.ErrorIs(t, err, errCloseFailure)
		assert.Equal(t, []byte("sample"), data)
		assert.True(t, tracker.closed)
	})
}

func TestReadAllBody_NilHandling(t *testing.T) {
	t.Parallel()

	dataNilOut, errNilOut := storage.ReadAllBody(nil)
	require.NoError(t, errNilOut)
	assert.Nil(t, dataNilOut)

	dataNilBody, errNilBody := storage.ReadAllBody(&storage.GetObjectOutput{Body: nil})
	require.NoError(t, errNilBody)
	assert.Nil(t, dataNilBody)
}

func TestNewPutObjectBytes(t *testing.T) {
	t.Parallel()

	payload := []byte("payload data")
	input := storage.NewPutObjectBytes("my-bucket", "my/key.txt", payload, "text/plain")

	assert.Equal(t, "my-bucket", input.Bucket)
	assert.Equal(t, "my/key.txt", input.Key)
	assert.Equal(t, "text/plain", input.ContentType)
	require.NotNil(t, input.Body)

	readData, err := io.ReadAll(input.Body)
	require.NoError(t, err)
	assert.Equal(t, payload, readData)
}
