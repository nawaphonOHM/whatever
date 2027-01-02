package problem

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nawaphonOHM/whatever/v3/internal/rest/contracts"
)

// Write serializes the PProblemDetails object to the Gin context.
func (problem *PProblemDetails) Write(c *gin.Context) {
	if c == nil || problem == nil {
		return
	}
	problem.ensureDefaults(c)
	contracts.WriteHeaders(c, problem.headers)
	c.Header("Content-Type", MediaTypeProblemJSON)
	c.JSON(problem.StatusCode(), problem)
}

func (problem *PProblemDetails) ensureDefaults(c *gin.Context) {
	if problem.Status == 0 {
		problem.Status = problem.StatusCode()
	}
	if problem.Type == "" {
		problem.Type = DefaultProblemType
	}
	problem.ensureTitle()
	problem.ensureInstance(c)
}

func (problem *PProblemDetails) ensureTitle() {
	if problem.Title != "" {
		return
	}
	problem.Title = http.StatusText(problem.StatusCode())
	if problem.Title == "" {
		problem.Title = "Error"
	}
}

func (problem *PProblemDetails) ensureInstance(c *gin.Context) {
	if problem.Instance != "" || c.Request == nil {
		return
	}
	problem.extractURLPath(c)
}

func (problem *PProblemDetails) extractURLPath(c *gin.Context) {
	if c.Request.URL != nil {
		problem.Instance = c.Request.URL.Path
	}
}

func (problem *PProblemDetails) setDetails(details ...any) {
	if len(details) == 1 {
		problem.Details = details[0]
	} else if len(details) > 1 {
		problem.Details = details
	}
}
