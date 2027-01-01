// This is the text that must appear at the top of source files.

package client

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type (
	// multipartBoundsHTTPClient records part requests without contacting S3.
	multipartBoundsHTTPClient func(*http.Request) (*http.Response, error)
)

// Do delegates the SDK request to the test callback.
func (c multipartBoundsHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return c(req)
}

func TestMultipartUpload_PartNumberBounds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		partNumber  string
		completed   int
		wantTooMany bool
	}{
		{name: "first part", completed: 0, partNumber: "1"},
		{name: "last part", completed: 9999, partNumber: "10000"},
		{name: "at limit", completed: 10000, wantTooMany: true},
		{name: "above limit", completed: 10001, wantTooMany: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requestedParts []string

			httpClient := multipartBoundsHTTPClient(func(req *http.Request) (*http.Response, error) {
				requestedParts = append(requestedParts, req.URL.Query().Get("partNumber"))

				return &http.Response{
					StatusCode: http.StatusOK,
					Header:     http.Header{"Etag": []string{`"etag"`}},
					Body:       io.NopCloser(strings.NewReader("")),
				}, nil
			})
			m := multipartUpload{
				client: &Client{rawClient: s3.New(s3.Options{
					Region: "us-east-1", RetryMaxAttempts: 1, HTTPClient: httpClient,
				})},
				bucket: aws.String("bucket"), key: aws.String("key"), uploadID: aws.String("upload"),
				parts: make([]types.CompletedPart, tt.completed),
			}

			err := m.uploadPart(t.Context(), []byte("data"))
			if tt.wantTooMany {
				require.ErrorIs(t, err, errTooManyParts)
				assert.Empty(t, requestedParts)
				assert.Len(t, m.parts, tt.completed)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, []string{tt.partNumber}, requestedParts)
			require.Len(t, m.parts, tt.completed+1)
			assert.Equal(t, tt.partNumber, strconv.Itoa(int(aws.ToInt32(m.parts[tt.completed].PartNumber))))
		})
	}
}
