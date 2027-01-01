// This is the text that must appear at the top of source files.

package client

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/central"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// lifecycleLogParams contains the client settings shared by lifecycle records.
	lifecycleLogParams struct {
		provider contracts.Provider
		bucket   string
		s3Opts   s3.Options
	}
)

// validateConfigSettings checks that the supplied configuration is valid.
func validateConfigSettings(cfg *config.Config) error {
	if cfg == nil {
		return contracts.ErrNilConfig
	}

	err := cfg.Validate()
	if err != nil {
		return fmt.Errorf(errInvalidConfigFormat, err)
	}

	return nil
}

// resolveConfigRuntime validates and resolves the effective region and endpoint.
func resolveConfigRuntime(cfg *config.Config, provider contracts.Provider) (string, *string, error) {
	region, regErr := resolveEffectiveRegion(cfg)
	if regErr != nil {
		return "", nil, fmt.Errorf(errInvalidConfigFormat, regErr)
	}

	ep, epErr := resolveEndpointWithError(cfg, provider)
	if epErr != nil {
		return "", nil, fmt.Errorf(errInvalidConfigFormat, epErr)
	}

	return region, ep, nil
}

// validateConfig checks both configuration settings and runtime resolution.
func validateConfig(cfg *config.Config, provider contracts.Provider) error {
	err := validateConfigSettings(cfg)
	if err != nil {
		return err
	}

	_, _, err = resolveConfigRuntime(cfg, provider)

	return err
}

// formatEffectiveChecksumMode formats the request checksum mode for lifecycle logs.
func formatEffectiveChecksumMode(calc aws.RequestChecksumCalculation) string {
	if calc == aws.RequestChecksumCalculationWhenRequired {
		return "when_required"
	}

	return "when_supported"
}

// logLifecycleInfo emits a lifecycle record with the effective client settings.
func logLifecycleInfo(
	ctx context.Context,
	msg string,
	p *lifecycleLogParams,
) {
	// False positive: borrowing the central worker singleton for logging is leak-free and safe;
	// proof: TestDefaultWorker_SingletonResourceProof in worker_singleton_proof_test.go.
	central.DefaultWorker().Logger().InfoContext(ctx, msg,
		"provider", string(p.provider),
		"bucket", p.bucket,
		"region", p.s3Opts.Region,
		"endpoint", formatLoggedEndpoint(p.s3Opts.BaseEndpoint),
		"use_path_style", p.s3Opts.UsePathStyle,
		"checksum_mode", formatEffectiveChecksumMode(p.s3Opts.RequestChecksumCalculation),
	)
}

// logInitialization records the effective settings at initialization.
func logInitialization(ctx context.Context, p *lifecycleLogParams) {
	logLifecycleInfo(ctx, "initializing storage client", p)
}

// logStartupComplete records the effective settings after startup succeeds.
func logStartupComplete(ctx context.Context, p *lifecycleLogParams) {
	logLifecycleInfo(ctx, "storage client initialization complete", p)
}
