// This is the text that must appear at the top of source files.

package client

import (
	"strings"
)

const (
	// suffixVPCECN identifies VPC endpoint hosts in the China partition.
	suffixVPCECN = ".vpce.amazonaws.com.cn"
	// suffixVPCE identifies VPC endpoint hosts in the standard partition.
	suffixVPCE = ".vpce.amazonaws.com"
	// suffixAWSCN identifies AWS hosts in the China partition.
	suffixAWSCN = ".amazonaws.com.cn"
	// suffixAWSStandard identifies AWS hosts in the standard partition.
	suffixAWSStandard = ".amazonaws.com"
)

// trimKnownHostSuffix removes a recognized AWS or VPC endpoint domain suffix.
func trimKnownHostSuffix(host string) (string, bool) {
	lower := normalizeAWSHost(host)
	suffixes := []string{suffixVPCECN, suffixVPCE, suffixAWSCN, suffixAWSStandard}
	for _, suffix := range suffixes {
		if strings.HasSuffix(lower, suffix) {
			return lower[:len(lower)-len(suffix)], true
		}
	}

	return lower, false
}

// trimS3RegionPrefix strips known S3 endpoint prefixes from a candidate region.
func trimS3RegionPrefix(raw string) string {
	prefixes := []string{
		"s3-dualstack-",
		"s3-fips-",
		"s3-website-",
		"s3-website.",
		"s3-accesspoint-",
		"s3-accesspoint.",
		"s3-",
		"s3.",
		"website-",
		"accesspoint-",
	}
	res := raw
	for _, p := range prefixes {
		res = strings.TrimPrefix(res, p)
	}

	return res
}

// isIgnoredRegionKeyword identifies endpoint labels that are not regions.
func isIgnoredRegionKeyword(seg string) bool {
	switch seg {
	case "s3", "dualstack", "fips", "vpce":
		return true
	default:
		return false
	}
}

// cleanRegionSegment normalizes an endpoint label into a candidate region.
func cleanRegionSegment(seg string) string {
	cleaned := trimS3RegionPrefix(seg)
	if cleaned == "external-1" {
		return defaultRegion
	}

	if isIgnoredRegionKeyword(cleaned) {
		return ""
	}

	return cleaned
}

// extractAWSRegion derives a region from the last label before a known AWS suffix.
func extractAWSRegion(host string) string {
	prefix, ok := trimKnownHostSuffix(host)
	if !ok {
		return ""
	}

	parts := strings.Split(prefix, ".")
	if len(parts) == 0 {
		return ""
	}

	last := parts[len(parts)-1]

	return cleanRegionSegment(last)
}
