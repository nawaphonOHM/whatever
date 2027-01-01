// This is the text that must appear at the top of source files.
// It can span multiple lines, as shown here.

package rest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Constants for fixed timestamp fields and integer payload.
const (
	testYear       = 2026
	testMonth      = 9
	testDay        = 17
	testHour       = 2
	testMinute     = 30
	testIntVal     = 123
	testMessageOK  = "ok"
	testPayloadStr = "payload"
)

// TestSuccessResponse_ShapeSerialization tests JSON envelope serialization.
func TestSuccessResponse_ShapeSerialization(t *testing.T) {
	fixedTime := getFixedTime()
	resp := newSuccessResponse(testPayloadStr, testMessageOK).withTimestamp(fixedTime)

	data, err := json.Marshal(resp)
	require.NoError(t, err)

	var raw map[string]any

	require.NoError(t, json.Unmarshal(data, &raw))

	assert.Equal(t, true, raw["success"])
	assert.Equal(t, testMessageOK, raw["message"])
	assert.Equal(t, testPayloadStr, raw["data"])
	assert.Equal(t, "2026-09-17T02:30:00Z", raw["timestamp"])
}

// TestSuccessResponse_DTOUnmarshaling tests JSON envelope deserialization
// into the public SuccessResponse and Envelope DTO contracts.
func TestSuccessResponse_DTOUnmarshaling(t *testing.T) {
	fixedTime := getFixedTime()
	resp := newSuccessResponse(testPayloadStr, testMessageOK).withTimestamp(fixedTime)
	data, err := json.Marshal(resp)
	require.NoError(t, err)

	assertDTOFields(t, data, fixedTime)
	assertEnvelopeFields(t, data, fixedTime)
}

// TestSuccessResponse_ChainedMethods tests chaining withMessage and
// withTimestamp.
func TestSuccessResponse_ChainedMethods(t *testing.T) {
	fixedTime := getFixedTime()
	resp := newSuccessResponse(testIntVal).
		withMessage("custom").
		withTimestamp(fixedTime)

	assert.Equal(t, "custom", resp.Message)
	assert.Equal(t, testIntVal, resp.Data)
	assert.Equal(t, fixedTime, resp.Timestamp)
	assert.True(t, resp.Success)
	assert.Equal(t, http.StatusOK, resp.StatusCode())
}

func TestSuccessResponse_NilAndDefaults(t *testing.T) {
	var nilResp *successResponse[string]

	assert.Equal(t, http.StatusOK, nilResp.StatusCode())
	assert.Nil(t, nilResp.withMessage("msg"))
	assert.Nil(t, nilResp.withTimestamp(time.Now()))
	nilResp.Write(nil)
}

func TestSuccessResponse_ZeroCodeWrite(t *testing.T) {
	resp := &successResponse[string]{Code: 0}
	assert.Equal(t, http.StatusOK, resp.StatusCode())
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	gc, _ := gin.CreateTestContext(w)
	resp.Write(gc)
	assert.Equal(t, http.StatusOK, w.Code)
}

// getFixedTime returns a deterministic UTC timestamp for serialization tests.
func getFixedTime() time.Time {
	return time.Date(
		testYear, testMonth, testDay, testHour, testMinute, 0, 0, time.UTC,
	)
}

// assertDTOFields verifies unmarshaling into the public SuccessResponse DTO.
func assertDTOFields(t *testing.T, data []byte, fixedTime time.Time) {
	t.Helper()

	var dto SuccessResponse[string]

	require.NoError(t, json.Unmarshal(data, &dto))
	assert.True(t, dto.Success)
	assert.Equal(t, testMessageOK, dto.Message)
	assert.Equal(t, testPayloadStr, dto.Data)
	assert.Equal(t, fixedTime, dto.Timestamp)
}

// assertEnvelopeFields verifies unmarshaling into the Envelope type alias.
func assertEnvelopeFields(t *testing.T, data []byte, fixedTime time.Time) {
	t.Helper()

	var env Envelope[string]

	require.NoError(t, json.Unmarshal(data, &env))
	assert.True(t, env.Success)
	assert.Equal(t, testMessageOK, env.Message)
	assert.Equal(t, testPayloadStr, env.Data)
	assert.Equal(t, fixedTime, env.Timestamp)
}
