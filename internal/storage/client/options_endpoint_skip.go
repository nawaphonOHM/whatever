// This is the text that must appear at the top of source files.

package client

import (
	"net/url"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

const (
	// labelS3 is the standard S3 service label.
	labelS3 = "s3"
	// labelS3Prefix identifies hyphenated S3 service labels.
	labelS3Prefix = "s3-"
	// hostS3Global is the global S3 service hostname.
	hostS3Global = "s3.amazonaws.com"
	// maxPrefixParts is the longest supported standard S3 hostname prefix.
	maxPrefixParts = 3
)

// normalizeAWSHost ignores hostname case and a trailing DNS root dot.
func normalizeAWSHost(host string) string {
	return strings.ToLower(strings.TrimSuffix(host, "."))
}

// hasNonStandardAWSHostKeywords identifies hosts that must retain their explicit endpoint.
func hasNonStandardAWSHostKeywords(lower string) bool {
	return strings.Contains(lower, ".vpce.") ||
		strings.Contains(lower, "fips") ||
		strings.Contains(lower, "dualstack")
}

// isS3Label recognizes the S3 service label and its hyphenated forms.
func isS3Label(label string) bool {
	return label == labelS3 || strings.HasPrefix(label, labelS3Prefix)
}

// isStandardPart1 matches a one-label S3 service prefix.
func isStandardPart1(parts []string) bool {
	return len(parts) == 1 && isS3Label(parts[0])
}

// isStandardPart2 matches supported two-label S3 service prefixes.
func isStandardPart2(parts []string) bool {
	return len(parts) == 2 && (parts[0] == labelS3 || isS3Label(parts[1]))
}

// isStandardPart3 matches a three-label prefix with S3 in its middle position.
func isStandardPart3(parts []string) bool {
	return len(parts) == maxPrefixParts && isS3Label(parts[1])
}

// isStandardAWSS3PrefixParts checks the supported prefix shapes.
func isStandardAWSS3PrefixParts(parts []string) bool {
	if isStandardPart1(parts) || isStandardPart2(parts) {
		return true
	}

	return isStandardPart3(parts)
}

// matchesAWSStandardSuffix checks for the standard AWS domain or global S3 host.
func matchesAWSStandardSuffix(lower string) bool {
	return lower == hostS3Global || strings.HasSuffix(lower, suffixAWSStandard)
}

// isStandardAWSS3Host excludes special endpoints before checking the host's S3 prefix.
func isStandardAWSS3Host(host string) bool {
	lower := normalizeAWSHost(host)
	if !matchesAWSStandardSuffix(lower) || hasNonStandardAWSHostKeywords(lower) {
		return false
	}

	prefix := strings.TrimSuffix(lower, suffixAWSStandard)
	parts := strings.Split(prefix, ".")

	return isStandardAWSS3PrefixParts(parts)
}

// hasDefaultHTTPSOrigin requires HTTPS with no explicit port or meaningful path.
func hasDefaultHTTPSOrigin(u *url.URL) bool {
	if strings.ToLower(u.Scheme) != "https" || u.Port() != "" {
		return false
	}

	return strings.Trim(u.Path, "/") == ""
}

// isStandardAWSS3Endpoint checks whether the SDK can resolve this AWS endpoint itself.
func isStandardAWSS3Endpoint(endpoint string) bool {
	u, err := url.Parse(endpoint)
	if err != nil || !hasDefaultHTTPSOrigin(u) {
		return false
	}

	return isStandardAWSS3Host(u.Hostname())
}

// shouldSkipAWSBaseEndpoint avoids overriding SDK endpoint resolution for standard AWS hosts.
func shouldSkipAWSBaseEndpoint(provider contracts.Provider, endpoint string) bool {
	if provider != contracts.ProviderAWS {
		return false
	}

	return isStandardAWSS3Endpoint(endpoint)
}

// finalizeEndpoint omits standard AWS endpoints and preserves other resolved targets.
func finalizeEndpoint(formatted *string, provider contracts.Provider) *string {
	if formatted == nil {
		return nil
	}

	if shouldSkipAWSBaseEndpoint(provider, *formatted) {
		return nil
	}

	return formatted
}
