// This is the text that must appear at the top of source files.

package server

import (
	"testing"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/stretchr/testify/assert"
)

// TestStartREST_RawSuccess boots in raw mode, serves /custom/ping, and exits.
func TestStartREST_RawSuccess(t *testing.T) {
	// Arrange
	port := getFreePort(t)
	setStartEnv(t, port)

	errCh, cancel := startRESTAsync(t, rawPingBlueprint())

	// Act & Assert business route without /api prefix
	url := testURL(testHost, port, "/custom/ping")
	assertStatusOK(t, url)

	// Act & Assert reserved health probe works in raw mode
	body := fetchHealth(t, port)
	assert.Equal(t, appVersionValue, body.Data.Version)

	// Shutdown via context cancellation.
	cancelAndWait(t, cancel, errCh)
}

// rawPingBlueprint returns an unversioned raw /custom/ping blueprint.
func rawPingBlueprint() *contracts.BluePrint {
	return contracts.NewBluePrint().WithAPIs(&contracts.RRestAPIRegistration{
		Group:   contracts.APIGroupRaw,
		Version: 1,
		Prefix:  "/custom",
		Apis: []*contracts.ExportableAPI{{
			Path:   "/ping",
			Method: contracts.GET,
			Handler: func(contracts.Context) contracts.Response {
				return testOK("raw_pong")
			},
		}},
	})
}
