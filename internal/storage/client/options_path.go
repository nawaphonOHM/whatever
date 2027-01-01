// This is the text that must appear at the top of source files.

package client

import (
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/detector"
)

// isNativeAWSHost reports whether the host belongs to AWS.
func isNativeAWSHost(host string) bool {
	return detector.IsAWSHost(host)
}

// extractTargetFromConfig prefers the endpoint over the bucket URL.
func extractTargetFromConfig(cfg *config.Config) string {
	if cfg.Endpoint != "" {
		return cfg.Endpoint
	}

	return cfg.BucketURL
}

// extractTargetHost returns the configured target hostname, or an empty string on parse failure.
func extractTargetHost(cfg *config.Config) string {
	target := extractTargetFromConfig(cfg)
	if target == "" {
		return ""
	}

	u, err := detector.ParseTarget(target)
	if err != nil {
		return ""
	}

	return u.Hostname()
}

// isCompatibleProvider identifies providers that use path-style addressing by default.
func isCompatibleProvider(provider contracts.Provider) bool {
	return provider == contracts.ProviderGCS || provider == contracts.ProviderS3Compatible
}

// isPathStyleConfigured combines the explicit setting and provider default.
func isPathStyleConfigured(cfg *config.Config, provider contracts.Provider) bool {
	return cfg.UsePathStyle || isCompatibleProvider(provider)
}

// shouldUsePathStyle also enables path-style addressing for non-AWS target hosts.
func shouldUsePathStyle(cfg *config.Config, provider contracts.Provider) bool {
	if isPathStyleConfigured(cfg, provider) {
		return true
	}

	host := extractTargetHost(cfg)

	return host != "" && !isNativeAWSHost(host)
}

// applyConfiguredPathStyle sets the SDK addressing mode from the resolved configuration.
func applyConfiguredPathStyle(opts *s3.Options, cfg *config.Config, provider contracts.Provider) {
	opts.UsePathStyle = shouldUsePathStyle(cfg, provider)
}
