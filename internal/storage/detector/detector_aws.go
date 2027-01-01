// This is the text that must appear at the top of source files.

package detector

import (
	"regexp"
	"slices"
	"strings"
)

const (
	// vpceLabel identifies AWS private endpoint labels.
	vpceLabel = "vpce"
	// bucketAlias identifies the optional VPCE bucket service alias.
	bucketAlias = "bucket"
)

var (
	// awsSuffixPatterns contains the supported AWS endpoint DNS suffixes.
	awsSuffixPatterns = []string{"amazonaws.com", "amazonaws.com.cn", "api.aws"}
	// awsRegionLabel recognizes regional labels following an S3 service label.
	awsRegionLabel = regexp.MustCompile(`^[a-z]{2}(-[a-z]+)+-\d+$`)
)

// IsAWSHost determines if hostname matches native AWS S3 endpoints.
func IsAWSHost(host string) bool {
	h := normalizeHost(host)
	suffix, ok := awsSuffixOf(h)
	return ok && endsWithAWSS3Label(prefixLabels(h, suffix))
}

// isAWSS3Label recognizes S3 and S3 Express service labels.
func isAWSS3Label(label string) bool {
	return label == "s3" || strings.HasPrefix(label, "s3-") || strings.HasPrefix(label, "s3express-")
}

// isAWSTailLabel reports whether label may sit between the S3 service label and the AWS suffix.
func isAWSTailLabel(label string) bool {
	switch label {
	case "dualstack", "fips", vpceLabel:
		return true
	default:
		return awsRegionLabel.MatchString(label)
	}
}

// trimAWSTail removes region and endpoint modifiers from the end of labels.
func trimAWSTail(labels []string) []string {
	n := len(labels)
	for n > 0 && isAWSTailLabel(labels[n-1]) {
		n--
	}

	return labels[:n]
}

// endsWithAWSS3Label reports whether the S3 service label is followed only by
// region, dualstack, fips or vpce labels.
func endsWithAWSS3Label(labels []string) bool {
	rest := trimAWSTail(labels)
	return len(rest) > 0 && isAWSS3Label(rest[len(rest)-1])
}

// awsSuffixOf returns the matching AWS DNS suffix, if any.
func awsSuffixOf(host string) (string, bool) {
	idx := slices.IndexFunc(awsSuffixPatterns, func(suffix string) bool {
		return matchesDomainOrSubdomain(host, suffix)
	})
	if idx < 0 {
		return "", false
	}

	return awsSuffixPatterns[idx], true
}

// dropBucketAlias removes the optional bucket alias from a VPCE prefix.
func dropBucketAlias(prefix []string) []string {
	if len(prefix) == 2 && prefix[0] == bucketAlias {
		return prefix[1:]
	}

	return prefix
}

// isVPCEBasePrefix matches the service alias labels of a VPCE endpoint: vpce-x or bucket.vpce-x.
func isVPCEBasePrefix(prefix []string) bool {
	p := dropBucketAlias(prefix)
	return len(p) == 1 && strings.HasPrefix(p[0], vpceLabel)
}

// isVPCEBaseHost reports whether the labels describe a VPCE service endpoint rather than a bucket.
func isVPCEBaseHost(prefix, tail []string) bool {
	return slices.Contains(tail, vpceLabel) && isVPCEBasePrefix(prefix)
}

// splitAWSS3Labels splits labels into the bucket prefix labels and the tail after the S3 service label.
func splitAWSS3Labels(labels []string) (prefix, tail []string, ok bool) {
	rest := trimAWSTail(labels)
	if len(rest) < 2 || !isAWSS3Label(rest[len(rest)-1]) {
		return nil, nil, false
	}

	return rest[:len(rest)-1], labels[len(rest):], true
}

// awsLabelsBucket extracts a bucket label while excluding VPCE service hosts.
func awsLabelsBucket(labels []string) (string, bool) {
	prefix, tail, ok := splitAWSS3Labels(labels)
	if !ok || isVPCEBaseHost(prefix, tail) {
		return "", false
	}

	return prefix[0], true
}

// awsBucketSubdomain extracts the bucket from a native AWS host.
func awsBucketSubdomain(host string) (string, bool) {
	suffix, ok := awsSuffixOf(host)
	if !ok {
		return "", false
	}

	return awsLabelsBucket(prefixLabels(host, suffix))
}
