// This is the text that must appear at the top of source files.

package client_test

import (
	"net/http"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

const (
	// expectedMultiPageObjectCount is the number of objects across both fixture pages.
	expectedMultiPageObjectCount = 3
	// expectedFirstObjectSize is the size of the first fixture object.
	expectedFirstObjectSize = int64(100)
	// expectedRequestCount covers both fixture pages.
	expectedRequestCount = 2
)

func TestClient_ListObjects_MultiPage(t *testing.T) {
	t.Parallel()

	requestCount := 0
	httpClient := newMockHTTPClient(func(req *http.Request) (*http.Response, error) {
		requestCount++

		if req.URL.Query().Get("continuation-token") == "token-2" {
			return newHTTPResponse(http.StatusOK, listXMLPage2, nil), nil
		}

		return newHTTPResponse(http.StatusOK, listXMLPage1, nil), nil
	})

	raw := s3.New(s3.Options{Region: "us-east-1", RetryMaxAttempts: 1, HTTPClient: httpClient})
	c := client.NewClient(client.ClientParams{
		Raw:           raw,
		Provider:      contracts.ProviderAWS,
		DefaultBucket: "my-bucket",
	})

	out, err := c.ListObjects(t.Context(), contracts.ListObjectsInput{
		Prefix:    "photos/",
		Delimiter: "/",
	})

	require.NoError(t, err)
	require.NotNil(t, out)
	assertMultiPageListOutput(t, out, requestCount)
}

func TestClient_ListObjects_MaxKeysEarlyExit(t *testing.T) {
	t.Parallel()

	httpClient := newMockHTTPClient(func(req *http.Request) (*http.Response, error) {
		_ = req
		return newHTTPResponse(http.StatusOK, listXMLPage1, nil), nil
	})

	raw := s3.New(s3.Options{Region: "us-east-1", RetryMaxAttempts: 1, HTTPClient: httpClient})
	c := client.NewClient(client.ClientParams{
		Raw:           raw,
		Provider:      contracts.ProviderAWS,
		DefaultBucket: "my-bucket",
	})

	out, err := c.ListObjects(t.Context(), contracts.ListObjectsInput{
		Prefix:  "photos/",
		MaxKeys: 1,
	})

	require.NoError(t, err)
	require.NotNil(t, out)
	require.Len(t, out.Objects, 1)
	assert.Equal(t, "photos/1.jpg", out.Objects[0].Key)
}

// assertMultiPageListOutput checks the collected entries and number of page requests.
func assertMultiPageListOutput(t *testing.T, out *contracts.ListObjectsOutput, requestCount int) {
	t.Helper()
	assert.Equal(t, expectedRequestCount, requestCount)
	require.Len(t, out.Objects, expectedMultiPageObjectCount)
	assert.Equal(t, "photos/1.jpg", out.Objects[0].Key)
	assert.Equal(t, expectedFirstObjectSize, out.Objects[0].Size)
	assert.Equal(t, "photos/3.jpg", out.Objects[2].Key)
	assert.Equal(t, []string{"photos/2025/"}, out.Prefixes)
}
