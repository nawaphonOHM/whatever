// This is the text that must appear at the top of source files.

package client

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// compatLogParams contains the effective settings used by compatibility logs.
	compatLogParams struct {
		cfg      *config.Config
		provider contracts.Provider
		opts     *Options
		s3Opts   s3.Options
	}
)

const (
	// BehaviorChecksumSuppressed indicates unsolicited checksum trailers are suppressed for GCS.
	BehaviorChecksumSuppressed = "suppress_unsolicited_trailers_for_gcs"
	// BehaviorChecksumEnforced indicates checksums are enabled only when required for compatibility.
	BehaviorChecksumEnforced = "enforce_when_required_for_compat"
	// BehaviorChecksumExplicit labels checksum modes that differ from provider defaults.
	BehaviorChecksumExplicit = "explicit_checksum_configuration"
	// BehaviorChecksumStandard indicates standard AWS checksum defaults are used.
	BehaviorChecksumStandard = "standard_aws_defaults"
	// BehaviorPathStyleEnforced indicates path-style addressing is enforced for the provider.
	BehaviorPathStyleEnforced = "enforced_path_style_for_provider"
	// BehaviorPathStyleConfigured labels path-style addressing for AWS.
	BehaviorPathStyleConfigured = "configured_path_style"
	// BehaviorPathStyleStandard labels the default virtual-hosted addressing mode.
	BehaviorPathStyleStandard = "standard_virtual_hosted"

	// AuthModeStaticCredentials indicates static credentials are configured.
	AuthModeStaticCredentials = "static_credentials"
	// AuthModeDefaultChain indicates the default credential chain is used.
	AuthModeDefaultChain = "default_credential_chain"
)

// resolveAuthMode identifies whether static credentials are configured.
func resolveAuthMode(cfg *config.Config) string {
	if hasStaticCredentials(cfg) {
		return AuthModeStaticCredentials
	}

	return AuthModeDefaultChain
}

// hasDriverOverrides reports whether SDK driver callbacks were supplied.
func hasDriverOverrides(opts *Options) bool {
	if opts == nil {
		return false
	}

	return len(opts.DriverOptions) > 0
}

// logCompatibilityDiagnostics records effective compatibility settings at debug level.
func logCompatibilityDiagnostics(ctx context.Context, p *compatLogParams) {
	logger := central.DefaultWorker().Logger()
	if !isDebugLoggingEnabled(ctx, p.cfg, logger) {
		return
	}

	logger.DebugContext(ctx, "storage client compatibility configuration",
		"provider", string(p.provider),
		"request_checksum_calculation", formatRequestChecksumCalc(p.s3Opts.RequestChecksumCalculation),
		"response_checksum_validation", formatResponseChecksumVal(p.s3Opts.ResponseChecksumValidation),
		"checksum_behavior_change", resolveChecksumBehaviorChange(p.s3Opts.RequestChecksumCalculation, p.provider),
		"use_path_style", p.s3Opts.UsePathStyle,
		"path_style_behavior_change", resolvePathStyleBehaviorChange(&p.s3Opts, p.provider),
		"disable_log_output_checksum_validation_skipped", p.s3Opts.DisableLogOutputChecksumValidationSkipped,
		"auth_mode", resolveAuthMode(p.cfg),
		"has_driver_overrides", hasDriverOverrides(p.opts),
	)
}

// logClientInitAndCompat emits lifecycle and compatibility initialization records.
func logClientInitAndCompat(ctx context.Context, p *compatLogParams) {
	logInitialization(ctx, &lifecycleLogParams{
		provider: p.provider,
		bucket:   p.cfg.Bucket,
		s3Opts:   p.s3Opts,
	})
	logCompatibilityDiagnostics(ctx, p)
}
