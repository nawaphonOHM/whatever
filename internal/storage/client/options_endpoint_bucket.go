package client

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/detector"
)

const (
	// pathSep separates URL path segments.
	pathSep = "/"
)

var (
	// ErrBucketHostMismatch identifies a bucket configuration that conflicts with the URL host.
	ErrBucketHostMismatch = errors.New("does not match bucket")
	// ErrBucketPathMismatch identifies a bucket configuration that conflicts with the URL path.
	ErrBucketPathMismatch = errors.New("does not match bucket in URL path")
)

// joinHostPort preserves a bare host when no port was supplied.
func joinHostPort(host, port string) string {
	if port == "" {
		return host
	}

	return net.JoinHostPort(host, port)
}

// isMultiTenantHost identifies shared AWS and GCS service hosts.
func isMultiTenantHost(host string) bool {
	return detector.IsGCSHost(host) || detector.IsAWSHost(host)
}

// checkHostSubdomainMismatch rejects a host containing a different bucket name.
func checkHostSubdomainMismatch(parts []string, bucket string) error {
	subdomain, hasBucket := detector.BucketSubdomain(strings.Join(parts, "."))
	if hasBucket && !strings.EqualFold(subdomain, bucket) {
		return fmt.Errorf("bucket %q in configuration %w %q in URL", bucket, ErrBucketHostMismatch, subdomain)
	}

	return nil
}

// hasBucketHostPrefix compares a bucket prefix case-insensitively with a hostname.
func hasBucketHostPrefix(hostname, prefix string) bool {
	if len(hostname) <= len(prefix) {
		return false
	}

	return strings.EqualFold(hostname[:len(prefix)], prefix)
}

// stripBucketSubdomain removes the configured bucket prefix while preserving the port.
func stripBucketSubdomain(endpointURL *url.URL, bucket, hostname string) bool {
	if bucket == "" {
		return false
	}

	prefix := bucket + "."
	if !hasBucketHostPrefix(hostname, prefix) {
		return false
	}

	remainder := hostname[len(prefix):]

	endpointURL.Host = joinHostPort(remainder, endpointURL.Port())

	return true
}

// findBucketIndexInSegments returns the first matching path segment, or -1.
func findBucketIndexInSegments(segments []string, bucket string) int {
	for i, seg := range segments {
		if seg == bucket {
			return i
		}
	}

	return -1
}

// applyPrefixSegments keeps the path before the bucket and clears its encoded form.
func applyPrefixSegments(endpointURL *url.URL, segments []string, idx int) {
	prefixSegments := segments[:idx]
	if len(prefixSegments) == 0 {
		endpointURL.Path = ""
	} else {
		endpointURL.Path = pathSep + strings.Join(prefixSegments, pathSep)
	}

	endpointURL.RawPath = ""
}

// stripBucketFromPath removes the bucket segment and any path following it.
func stripBucketFromPath(endpointURL *url.URL, bucket string) bool {
	trimmed := strings.Trim(endpointURL.Path, pathSep)
	if trimmed == "" {
		endpointURL.Path = ""
		return false
	}

	segments := strings.Split(trimmed, pathSep)
	idx := findBucketIndexInSegments(segments, bucket)
	if idx >= 0 {
		applyPrefixSegments(endpointURL, segments, idx)

		return true
	}

	return false
}
