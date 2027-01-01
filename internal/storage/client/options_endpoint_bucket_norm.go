// This is the text that must appear at the top of source files.

package client

import (
	"fmt"
	"net/url"
	"strings"
)

// stripEndpointBucketHost removes a matching bucket subdomain and clears the path.
func stripEndpointBucketHost(u *url.URL, bucket string) bool {
	if stripBucketSubdomain(u, bucket, u.Hostname()) {
		u.Path = ""
		u.RawPath = ""

		return true
	}

	return false
}

// handleEndpointHostSubdomain strips a matching bucket or rejects a conflicting one.
func handleEndpointHostSubdomain(u *url.URL, bucket string) error {
	if stripEndpointBucketHost(u, bucket) {
		return nil
	}

	return checkHostSubdomainMismatch(strings.Split(u.Hostname(), "."), bucket)
}

// normalizeMultiTenantEndpoint removes bucket addressing from a shared service endpoint.
func normalizeMultiTenantEndpoint(endpointURL *url.URL, bucket string) error {
	if bucket == "" {
		return nil
	}

	if stripBucketFromPath(endpointURL, bucket) {
		return nil
	}

	return handleEndpointHostSubdomain(endpointURL, bucket)
}

// checkMultiTenantPathMismatch rejects a nonempty path that did not match the bucket.
func checkMultiTenantPathMismatch(u *url.URL, bucket string) error {
	if strings.Trim(u.Path, pathSep) != "" {
		return fmt.Errorf("bucket %q in configuration does not match bucket in URL path %q", bucket, u.Path)
	}

	return nil
}

// handleBucketURLHostMismatch checks host and path mismatches on shared service hosts.
func handleBucketURLHostMismatch(endpointURL *url.URL, bucket string) error {
	if !isMultiTenantHost(endpointURL.Hostname()) {
		return nil
	}

	err := checkHostSubdomainMismatch(strings.Split(endpointURL.Hostname(), "."), bucket)
	if err != nil {
		return err
	}

	return checkMultiTenantPathMismatch(endpointURL, bucket)
}

// handleBucketURLHost strips a matching bucket subdomain or checks for mismatches.
func handleBucketURLHost(endpointURL *url.URL, bucket string) error {
	if stripBucketSubdomain(endpointURL, bucket, endpointURL.Hostname()) {
		endpointURL.Path = ""
		endpointURL.RawPath = ""

		return nil
	}

	return handleBucketURLHostMismatch(endpointURL, bucket)
}

// handlePathStrippedHostCheck rejects conflicting host buckets after stripping the path.
func handlePathStrippedHostCheck(u *url.URL, bucket string) error {
	if isMultiTenantHost(u.Hostname()) {
		return checkHostSubdomainMismatch(strings.Split(u.Hostname(), "."), bucket)
	}

	return nil
}

// processBucketURLStripping tries path-style addressing before checking the host.
func processBucketURLStripping(u *url.URL, bucket string) error {
	if stripBucketFromPath(u, bucket) {
		return handlePathStrippedHostCheck(u, bucket)
	}

	return handleBucketURLHost(u, bucket)
}

// normalizeBucketURL removes configured bucket addressing when a bucket is specified.
func normalizeBucketURL(u *url.URL, bucket string) error {
	if bucket == "" {
		return nil
	}

	return processBucketURLStripping(u, bucket)
}
