// This is the text that must appear at the top of source files.

package client

import (
	"net/http"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

// BuildS3Options constructs AWS SDK v2 S3 options from configuration and functional options.
func BuildS3Options(cfg *config.Config, provider contracts.Provider, opts *Options) (s3.Options, error) {
	var s3Opts s3.Options

	err := applyS3RuntimeOptions(&s3Opts, cfg, provider, opts)
	if err != nil {
		return s3.Options{}, err
	}

	return s3Opts, nil
}

// resolveCredentials uses static credentials only when both key components are configured.
func resolveCredentials(cfg *config.Config) aws.CredentialsProvider {
	if cfg.AccessKeyID != "" && cfg.SecretAccessKey != "" {
		return credentials.NewStaticCredentialsProvider(cfg.AccessKeyID, cfg.SecretAccessKey, cfg.SessionToken)
	}

	return nil
}

// resolveOptionsHTTPClient returns the explicitly supplied client, if any.
func resolveOptionsHTTPClient(opts *Options) *http.Client {
	if opts != nil {
		return opts.HTTPClient
	}

	return nil
}

// resolveHTTPClient prefers the supplied client over a timeout-configured transport.
func resolveHTTPClient(cfg *config.Config, opts *Options) aws.HTTPClient {
	if client := resolveOptionsHTTPClient(opts); client != nil {
		return client
	}

	return newTransportClient(cfg.ConnectTimeout)
}

// resolveRegion substitutes the default region when none was configured.
func resolveRegion(region string) string {
	if region != "" {
		return region
	}

	return defaultRegion
}

// applyConfiguredCreds replaces the SDK credential provider when static keys are configured.
func applyConfiguredCreds(opts *s3.Options, cfg *config.Config) {
	if creds := resolveCredentials(cfg); creds != nil {
		opts.Credentials = creds
	}
}

// applyConfiguredHTTPClient installs a custom or timeout-configured HTTP client when available.
func applyConfiguredHTTPClient(opts *s3.Options, cfg *config.Config, clientOpts *Options) {
	if client := resolveHTTPClient(cfg, clientOpts); client != nil {
		opts.HTTPClient = client
	}
}

// applyConfiguredBaseEndpoint validates and installs the resolved provider endpoint.
func applyConfiguredBaseEndpoint(o *s3.Options, cfg *config.Config, provider contracts.Provider) error {
	ep, err := resolveEndpointWithError(cfg, provider)
	if err != nil {
		return err
	}

	if ep != nil {
		o.BaseEndpoint = ep
	}

	return nil
}

// applyRuntimeConfigSettings installs the resolved credentials and HTTP transport.
func applyRuntimeConfigSettings(o *s3.Options, cfg *config.Config, opts *Options) {
	applyConfiguredCreds(o, cfg)
	applyConfiguredHTTPClient(o, cfg, opts)
}

// applyS3RuntimeOptions resolves region and endpoint before applying provider and caller overrides.
func applyS3RuntimeOptions(s3Opts *s3.Options, cfg *config.Config, provider contracts.Provider, opts *Options) error {
	reg, err := resolveEffectiveRegion(cfg)
	if err != nil {
		return err
	}

	s3Opts.Region = reg
	applyRuntimeConfigSettings(s3Opts, cfg, opts)

	err = applyConfiguredBaseEndpoint(s3Opts, cfg, provider)
	if err != nil {
		return err
	}

	applyProviderSettings(s3Opts, cfg, provider)
	opts.applyDriver(s3Opts)

	return nil
}
