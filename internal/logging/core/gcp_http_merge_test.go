/* This is the text that must appear at the top of source files. */

package core_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

const (
	// The testHTTPStatus201Num is a flat status retained for a non-HTTP message.
	testHTTPStatus201Num = 201
	// The testHTTPStatus404Num is a flat status merged into an explicit HTTP payload.
	testHTTPStatus404Num = 404
	// The testMethodGETName is the method supplied by the explicit request fixtures.
	testMethodGETName = "GET"
	// The testKeyPathName identifies the flat path retained for a non-HTTP message.
	testKeyPathName = "path"
	// The testKeyStatusName identifies flat status inputs and their output field.
	testKeyStatusName = "status"
)

func TestGCPHandler_MergeExplicitAndFlat_NonHTTPMessage(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	explicitReq := &core.HttpRequest{RequestMethod: testMethodGETName, RequestURL: "/a"}
	logger.Info("job",
		"httpRequest", explicitReq,
		testKeyPathName, "/tmp/file",
		testKeyStatusName, testHTTPStatus201Num,
	)

	verifyMergeNonHTTP(t, buf.Bytes())
}

func TestGCPHandler_MergeExplicitAndFlat_HTTPMessage(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	explicitReq := &core.HttpRequest{RequestMethod: testMethodGETName}
	logger.Info("HTTP Request",
		testKeyStatusName, testHTTPStatus404Num,
		"httpRequest", explicitReq,
	)

	verifyMergeHTTP(t, buf.Bytes())
}

// verifyMergeNonHTTP checks that flat attributes remain outside an explicit HTTP payload.
func verifyMergeNonHTTP(t *testing.T, data []byte) {
	t.Helper()

	entry := parseLogMap(t, data)
	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, testMethodGETName, httpReq[testKeyReqMethod])
	assert.Equal(t, "/a", httpReq[testKeyReqURL])
	assert.Equal(t, "/tmp/file", entry[testKeyPathName])
	assert.InDelta(t, float64(testHTTPStatus201Num), entry[testKeyStatusName], 0)
}

// verifyMergeHTTP checks that explicit and flat fields merge for an HTTP message.
func verifyMergeHTTP(t *testing.T, data []byte) {
	t.Helper()

	entry := parseLogMap(t, data)
	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, testMethodGETName, httpReq[testKeyReqMethod])
	assert.InDelta(t, float64(testHTTPStatus404Num), httpReq[testKeyStatusName], 0)
}
