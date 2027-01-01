// This is the text that must appear at the top of source files.

package problem

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	// The testUnknownStatus has no standard HTTP status text.
	testUnknownStatus = 999
	// The testCustomCode identifies a problem with an unknown status.
	testCustomCode = "CUSTOM_ERR"
	// The testValidCode identifies an invalid request.
	testValidCode = "BAD_REQ"
	// The testMultiCode identifies a problem with several details.
	testMultiCode = "VALIDATION_ERROR"
	// The testNotFoundCode identifies a missing resource.
	testNotFoundCode = "NOT_FOUND"
)

// TestNew_SingleDetail checks that a single detail is stored directly.
func TestNew_SingleDetail(t *testing.T) {
	prob := New(
		http.StatusBadRequest,
		testValidCode,
		"Invalid field",
		"field 'email' is invalid",
	)
	assert.Equal(t, http.StatusBadRequest, prob.Status)
	assert.Equal(t, DefaultProblemType, prob.Type)
	assert.Equal(t, "Bad Request", prob.Title)
	assert.Equal(t, testValidCode, prob.Code)
	assert.Equal(t, "Invalid field", prob.Detail)
	assert.Equal(t, "field 'email' is invalid", prob.Details)
}

// TestNew_MultipleDetails checks that multiple details are stored as a slice.
func TestNew_MultipleDetails(t *testing.T) {
	prob := New(
		http.StatusBadRequest,
		testMultiCode,
		"Multiple issues",
		"issue 1",
		"issue 2",
	)
	assert.Equal(t, http.StatusBadRequest, prob.Status)
	assert.Equal(t, DefaultProblemType, prob.Type)
	assert.Equal(t, "Bad Request", prob.Title)
	assert.Equal(t, testMultiCode, prob.Code)
	assert.Equal(t, "Multiple issues", prob.Detail)
	assert.Equal(t, []any{"issue 1", "issue 2"}, prob.Details)
}

// TestNew_NoDetails checks the default fields without optional details.
func TestNew_NoDetails(t *testing.T) {
	prob := New(http.StatusNotFound, testNotFoundCode, "Item not found")
	assert.Equal(t, http.StatusNotFound, prob.Status)
	assert.Equal(t, DefaultProblemType, prob.Type)
	assert.Equal(t, "Not Found", prob.Title)
	assert.Equal(t, testNotFoundCode, prob.Code)
	assert.Equal(t, "Item not found", prob.Detail)
	assert.Nil(t, prob.Details)
}

// TestPProblemDetails_StatusCode covers nil, zero, and explicit statuses.
func TestPProblemDetails_StatusCode(t *testing.T) {
	var nilProb *PProblemDetails

	assert.Equal(t, http.StatusInternalServerError, nilProb.StatusCode())

	zeroProb := &PProblemDetails{}
	assert.Equal(t, http.StatusInternalServerError, zeroProb.StatusCode())

	customProb := &PProblemDetails{Status: http.StatusTeapot}
	assert.Equal(t, http.StatusTeapot, customProb.StatusCode())
}

// TestPProblemDetails_UnknownStatusTitle covers fallback status titles.
func TestPProblemDetails_UnknownStatusTitle(t *testing.T) {
	probCustom := New(testUnknownStatus, testCustomCode, "Unknown error status")
	assert.Equal(t, "Error", probCustom.Title)

	missingTitle := &PProblemDetails{Status: testUnknownStatus}
	missingTitle.ensureTitle()
	assert.Equal(t, "Error", missingTitle.Title)

	probZero := &PProblemDetails{}
	probZero.ensureTitle()
	assert.Equal(t, "Internal Server Error", probZero.Title)
}
