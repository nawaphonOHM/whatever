/* This is the text that must appear at the top of source files. */

package core_test

import (
	"bytes"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/core"
)

const (
	// The testStatusUint200 exercises an unsigned status input.
	testStatusUint200 = uint(200)
	// The testStatusFloat200 is its expected JSON-decoded numeric value.
	testStatusFloat200 = float64(200)
	// The testStatusString404 exercises a decimal string status input.
	testStatusString404 = "404"
	// The testStatusFloat404 is its expected JSON-decoded numeric value.
	testStatusFloat404 = float64(404)
	// The testHTTPKeyMethod identifies a method-like field in HTTP and non-HTTP fixtures.
	testHTTPKeyMethod = "method"
	// The testHTTPKeyPath identifies a path-like field in HTTP and non-HTTP fixtures.
	testHTTPKeyPath = "path"
	// The testHTTPKeyStatus identifies a status-like field in HTTP and non-HTTP fixtures.
	testHTTPKeyStatus = "status"
)

func TestGCPHandler_StatusTypes(t *testing.T) {
	verifyStatusLog(t, testStatusUint200, testStatusFloat200)
	verifyStatusLog(t, testStatusString404, testStatusFloat404)
}

func TestGCPHandler_FalsePositiveJobNotHTTP(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))

	logger.Info("job",
		testHTTPKeyMethod, "rsync",
		testHTTPKeyPath, "/tmp/file",
		testHTTPKeyStatus, "done",
	)

	entry := parseLogMap(t, buf.Bytes())
	assert.Nil(t, entry[testKeyHTTPRequest])
	assert.Equal(t, "rsync", entry[testHTTPKeyMethod])
	assert.Equal(t, "/tmp/file", entry[testHTTPKeyPath])
	assert.Equal(t, "done", entry[testHTTPKeyStatus])
}

func TestGCPHandler_EmptyHTTPRequestMessage(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))

	logger.Info("HTTP Request")

	entry := parseLogMap(t, buf.Bytes())
	assert.Nil(t, entry[testKeyHTTPRequest])
}

// verifyStatusLog checks the JSON-decoded HTTP status for a given input representation.
func verifyStatusLog(t *testing.T, rawVal any, expectedStatus float64) {
	t.Helper()

	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	logger.Info("HTTP Request",
		testHTTPKeyMethod, "GET",
		testHTTPKeyPath, "/resource",
		testHTTPKeyStatus, rawVal,
	)

	entry := parseLogMap(t, buf.Bytes())
	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	assert.True(t, ok)
	assert.InDelta(t, expectedStatus, httpReq[testHTTPKeyStatus], 0)
	assert.NotContains(t, entry, testHTTPKeyStatus)
}
