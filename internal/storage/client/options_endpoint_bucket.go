// This is the text that must appear at the top of source files.

package client

import (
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
		return fmt.Errorf("bucket %q in configuration does not match bucket %q in URL", bucket, subdomain)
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
func stripBucketSubdomain(u *url.URL, bucket, hostname string) bool {
	if bucket == "" {
		return false
	}

	prefix := bucket + "."
	if !hasBucketHostPrefix(hostname, prefix) {
		return false
	}

	remainder := hostname[len(prefix):]

	u.Host = joinHostPort(remainder, u.Port())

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
func applyPrefixSegments(u *url.URL, segments []string, idx int) {
	prefixSegments := segments[:idx]
	if len(prefixSegments) == 0 {
		u.Path = ""
	} else {
		u.Path = pathSep + strings.Join(prefixSegments, pathSep)
	}

	u.RawPath = ""
}

// checkStrippedOrError treats either a successful strip or an error as a completed operation.
func checkStrippedOrError(stripped bool, err error) (bool, error) {
	if err != nil {
		return true, err
	}

	return stripped, nil
}

// stripBucketFromPath removes the bucket segment and any path following it.
func stripBucketFromPath(u *url.URL, bucket string) (bool, error) {
	trimmed := strings.Trim(u.Path, pathSep)
	if trimmed == "" {
		u.Path = ""
		return false, nil
	}

	segments := strings.Split(trimmed, pathSep)
	idx := findBucketIndexInSegments(segments, bucket)
	if idx >= 0 {
		applyPrefixSegments(u, segments, idx)

		return true, nil
	}

	return false, nil
}
