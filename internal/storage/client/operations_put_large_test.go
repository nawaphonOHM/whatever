// This is the text that must appear at the top of source files.

package client_test

import (
	"errors"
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

// errInvalidSeek marks a rejected simulated seek operation.
var (
	errInvalidSeek = errors.New("invalid seek")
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
	position, valid := resolveSeekOffset(s, offset, whence)
	if !valid {
		return s.pos, errInvalidSeek
	}

	s.pos = position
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

func TestMockLargeSeekerSeek(t *testing.T) {
	t.Parallel()

	const (
		initialSeekPosition  int64 = 5
		startSeekOffset      int64 = 10
		currentSeekOffset    int64 = 3
		currentSeekPosition  int64 = 8
		endSeekSize          int64 = 20
		endSeekOffset        int64 = -4
		endSeekPosition      int64 = 16
		negativeSeekOffset   int64 = -1
		invalidWhence              = -1
		negativeResultOffset int64 = -6
		overflowOffset       int64 = 1
		maxInt64             int64 = 1<<63 - 1
		minInt64             int64 = -1 << 63
	)

	tests := []struct {
		name    string
		initial int64
		size    int64
		offset  int64
		whence  int
		want    int64
		wantErr bool
	}{
		{
			name: "start", initial: initialSeekPosition, offset: startSeekOffset,
			whence: io.SeekStart, want: startSeekOffset,
		},
		{
			name: "current", initial: initialSeekPosition, offset: currentSeekOffset,
			whence: io.SeekCurrent, want: currentSeekPosition,
		},
		{
			name: "end", initial: initialSeekPosition, size: endSeekSize, offset: endSeekOffset,
			whence: io.SeekEnd, want: endSeekPosition,
		},
		{
			name: "invalid origin", initial: initialSeekPosition, whence: invalidWhence,
			want: initialSeekPosition, wantErr: true,
		},
		{
			name: "negative start", initial: initialSeekPosition, offset: negativeSeekOffset,
			whence: io.SeekStart, want: initialSeekPosition, wantErr: true,
		},
		{
			name: "negative result", initial: initialSeekPosition, offset: negativeResultOffset,
			whence: io.SeekCurrent, want: initialSeekPosition, wantErr: true,
		},
		{
			name: "positive overflow", initial: maxInt64, offset: overflowOffset,
			whence: io.SeekCurrent, want: maxInt64, wantErr: true,
		},
		{
			name: "negative overflow", initial: minInt64, offset: negativeSeekOffset,
			whence: io.SeekCurrent, want: minInt64, wantErr: true,
		},
	}

	for index := range tests {
		test := &tests[index]
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			seeker := &mockLargeSeeker{pos: test.initial, size: test.size}
			position, err := seeker.Seek(test.offset, test.whence)
			if test.wantErr {
				require.Error(t, err)
				assert.Equal(t, test.initial, position)
				assert.Equal(t, test.initial, seeker.pos)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.want, position)
			assert.Equal(t, test.want, seeker.pos)
		})
	}
}

// resolveSeekOffset calculates the simulated absolute position for a seek.
func resolveSeekOffset(s *mockLargeSeeker, offset int64, whence int) (int64, bool) {
	if whence == io.SeekStart {
		return resolveSeekStart(offset)
	}

	base, valid := resolveSeekBase(s, whence)
	if !valid {
		return 0, false
	}

	return addSeekOffset(base, offset)
}

// resolveSeekStart validates an absolute seek position.
func resolveSeekStart(offset int64) (int64, bool) {
	if offset < 0 {
		return 0, false
	}

	return offset, true
}

// resolveSeekBase returns the selected relative seek position.
func resolveSeekBase(s *mockLargeSeeker, whence int) (int64, bool) {
	if whence == io.SeekCurrent {
		return s.pos, true
	}

	if whence == io.SeekEnd {
		return s.size, true
	}

	return 0, false
}

// addSeekOffset adds a relative offset when the result is valid.
func addSeekOffset(base, offset int64) (int64, bool) {
	position := base + offset
	if position < 0 || seekOffsetOverflows(base, offset, position) {
		return 0, false
	}

	return position, true
}

// seekOffsetOverflows detects signed addition overflow.
func seekOffsetOverflows(base, offset, position int64) bool {
	return positiveSeekOverflow(base, offset, position) || negativeSeekOverflow(base, offset, position)
}

// positiveSeekOverflow detects overflow when adding a positive offset.
func positiveSeekOverflow(base, offset, position int64) bool {
	return offset > 0 && position < base
}

// negativeSeekOverflow detects underflow when adding a negative offset.
func negativeSeekOverflow(base, offset, position int64) bool {
	return offset < 0 && position > base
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
