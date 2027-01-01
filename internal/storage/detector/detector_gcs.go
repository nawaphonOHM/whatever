// This is the text that must appear at the top of source files.

package detector

import (
	"slices"
	"strings"
)

const (
	// gcsRegionalDomain identifies regional endpoint hosts.
	gcsRegionalDomain = "rep.googleapis.com"
	// gcsPSCDomain identifies Private Service Connect endpoint hosts.
	gcsPSCDomain = "p.googleapis.com"
	// gcsRegionalMinLabels includes a bucket, service, and region.
	gcsRegionalMinLabels = 3
	// gcsPSCMinLabels includes a bucket and PSC service label.
	gcsPSCMinLabels = 2
)

var (
	// gcsSuffixPatterns lists accepted service suffixes, including historical spellings.
	gcsSuffixPatterns = []string{
		"storage.googleapis.com",
		"storage.googleapis",
		"stroage.googleapis.com",
		"stroage.googleapis",
		"commondatastorage.googleapis.com",
		"storage.cloud.google.com",
	}
)

// IsGCSHost determines if the hostname matches Google Cloud Storage patterns.
func IsGCSHost(host string) bool {
	h := normalizeHost(host)
	return hasGCSSuffix(h) || isGCSRegionalHost(h) || isGCSPSCHost(h)
}

// isGCSServiceLabel recognizes the supported storage service spellings.
func isGCSServiceLabel(label string) bool {
	return label == "storage" || label == "stroage"
}

// hasGCSPSCPrefix recognizes named PSC service labels.
func hasGCSPSCPrefix(label string) bool {
	return strings.HasPrefix(label, "storage-") || strings.HasPrefix(label, "stroage-")
}

// isGCSPSCLabel recognizes both default and named PSC service labels.
func isGCSPSCLabel(label string) bool {
	return isGCSServiceLabel(label) || hasGCSPSCPrefix(label)
}

// hasGCSSuffix reports whether host ends in an accepted GCS service domain.
func hasGCSSuffix(host string) bool {
	return slices.ContainsFunc(gcsSuffixPatterns, func(pattern string) bool {
		return matchesDomainOrSubdomain(host, pattern)
	})
}

// isGCSRegionalHost matches [bucket.]storage.<region>.rep.googleapis.com.
func isGCSRegionalHost(host string) bool {
	if !matchesDomainOrSubdomain(host, gcsRegionalDomain) {
		return false
	}

	labels := prefixLabels(host, gcsRegionalDomain)

	return len(labels) >= 2 && isGCSServiceLabel(labels[len(labels)-2])
}

// isGCSPSCHost matches [bucket.]storage[-name].p.googleapis.com.
func isGCSPSCHost(host string) bool {
	if !matchesDomainOrSubdomain(host, gcsPSCDomain) {
		return false
	}

	labels := prefixLabels(host, gcsPSCDomain)

	return len(labels) > 0 && isGCSPSCLabel(labels[len(labels)-1])
}

// firstLabel returns the leading DNS label when present.
func firstLabel(labels []string) (string, bool) {
	if len(labels) == 0 {
		return "", false
	}

	return labels[0], true
}

// gcsSuffixOf returns the matching GCS service suffix, if any.
func gcsSuffixOf(host string) (string, bool) {
	idx := slices.IndexFunc(gcsSuffixPatterns, func(suffix string) bool {
		return matchesDomainOrSubdomain(host, suffix)
	})
	if idx < 0 {
		return "", false
	}

	return gcsSuffixPatterns[idx], true
}

// gcsRegionalBucket extracts the bucket label from a regional host.
func gcsRegionalBucket(host string) (string, bool) {
	labels := prefixLabels(host, gcsRegionalDomain)
	if len(labels) < gcsRegionalMinLabels || !isGCSServiceLabel(labels[len(labels)-2]) {
		return "", false
	}

	return labels[0], true
}

// gcsPSCBucket extracts the bucket label from a PSC host.
func gcsPSCBucket(host string) (string, bool) {
	labels := prefixLabels(host, gcsPSCDomain)
	if len(labels) < gcsPSCMinLabels || !isGCSPSCLabel(labels[len(labels)-1]) {
		return "", false
	}

	return labels[0], true
}

// gcsDedicatedBucket extracts a bucket from regional or PSC endpoints.
func gcsDedicatedBucket(host string) (string, bool) {
	if matchesDomainOrSubdomain(host, gcsRegionalDomain) {
		return gcsRegionalBucket(host)
	}

	if matchesDomainOrSubdomain(host, gcsPSCDomain) {
		return gcsPSCBucket(host)
	}

	return "", false
}

// gcsBucketSubdomain extracts a bucket from supported GCS host forms.
func gcsBucketSubdomain(host string) (string, bool) {
	if suffix, ok := gcsSuffixOf(host); ok {
		return firstLabel(prefixLabels(host, suffix))
	}

	return gcsDedicatedBucket(host)
}
