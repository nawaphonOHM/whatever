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
	// The testMethodGETStr is the inherited method used by the derived logger fixtures.
	testMethodGETStr = "GET"
	// The testPathXStr is the inherited path used by the derived logger fixtures.
	testPathXStr = "/x"
	// The testKeyMethodStr identifies the inherited method attribute.
	testKeyMethodStr = "method"
	// The testKeyPathStr identifies the inherited path attribute.
	testKeyPathStr = "path"
	// The testKeyStatusStr identifies the status logged by the derived logger fixtures.
	testKeyStatusStr = "status"
	// The testHTTPMsg enables flat HTTP extraction in the derived logger fixture.
	testHTTPMsg = "HTTP Request"
	// The testGroupName identifies the group used by the derived logger fixtures.
	testGroupName = "g"
	// The testDerivedLines is the number of entries written to check derived logger isolation.
	testDerivedLines = 3
)

func TestGCPHandler_UngroupedWithAttrs_IncludedInHTTP(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	derived := logger.With(testKeyMethodStr, testMethodGETStr,
		testKeyPathStr, testPathXStr)
	derived.Info("HTTP Request", testKeyStatusStr, testHTTPStatus200Num)

	verifyUngroupedWithHTTP(t, buf.Bytes())
}

func TestGCPHandler_UngroupedWithAttrs_NonHTTP(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	derived := logger.With(testKeyMethodStr, testMethodGETStr,
		testKeyPathStr, testPathXStr)
	derived.Info("job finished")

	entry := parseLogMap(t, buf.Bytes())
	assert.Nil(t, entry[testKeyHTTPRequest])
	assert.Equal(t, testMethodGETStr, entry[testKeyMethodStr])
	assert.Equal(t, testPathXStr, entry[testKeyPathStr])
}

func TestGCPHandler_GroupedWithAttrs_NotExtractedToHTTP(t *testing.T) {
	var buf bytes.Buffer

	logger := slog.New(core.NewGCPHandler(&buf, nil))
	derived := logger.WithGroup(testGroupName).With(testKeyMethodStr, testMethodGETStr,
		testKeyPathStr, testPathXStr)
	derived.Info("HTTP Request", testKeyStatusStr, testHTTPStatus200Num)

	verifyGroupedWithHTTP(t, buf.Bytes())
}

func TestGCPHandler_WithThenWithGroup_NoDuplicationOrLoss(t *testing.T) {
	var buf bytes.Buffer

	lines := emitDerivedLines(&buf)
	require.Len(t, lines, testDerivedLines)
	verifyDerivedBaseLine(t, lines[0])
	verifyDerivedGroupLine(t, lines[1])
	verifyDerivedBaseLine(t, lines[2])
}

// verifyUngroupedWithHTTP checks extraction of attributes inherited without a group.
func verifyUngroupedWithHTTP(t *testing.T, data []byte) {
	t.Helper()

	entry := parseLogMap(t, data)
	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, testMethodGETStr, httpReq[testKeyReqMethod])
	assert.Equal(t, testPathXStr, httpReq[testKeyReqURL])
	assert.InDelta(t, float64(testHTTPStatus200Num), httpReq[testKeyStatusStr], 0)
	assert.Nil(t, entry[testKeyMethodStr])
	assert.Nil(t, entry[testKeyPathStr])
}

// verifyGroupedWithHTTP checks that grouped attributes remain in the custom group.
func verifyGroupedWithHTTP(t *testing.T, data []byte) {
	t.Helper()

	entry := parseLogMap(t, data)
	assert.Nil(t, entry[testKeyHTTPRequest])

	gMap, ok := entry[testGroupName].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, testMethodGETStr, gMap[testKeyMethodStr])
	assert.Equal(t, testPathXStr, gMap[testKeyPathStr])
	assert.InDelta(t, float64(testHTTPStatus200Num), gMap[testKeyStatusStr], 0)
}

// verifyDerivedBaseLine checks that an ungrouped derived logger extracts its inherited fields.
func verifyDerivedBaseLine(t *testing.T, line []byte) {
	t.Helper()

	entry := parseLogMap(t, line)
	httpReq, ok := entry[testKeyHTTPRequest].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, testMethodGETStr, httpReq[testKeyReqMethod])
	assert.Equal(t, testPathXStr, httpReq[testKeyReqURL])
	assert.Nil(t, entry[testKeyMethodStr])
}

// verifyDerivedGroupLine checks inherited fields and grouped status in the grouped log line.
func verifyDerivedGroupLine(t *testing.T, line []byte) {
	t.Helper()

	entry := parseLogMap(t, line)
	assert.Nil(t, entry[testKeyHTTPRequest])
	assert.Equal(t, testMethodGETStr, entry[testKeyMethodStr])
	assert.Equal(t, testPathXStr, entry[testKeyPathStr])

	gMap, ok := entry[testGroupName].(map[string]any)
	require.True(t, ok)
	assert.InDelta(t, float64(testHTTPStatus200Num), gMap[testKeyStatusStr], 0)
}
