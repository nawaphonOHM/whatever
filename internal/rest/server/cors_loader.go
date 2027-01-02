// This is the text that must appear at the top of source files.

package server

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/rest/middleware"
	"github.com/nawaphonOHM/whatever/v3/pkg/logging"
)

type (
	// corsEnvironmentPolicy describes an environment variable and its parser.
	corsEnvironmentPolicy struct {
		parser func(string, []byte) ([]byte, *CORSFileConfig, error)
		name   string
		value  string
	}
)

const (
	// corsYAMLEnvName identifies the inline YAML CORS configuration setting.
	corsYAMLEnvName = "OHM9996_SERVER_CORS_YML_YAML"
	// corsJSONEnvName identifies the inline JSON CORS configuration setting.
	corsJSONEnvName = "OHM9996_SERVER_CORS_JSON"
	// msgCORSNotConfigured reports that no inline CORS configuration was supplied.
	msgCORSNotConfigured = "no CORS environment configuration found; CORS is disabled"
	// msgCORSInvalid reports that inline CORS configuration could not be parsed.
	msgCORSInvalid = "invalid CORS environment configuration; CORS is disabled"
)

// LoadAndValidateCORS reads a CORS configuration file (.json, .yaml, or .yml),
// validates it against the embedded CORS schema, and builds a CORSConfig.
// The caller must provide a trusted path; this function does not restrict file access.
func LoadAndValidateCORS(path string) (*middleware.CORSConfig, error) {
	if path == "" {
		return middleware.DefaultCORSConfig(), nil
	}

	return loadValidCORS(path)
}

// readAndParseCORS reads a CORS configuration file and parses its contents.
func readAndParseCORS(path string) ([]byte, *CORSFileConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read CORS configuration file %q: %w", path, err)
	}

	return parseCORSFile(path, data)
}

// loadValidCORS builds middleware settings from a validated file.
func loadValidCORS(path string) (*middleware.CORSConfig, error) {
	_, fileCfg, err := readAndParseCORS(path)
	if err != nil {
		return nil, err
	}

	return buildCORSConfig(fileCfg), nil
}

// loadCORSConfig selects the first configured environment policy or the defaults.
func loadCORSConfig(cfg *Config) *middleware.CORSConfig {
	return loadCORSConfigContext(context.Background(), cfg)
}

// loadCORSConfigContext selects the first configured CORS policy using ctx for diagnostics.
func loadCORSConfigContext(ctx context.Context, cfg *Config) *middleware.CORSConfig {
	for _, policy := range corsEnvironmentPolicies(cfg) {
		if corsConfig, configured := loadEnvironmentCORS(ctx, policy); configured {
			return corsConfig
		}
	}

	logging.InfoContext(ctx, msgCORSNotConfigured)

	return middleware.DefaultCORSConfig()
}

// corsEnvironmentPolicies lists supported environment settings in precedence order.
func corsEnvironmentPolicies(cfg *Config) []corsEnvironmentPolicy {
	if cfg == nil {
		return nil
	}

	return []corsEnvironmentPolicy{
		{name: corsJSONEnvName, value: cfg.CORSJSON, parser: parseJSONCORS},
		{name: corsYAMLEnvName, value: cfg.CORSYAML, parser: parseYAMLCORS},
	}
}

// loadEnvironmentCORS parses a configured policy and reports whether it was set.
func loadEnvironmentCORS(ctx context.Context, policy corsEnvironmentPolicy) (*middleware.CORSConfig, bool) {
	if strings.TrimSpace(policy.value) == "" {
		return nil, false
	}

	_, fileCfg, err := policy.parser(policy.name, []byte(policy.value))
	if err != nil {
		logging.WarnContext(ctx, msgCORSInvalid, "variable", policy.name)

		return middleware.DefaultCORSConfig(), true
	}

	return buildCORSConfig(fileCfg), true
}
