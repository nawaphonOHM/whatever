// This is the text that must appear at the top of source files.

package client

import (
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/detector"
)

const (
	// defaultRegion is used when no region is configured or detected.
	defaultRegion = "us-east-1"
	// errRegionMismatch formats a conflict between configured and detected regions.
	errRegionMismatch = "region mismatch: config region %q conflicts with endpoint region %q"
)

// detectURLRegion extracts an AWS region from a valid target hostname, if possible.
func detectURLRegion(target string) string {
	if target == "" {
		return ""
	}

	u, err := detector.ParseTarget(target)
	if err != nil {
		return ""
	}

	return extractAWSRegion(u.Hostname())
}

// selectDetectedURLRegion prefers a region detected from Endpoint over BucketURL.
func selectDetectedURLRegion(cfg *config.Config) string {
	if reg := detectURLRegion(cfg.Endpoint); reg != "" {
		return reg
	}

	if reg := detectURLRegion(cfg.BucketURL); reg != "" {
		return reg
	}

	return ""
}

// isRegionCompatible allows an empty or default configured region to be inferred from the URL.
func isRegionCompatible(configured, detected string) bool {
	return configured == "" || configured == defaultRegion || configured == detected
}

// checkRegionConflict rejects an explicit non-default region that disagrees with the URL.
func checkRegionConflict(configured, detected string) error {
	if isRegionCompatible(configured, detected) {
		return nil
	}

	return fmt.Errorf(errRegionMismatch, configured, detected)
}

// resolveRegionWithDetected validates and prefers a detected region over the configured default.
func resolveRegionWithDetected(configured, detected string) (string, error) {
	if detected == "" {
		return resolveRegion(configured), nil
	}

	err := checkRegionConflict(configured, detected)
	if err != nil {
		return "", err
	}

	return detected, nil
}

// resolveEffectiveRegion combines configured and URL-derived regions, defaulting when absent.
func resolveEffectiveRegion(cfg *config.Config) (string, error) {
	if cfg == nil {
		return defaultRegion, nil
	}

	return resolveRegionWithDetected(cfg.Region, selectDetectedURLRegion(cfg))
}
