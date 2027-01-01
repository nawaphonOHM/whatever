// This is the text that must appear at the top of source files.

package client_test

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// mockLargeSeeker reports a simulated size while reading from a smaller stream.
	mockLargeSeeker struct {
		reader io.Reader
		size   int64
		pos    int64
	}
)

const (
	// largeSeekerSize forces multipart routing without allocating the full body.
	largeSeekerSize = 6 * 1024 * 1024 * 1024
	// oversizedSeekerSize exceeds the multipart part limit.
	oversizedSeekerSize = 100 * 1024 * 1024 * 1024
	// fakeSeekerBytes is the small backing stream for the oversized fixture.
	fakeSeekerBytes = 100
)

// Read advances the simulated position by the number of bytes read.
func (s *mockLargeSeeker) Read(p []byte) (int, error) {
	n, err := s.reader.Read(p)

	s.pos += int64(n)
	return n, err
}

// Seek updates the simulated position without seeking the backing stream.
func (s *mockLargeSeeker) Seek(offset int64, whence int) (int64, error) {
	s.pos = resolveSeekOffset(s, offset, whence)
	return s.pos, nil
}

func TestPutObject_LargeSeekableRoutesToMultipart(t *testing.T) {
	t.Parallel()

	rec := &recorder{respond: multipartResponder("0")}
	c := connectRecorded(t, endpointConfig(testHTTPEndpoint), rec)
	largeBody := &mockLargeSeeker{
		reader: &zeroReader{left: partSize + 1},
		size:   largeSeekerSize,
	}
	out, err := c.PutObject(t.Context(), contracts.PutObjectInput{
		Key: testObjectKey, Body: largeBody,
	})
	assert.Equal(t, `"final-etag"`, out.ETag)
	assertLargeSeekableResult(t, rec, largeBody, err)
}

func TestPutObject_OversizedSeekablePreflightGuard(t *testing.T) {
	t.Parallel()

	rec := &recorder{respond: multipartResponder("0")}
	c := connectRecorded(t, endpointConfig(testHTTPEndpoint), rec)
	oversizedBody := &mockLargeSeeker{
		reader: &zeroReader{left: fakeSeekerBytes},
		size:   oversizedSeekerSize,
	}
	_, err := c.PutObject(t.Context(), contracts.PutObjectInput{
		Key: testObjectKey, Body: oversizedBody,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "exceeds the maximum number of multipart parts")
	assert.Empty(t, rec.all())
}

// resolveSeekOffset calculates the simulated absolute position for a seek.
func resolveSeekOffset(s *mockLargeSeeker, offset int64, whence int) int64 {
	if whence == io.SeekStart {
		return offset
	}

	if whence == io.SeekEnd {
		return s.size + offset
	}

	return s.pos + offset
}

// assertLargeSeekableResult checks that a successful upload used multipart requests.
func assertLargeSeekableResult(t *testing.T, rec *recorder, body *mockLargeSeeker, err error) {
	t.Helper()
	require.NoError(t, err)

	reqs := rec.all()
	require.Len(t, reqs, multipartRequestCount)
	assert.True(t, reqs[0].Query.Has("uploads"))
	assert.Positive(t, body.pos)
}
