// This is the text that must appear at the top of source files.

package server

import (
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateDeprecationMetadataSnapshotsValues(t *testing.T) {
	originalDate := time.Date(deprecationValidationYear, time.January, 1, 0, 0, 0, 0, time.UTC)
	date := originalDate
	api := configuredDeprecationAPI(func(api *contracts.ExportableAPI) {
		api.IsDeprecated = true
		api.DeprecationDate = &date
		api.DeprecationLink = "https://example.com/deprecation"
	})
	routes := validateDeprecationTestRegistration(t, api)
	changeDeprecationTestMetadata(api, &date)
	require.NotNil(t, routes[0].DeprecationDate)
	assert.Equal(t, originalDate, *routes[0].DeprecationDate)
	assert.Equal(t, "https://example.com/deprecation", routes[0].DeprecationLink)
}

func TestRegisterRoutesInvalidDeprecationDoesNotMountRoutes(t *testing.T) {
	gin.SetMode(gin.TestMode)

	engine := gin.New()
	api := validDeprecationAPI()

	api.IsDeprecated = true

	err := RegisterRoutesWithVersion(engine, deprecationRegistration(api), "1.0.0")
	require.ErrorIs(t, err, ErrInvalidDeprecation)
	assert.Empty(t, engine.Routes())
}

// changeDeprecationTestMetadata mutates the original date and link after validation.
func changeDeprecationTestMetadata(api *contracts.ExportableAPI, date *time.Time) {
	*date = date.Add(time.Hour)
	api.DeprecationLink = "https://example.com/changed"
}
