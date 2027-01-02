package client_test

import (
	"errors"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

const (
	largeSeekerSize     = 6 * 1024 * 1024 * 1024
	oversizedSeekerSize = 100 * 1024 * 1024 * 1024
	fakeSeekerBytes     = 100
)

type mockLargeSeeker struct {
	reader    io.Reader
	size      int64
	pos       int64
	seekCalls int
}

func (s *mockLargeSeeker) Read(p []byte) (int, error) {
	n, err := s.reader.Read(p)
	s.pos += int64(n)
	return n, err
}

func resolveSeekOffset(s *mockLargeSeeker, offset int64, whence int) int64 {
	if whence == io.SeekStart {
		return offset
	}
	if whence == io.SeekEnd {
		return s.size + offset
	}
	return s.pos + offset
}

func (s *mockLargeSeeker) Seek(offset int64, whence int) (int64, error) {
	s.seekCalls++
	s.pos = resolveSeekOffset(s, offset, whence)
	return s.pos, nil
}

func TestPutObject_LargeSeekableRoutesToMultipart(t *testing.T) {
	t.Parallel()

	requestErr := errors.New("mock multipart initiation")
	rec := &recorder{respondErr: func(recordedRequest) error { return requestErr }}
	c := connectRecorded(t, endpointConfig(testHTTPEndpoint), rec)
	largeBody := &mockLargeSeeker{
		reader: &zeroReader{left: partSize + 1},
		size:   largeSeekerSize,
	}
	_, err := c.PutObject(t.Context(), contracts.PutObjectInput{
		Key: testObjectKey, Body: largeBody,
	})
	require.Error(t, err)
	requests := rec.all()
	require.Len(t, requests, 1)
	assert.True(t, requests[0].Query.Has("uploads"))
	assert.Positive(t, largeBody.seekCalls)
}

func TestPutObject_OversizedSeekablePreflightGuard(t *testing.T) {
	t.Parallel()

	requestErr := errors.New("mock request should not be reached")
	rec := &recorder{respondErr: func(recordedRequest) error { return requestErr }}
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
