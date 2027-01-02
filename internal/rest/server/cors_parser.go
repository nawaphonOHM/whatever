package server

import (
	"net/http"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/middleware"
)

// CORSFileConfig represents the deserialized cors.schema.json structure.
type CORSFileConfig struct {
	AllowMethods   []string `json:"allowMethods" yaml:"allow-methods"`
	RequestMethods []string `json:"requestMethods" yaml:"request-methods"`
	AllowOrigins   []string `json:"allowOrigins" yaml:"allow-origins"`
	AllowHeaders   []string `json:"allowHeaders" yaml:"allow-headers"`
	RequestHeaders []string `json:"requestHeaders" yaml:"request-headers"`
}

func filterValidMethods(methods []string) []string {
	out := make([]string, 0, len(methods))
	for _, m := range methods {
		trimmed := strings.ToUpper(strings.TrimSpace(m))
		if isValidHTTPMethod(trimmed) {
			out = append(out, trimmed)
		}
	}
	return out
}

func isValidHTTPMethod(method string) bool {
	switch method {
	case http.MethodGet,
		http.MethodHead,
		http.MethodPost,
		http.MethodPut,
		http.MethodPatch,
		http.MethodDelete,
		http.MethodOptions,
		http.MethodConnect,
		http.MethodTrace:
		return true
	default:
		return false
	}
}

func applyAllowFields(cfg *middleware.CORSConfig, fileCfg *CORSFileConfig) {
	if len(fileCfg.AllowOrigins) > 0 {
		cfg.AllowOrigins = fileCfg.AllowOrigins
	}
	if len(fileCfg.AllowHeaders) > 0 {
		cfg.AllowHeaders = fileCfg.AllowHeaders
	}
}

func buildCORSConfig(fileCfg *CORSFileConfig) *middleware.CORSConfig {
	cfg := middleware.DefaultCORSConfig()
	if fileCfg == nil {
		return cfg
	}
	applyAllowFields(cfg, fileCfg)
	if methods := filterValidMethods(fileCfg.AllowMethods); len(methods) > 0 {
		cfg.AllowMethods = methods
	}
	return cfg
}
