// This is the text that must appear at the top of source files.

package middleware

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	// wildcardOrigin matches every origin.
	wildcardOrigin = "*"
	// commaSep separates values in CORS headers.
	commaSep = ", "
	// headerAllowOrg identifies the allowed-origin response header.
	headerAllowOrg = "Access-Control-Allow-Origin"
	// headerAllowMth identifies the allowed-methods response header.
	headerAllowMth = "Access-Control-Allow-Methods"
	// headerAllowHdr identifies the allowed-headers response header.
	headerAllowHdr = "Access-Control-Allow-Headers"
	// headerExposeHd identifies the exposed-headers response header.
	headerExposeHd = "Access-Control-Expose-Headers"
	// headerAllowCrd identifies the allow-credentials response header.
	headerAllowCrd = "Access-Control-Allow-Credentials"
	// headerMaxAge identifies the preflight cache lifetime header.
	headerMaxAge = "Access-Control-Max-Age"
	// headerVary identifies the HTTP Vary response header.
	headerVary = "Vary"
	// headerValOrg names the request origin header and Vary token.
	headerValOrg = "Origin"
)

// matchSpecificOrigin accepts an exact, nonempty configured origin.
func matchSpecificOrigin(origins []string, origin string) (string, bool) {
	if origin != "" && slices.Contains(origins, origin) {
		return origin, true
	}

	return "", false
}

// matchAllowedOrigin gives a configured wildcard precedence over exact matches.
func matchAllowedOrigin(origins []string, origin string) (string, bool) {
	if slices.Contains(origins, wildcardOrigin) {
		return wildcardOrigin, true
	}

	return matchSpecificOrigin(origins, origin)
}

// setHeaderIfNonEmpty omits optional response headers with empty values.
func setHeaderIfNonEmpty(w http.ResponseWriter, key, val string) {
	if val != "" {
		w.Header().Set(key, val)
	}
}

// setConfigHeaders writes the configured preflight and exposure headers.
func setConfigHeaders(writer http.ResponseWriter, cfg *CORSConfig) {
	setHeaderIfNonEmpty(writer, headerAllowMth, strings.Join(cfg.AllowMethods, commaSep))
	setHeaderIfNonEmpty(writer, headerAllowHdr, strings.Join(cfg.AllowHeaders, commaSep))
	setHeaderIfNonEmpty(writer, headerExposeHd, strings.Join(cfg.ExposeHeaders, commaSep))

	if cfg.AllowCredentials {
		writer.Header().Set(headerAllowCrd, "true")
	}

	setHeaderIfNonEmpty(writer, headerMaxAge, cfg.MaxAge)
}

// isOriginToken recognizes an Origin or wildcard Vary token.
func isOriginToken(token string) bool {
	trimmed := strings.TrimSpace(token)
	return trimmed == wildcardOrigin || strings.EqualFold(trimmed, headerValOrg)
}

// hasOriginToken checks a comma-separated Vary header for an origin token.
func hasOriginToken(val string) bool {
	for token := range strings.SplitSeq(val, ",") {
		if isOriginToken(token) {
			return true
		}
	}

	return false
}

// addVaryOrigin avoids duplicating an existing Origin or wildcard token.
func addVaryOrigin(w http.ResponseWriter) {
	if !slices.ContainsFunc(w.Header().Values(headerVary), hasOriginToken) {
		w.Header().Add(headerVary, headerValOrg)
	}
}

// applyVaryHeader varies responses by origin unless all origins are allowed.
func applyVaryHeader(w http.ResponseWriter, origins []string) {
	if !slices.Contains(origins, wildcardOrigin) {
		addVaryOrigin(w)
	}
}

// hasConfiguredOrigins reports whether CORS has any allowed origins.
func hasConfiguredOrigins(cfg *CORSConfig) bool {
	return cfg != nil && len(cfg.AllowOrigins) > 0
}

// setCORSHeaders applies configured headers and reports whether the origin matched.
func setCORSHeaders(ctx *gin.Context, cfg *CORSConfig) bool {
	if !hasConfiguredOrigins(cfg) {
		return false
	}

	applyVaryHeader(ctx.Writer, cfg.AllowOrigins)

	allowedOrigin, ok := matchAllowedOrigin(cfg.AllowOrigins, ctx.Request.Header.Get(headerValOrg))
	if !ok {
		return false
	}

	ctx.Writer.Header().Set(headerAllowOrg, allowedOrigin)
	setConfigHeaders(ctx.Writer, cfg)

	return true
}
