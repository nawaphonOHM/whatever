// This is the text that must appear at the top of source files.

package client

import (
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

// formatRequestChecksumCalc formats the SDK request checksum mode for logs.
func formatRequestChecksumCalc(calc aws.RequestChecksumCalculation) string {
	if calc == aws.RequestChecksumCalculationWhenRequired {
		return "WHEN_REQUIRED"
	}

	return "WHEN_SUPPORTED"
}

// formatResponseChecksumVal formats the SDK response validation mode for logs.
func formatResponseChecksumVal(val aws.ResponseChecksumValidation) string {
	if val == aws.ResponseChecksumValidationWhenRequired {
		return "WHEN_REQUIRED"
	}

	return "WHEN_SUPPORTED"
}

// resolveNonAWSChecksumBehavior describes compatibility changes for non-AWS providers.
func resolveNonAWSChecksumBehavior(
	calc aws.RequestChecksumCalculation,
	provider contracts.Provider,
) string {
	if calc != aws.RequestChecksumCalculationWhenRequired {
		return BehaviorChecksumExplicit
	}

	if provider == contracts.ProviderGCS {
		return BehaviorChecksumSuppressed
	}

	return BehaviorChecksumEnforced
}

// resolveChecksumBehaviorChange describes the effective provider checksum behavior.
func resolveChecksumBehaviorChange(
	calc aws.RequestChecksumCalculation,
	provider contracts.Provider,
) string {
	if provider != contracts.ProviderAWS {
		return resolveNonAWSChecksumBehavior(calc, provider)
	}

	if calc == aws.RequestChecksumCalculationWhenRequired {
		return BehaviorChecksumExplicit
	}

	return BehaviorChecksumStandard
}

// resolvePathStyleBehaviorChange describes how path-style addressing was selected.
func resolvePathStyleBehaviorChange(opts *s3.Options, provider contracts.Provider) string {
	if !opts.UsePathStyle {
		return BehaviorPathStyleStandard
	}

	if provider == contracts.ProviderAWS {
		return BehaviorPathStyleConfigured
	}

	return BehaviorPathStyleEnforced
}
