// This is the text that must appear at the top of source files.

package client

import (
	"context"
	"fmt"

	"github.com/nawaphonOHM/whatever/v3/internal/logging/callstack"
	_ "github.com/nawaphonOHM/whatever/v3/internal/logging/core" // side-effect: eagerly initialize structured logging
	"github.com/nawaphonOHM/whatever/v3/internal/storage/config"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/contracts"
	"github.com/nawaphonOHM/whatever/v3/internal/storage/detector"
)

const (
	// errInvalidConfigFormat wraps validation and runtime resolution errors.
	errInvalidConfigFormat = "invalid storage config: %w"
	// errDetectProviderFormat identifies provider detection failures.
	errDetectProviderFormat = "failed to detect storage provider: %w"
)

var (
	// Compile-time assertion that Client implements contracts.Storage.
	_ contracts.Storage = (*Client)(nil)
)

// Connect loads storage configuration from environment variables (OHM9996_STORAGE_*),
// establishes an S3 client, optionally probes bucket connectivity, and returns a managed Client.
func Connect(ctx context.Context, opts ...Option) (*Client, error) {
	fn := callstack.DecorateContextFunc("Connect", func(ctx context.Context) (*Client, error) {
		cfg, err := config.LoadConfigContext(ctx)
		if err != nil {
			return nil, err
		}

		return ConnectWithConfig(ctx, cfg, opts...)
	})

	return fn(ctx)
}

// ConnectWithConfig initializes a managed storage Client using the provided Config and Options.
func ConnectWithConfig(ctx context.Context, cfg *config.Config, opts ...Option) (*Client, error) {
	fn := callstack.DecorateContextFunc("ConnectWithConfig", func(ctx context.Context) (*Client, error) {
		detection, err := resolveAndLogDetection(ctx, cfg)
		if err != nil {
			return nil, err
		}

		err = validateConfig(cfg, detection.Provider)
		if err != nil {
			return nil, err
		}

		return initAndProbeClient(ctx, cfg, detection.Provider, opts...)
	})

	return fn(ctx)
}

// resolveAndLogDetection detects the provider and emits diagnostic details.
func resolveAndLogDetection(ctx context.Context, cfg *config.Config) (detector.Detection, error) {
	if cfg == nil {
		return detector.Detection{}, contracts.ErrNilConfig
	}

	detection, err := detector.Detect(cfg.Endpoint, cfg.BucketURL)
	if err != nil {
		return detector.Detection{}, fmt.Errorf(errDetectProviderFormat, err)
	}

	logDetectionDiagnostics(ctx, cfg, detection)

	return detection, nil
}

// initAndProbeClient constructs the client, logs its settings and optionally probes its bucket.
func initAndProbeClient(
	ctx context.Context,
	cfg *config.Config,
	provider contracts.Provider,
	opts ...Option,
) (*Client, error) {
	options := NewOptions(opts...)

	client, err := buildClientInstance(ctx, cfg, provider, options)
	if err != nil {
		return nil, err
	}

	s3Opts := client.RawClient().Options()
	logClientInitAndCompat(ctx, &compatLogParams{
		cfg:      cfg,
		provider: provider,
		opts:     options,
		s3Opts:   s3Opts,
	})

	err = maybeProbeStartup(ctx, client, options)
	if err != nil {
		return nil, err
	}

	logStartupComplete(ctx, &lifecycleLogParams{
		provider: provider,
		bucket:   cfg.Bucket,
		s3Opts:   s3Opts,
	})

	return client, nil
}
