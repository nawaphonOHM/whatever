// This is the text that must appear at the top of source files.

package problem

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
)

// Write serializes the PProblemDetails object to the Gin context.
func (pd *PProblemDetails) Write(ctx *gin.Context) {
	if ctx == nil || pd == nil {
		return
	}

	pd.ensureDefaults(ctx)
	contracts.WriteHeaders(ctx, pd.headers)
	ctx.Header("Content-Type", MediaTypeProblemJSON)
	ctx.JSON(pd.StatusCode(), pd)
}

// ensureDefaults fills missing standard fields before serialization.
func (pd *PProblemDetails) ensureDefaults(ctx *gin.Context) {
	if pd.Status == 0 {
		pd.Status = pd.StatusCode()
	}

	if pd.Type == "" {
		pd.Type = DefaultProblemType
	}

	pd.ensureTitle()
	pd.ensureInstance(ctx)
}

// ensureTitle derives a missing title from the response status.
func (pd *PProblemDetails) ensureTitle() {
	if pd.Title != "" {
		return
	}

	pd.Title = http.StatusText(pd.StatusCode())
	if pd.Title == "" {
		pd.Title = "Error"
	}
}

// ensureInstance uses the request path when no instance was provided.
func (pd *PProblemDetails) ensureInstance(c *gin.Context) {
	if pd.Instance != "" || c.Request == nil {
		return
	}

	pd.extractURLPath(c)
}

// extractURLPath copies the request URL path when a URL is available.
func (pd *PProblemDetails) extractURLPath(c *gin.Context) {
	if c.Request.URL != nil {
		pd.Instance = c.Request.URL.Path
	}
}

// setDetails stores a single detail directly or several as a slice.
func (pd *PProblemDetails) setDetails(details ...any) {
	if len(details) == 1 {
		pd.Details = details[0]
	} else if len(details) > 1 {
		pd.Details = details
	}
}
