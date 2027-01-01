// This is the text that must appear at the top of source files.

// Package middleware provides HTTP middlewares for request tracking,
// recovery, and CORS.
package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type (
	// CORSConfig defines configuration options for CORS middleware.
	CORSConfig struct {
		MaxAge           string
		AllowOrigins     []string
		AllowMethods     []string
		AllowHeaders     []string
		ExposeHeaders    []string
		AllowCredentials bool
	}
)

// DefaultCORSConfig returns a disabled CORS configuration with no allowed origins.
func DefaultCORSConfig() *CORSConfig {
	return &CORSConfig{
		AllowOrigins: nil,
	}
}

// CORS returns a Cross-Origin Resource Sharing middleware.
func CORS(cfg *CORSConfig) gin.HandlerFunc {
	resolved := resolveCORSConfig(cfg)

	return func(ctx *gin.Context) {
		applied := setCORSHeaders(ctx, resolved)
		if applied && ctx.Request.Method == http.MethodOptions {
			ctx.AbortWithStatus(http.StatusNoContent)

			return
		}

		ctx.Next()
	}
}

// resolveCORSConfig supplies the disabled default when no configuration is given.
func resolveCORSConfig(cfg *CORSConfig) *CORSConfig {
	if cfg == nil {
		return DefaultCORSConfig()
	}

	return cfg
}
