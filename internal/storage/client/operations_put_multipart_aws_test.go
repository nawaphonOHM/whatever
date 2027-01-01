// This is the text that must appear at the top of source files.

package client_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/client"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

const (
	// headerETag carries the completed part's ETag.
	headerETag = "ETag"
	// headerChecksumCRC32 carries the completed part's checksum.
	headerChecksumCRC32 = "X-Amz-Checksum-Crc32"
	// headerChecksumAlgo selects the multipart checksum algorithm.
	headerChecksumAlgo = "X-Amz-Checksum-Algorithm"
	// crcPart1 is the checksum returned for the first part.
	crcPart1 = "crc32-part-1"
	// crcPart2 is the checksum returned for the second part.
	crcPart2 = "crc32-part-2"
)

func TestPutObject_AWSDefaultChainMultipartChecksums(t *testing.T) {
	rec := &recorder{respond: awsChecksumResponder()}
	c := connectAWSDefaultRecorded(t, rec)
	out, err := c.PutObject(t.Context(), contracts.PutObjectInput{
		Key: testObjectKey, Body: &zeroReader{left: partSize + 1},
	})
	require.NoError(t, err)
	assert.Equal(t, `"final-etag"`, out.ETag)

	reqs := rec.all()
	require.Len(t, reqs, multipartRequestCount)
	assert.Equal(t, "CRC32", reqs[0].Header.Get(headerChecksumAlgo))
	assertCompleteChecksums(t, reqs[completeRequestIndex])
}

// awsPartReply returns the ETag and checksum for a numbered part.
func awsPartReply(partNumber string) *http.Response {
	if partNumber == "1" {
		return newHTTPResponse(http.StatusOK, "", map[string]string{
			headerETag: `"etag-1"`, headerChecksumCRC32: crcPart1,
		})
	}

	return newHTTPResponse(http.StatusOK, "", map[string]string{
		headerETag: `"etag-2"`, headerChecksumCRC32: crcPart2,
	})
}

// awsControlReply responds to initiation, completion, or abort requests.
func awsControlReply(rec recordedRequest) *http.Response {
	if rec.Method != http.MethodPost {
		return newHTTPResponse(http.StatusNoContent, "", nil)
	}

	if rec.Query.Has("uploads") {
		return newHTTPResponse(http.StatusOK, initiateXML, nil)
	}

	return newHTTPResponse(http.StatusOK, completeXMLBody, nil)
}

// awsChecksumResponder dispatches multipart requests to their fixture responses.
func awsChecksumResponder() func(recordedRequest) *http.Response {
	return func(rec recordedRequest) *http.Response {
		if rec.Method == http.MethodPut {
			return awsPartReply(rec.Query.Get(partNumberParam))
		}

		return awsControlReply(rec)
	}
}

// connectAWSDefaultRecorded connects using environment credentials and a recording transport.
func connectAWSDefaultRecorded(t *testing.T, rec *recorder) *client.Client {
	t.Helper()
	setAWSEnvCredentials(t)

	cfg := config.DefaultConfig()

	cfg.Bucket = testBucket
	cfg.Region = "us-east-1"

	c, err := client.ConnectWithConfig(t.Context(), cfg, connectOptions(rec.httpClient())...)
	require.NoError(t, err)

	return c
}

// assertCompleteChecksums checks that completion includes both part checksums.
func assertCompleteChecksums(t *testing.T, req recordedRequest) {
	t.Helper()

	body := string(req.Body)
	assert.Contains(t, body, "<ChecksumCRC32>"+crcPart1+"</ChecksumCRC32>")
	assert.Contains(t, body, "<ChecksumCRC32>"+crcPart2+"</ChecksumCRC32>")
	assert.Contains(t, body, "<PartNumber>1</PartNumber>")
	assert.Contains(t, body, "<PartNumber>2</PartNumber>")
}
