// This is the text that must appear at the top of source files.

package client

import (
	"net"
	"net/url"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/aws"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/detector"
)

// formatTargetURL adds the configured port only when the URL has none.
func formatTargetURL(u *url.URL, port int) string {
	if port > 0 && u.Port() == "" {
		u.Host = net.JoinHostPort(u.Hostname(), strconv.Itoa(port))
	}

	return u.String()
}

// applyInsecureScheme switches to HTTP when either insecure option is enabled.
func applyInsecureScheme(u *url.URL, cfg *config.Config) {
	if isInsecure(cfg) {
		u.Scheme = "http"
	}
}

// isInsecure reports whether the configuration disables TLS.
func isInsecure(cfg *config.Config) bool {
	return cfg.Insecure || cfg.DisableSSL
}

// normalizeEndpointTargetHost removes bucket addressing only on shared provider hosts.
func normalizeEndpointTargetHost(u *url.URL, bucket string) error {
	if isMultiTenantHost(u.Hostname()) {
		return normalizeMultiTenantEndpoint(u, bucket)
	}

	return nil
}

// parseEndpointURL parses and sanitizes an endpoint before normalizing its bucket addressing.
func parseEndpointURL(target, bucket string, cfg *config.Config) (*url.URL, error) {
	u, err := detector.ParseTarget(target)
	if err != nil {
		return nil, err
	}

	u.User = nil
	applyInsecureScheme(u, cfg)

	err = normalizeEndpointTargetHost(u, bucket)
	if err != nil {
		return nil, err
	}

	return u, nil
}

// parseBucketURL parses and sanitizes a bucket URL before normalizing its bucket addressing.
func parseBucketURL(target, bucket string, cfg *config.Config) (*url.URL, error) {
	u, err := detector.ParseTarget(target)
	if err != nil {
		return nil, err
	}

	u.User = nil
	applyInsecureScheme(u, cfg)

	err = normalizeBucketURL(u, bucket)
	if err != nil {
		return nil, err
	}

	return u, nil
}

// defaultProviderEndpoint supplies the GCS endpoint when no explicit target exists.
func defaultProviderEndpoint(provider contracts.Provider) *string {
	if provider == contracts.ProviderGCS {
		return aws.String("https://storage.googleapis.com")
	}

	return nil
}

// finalizeEndpointURL resolves an explicitly configured endpoint.
func finalizeEndpointURL(cfg *config.Config, provider contracts.Provider) (*string, error) {
	u, err := parseEndpointURL(cfg.Endpoint, cfg.Bucket, cfg)
	if err != nil {
		return nil, err
	}

	formatted := aws.String(formatTargetURL(u, cfg.Port))

	return finalizeEndpoint(formatted, provider), nil
}

// finalizeBucketURL resolves the endpoint from a configured bucket URL.
func finalizeBucketURL(cfg *config.Config, provider contracts.Provider) (*string, error) {
	u, err := parseBucketURL(cfg.BucketURL, cfg.Bucket, cfg)
	if err != nil {
		return nil, err
	}

	formatted := aws.String(formatTargetURL(u, cfg.Port))

	return finalizeEndpoint(formatted, provider), nil
}

// resolveEndpointWithError prefers Endpoint, then BucketURL, then a provider default.
func resolveEndpointWithError(cfg *config.Config, provider contracts.Provider) (*string, error) {
	if cfg.Endpoint != "" {
		return finalizeEndpointURL(cfg, provider)
	}

	if cfg.BucketURL != "" {
		return finalizeBucketURL(cfg, provider)
	}

	return defaultProviderEndpoint(provider), nil
}
