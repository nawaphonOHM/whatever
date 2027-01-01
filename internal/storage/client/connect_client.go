// This is the text that must appear at the top of source files.

package client

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/service/s3"

	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
)

type (
	// s3ClientParams groups the configuration needed to construct an S3 client.
	s3ClientParams struct {
		cfg      *config.Config
		opts     *Options
		provider contracts.Provider
	}
)

// hasStaticCredentials reports whether both static key components are present.
func hasStaticCredentials(cfg *config.Config) bool {
	return cfg != nil && cfg.AccessKeyID != "" && cfg.SecretAccessKey != ""
}

// applyRuntimeBaseEndpoint sets the resolved endpoint when it is available.
func applyRuntimeBaseEndpoint(o *s3.Options, p s3ClientParams) {
	ep, err := resolveEndpointWithError(p.cfg, p.provider)
	if err == nil && ep != nil {
		o.BaseEndpoint = ep
	}
}

// applyRuntimeOptionsSafe applies configured overrides to default-chain options.
func applyRuntimeOptionsSafe(o *s3.Options, p s3ClientParams) {
	applyConfiguredCreds(o, p.cfg)
	applyRuntimeBaseEndpoint(o, p)
	applyConfiguredHTTPClient(o, p.cfg, p.opts)
	applyProviderSettings(o, p.cfg, p.provider)
	p.opts.applyDriver(o)
}

// bindS3Options captures the runtime settings for the SDK options callback.
func bindS3Options(p s3ClientParams) func(*s3.Options) {
	return func(o *s3.Options) {
		applyRuntimeOptionsSafe(o, p)
	}
}

// newStaticS3Client constructs a client using explicitly configured credentials.
func newStaticS3Client(p s3ClientParams) (*s3.Client, error) {
	opts, err := BuildS3Options(p.cfg, p.provider, p.opts)
	if err != nil {
		return nil, err
	}

	return s3.New(opts), nil
}

// newDefaultS3Client loads the AWS default chain before applying overrides.
func newDefaultS3Client(ctx context.Context, p s3ClientParams) (*s3.Client, error) {
	awsCfg, err := loadAWSConfig(ctx, p.cfg, p.opts)
	if err != nil {
		return nil, fmt.Errorf(errLoadAWSConfigFmt, err)
	}

	return s3.NewFromConfig(awsCfg, bindS3Options(p)), nil
}

// newS3Client selects the static-credential or default-chain construction path.
func newS3Client(ctx context.Context, p s3ClientParams) (*s3.Client, error) {
	if hasStaticCredentials(p.cfg) {
		return newStaticS3Client(p)
	}

	return newDefaultS3Client(ctx, p)
}

// presignOptions returns the configured presign callbacks, if any.
func presignOptions(options *Options) []func(*s3.PresignOptions) {
	if options == nil {
		return nil
	}

	return options.PresignOptions
}

// buildClientInstance wraps an S3 client with managed storage settings.
func buildClientInstance(
	ctx context.Context,
	cfg *config.Config,
	provider contracts.Provider,
	options *Options,
) (*Client, error) {
	raw, err := newS3Client(ctx, s3ClientParams{cfg: cfg, provider: provider, opts: options})
	if err != nil {
		return nil, err
	}

	presign := s3.NewPresignClient(raw, presignOptions(options)...)

	return NewClient(ClientParams{
		Raw:            raw,
		Presign:        presign,
		Provider:       provider,
		DefaultBucket:  cfg.Bucket,
		PresignExpiry:  cfg.PresignExpiry,
		RequestTimeout: cfg.RequestTimeout,
		PingTimeout:    cfg.PingTimeout,
	}), nil
}
