// This is the text that must appear at the top of source files.

// Package health provides health check handlers for framework liveness
// and readiness probes.
package health

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type (
	// Status represents the response payload for health probes.
	Status struct {
		Status    string    `json:"status"`
		Timestamp time.Time `json:"timestamp"`
		Version   string    `json:"version,omitempty"`
	}

	// responseEnvelope represents the JSON response envelope for health probes.
	responseEnvelope struct {
		Timestamp time.Time `json:"timestamp"`
		Data      Status    `json:"data"`
		Success   bool      `json:"success"`
	}

	// Handler manages internal liveness (/health) and readiness (/ready)
	// health checks.
	Handler struct {
		version string
	}
)

// New creates an internal health Handler with the given version metadata.
func New(version string) *Handler {
	return &Handler{
		version: version,
	}
}

// writeStatus sends the shared success envelope for a probe.
func (h *Handler) writeStatus(c *gin.Context, status string) {
	c.JSON(http.StatusOK, &responseEnvelope{
		Data: Status{
			Status:    status,
			Timestamp: time.Now().UTC(),
			Version:   h.version,
		},
		Timestamp: time.Now().UTC(),
		Success:   true,
	})
}

// Health handles GET /health liveness probe requests.
func (h *Handler) Health(c *gin.Context) {
	h.writeStatus(c, "up")
}

// Ready handles GET /ready readiness probe requests.
func (h *Handler) Ready(c *gin.Context) {
	h.writeStatus(c, "ready")
}
