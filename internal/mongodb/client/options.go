// This is the text that must appear at the top of source files.

package client

import (
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/nawaphonOHM/whatever/v3/internal/mongodb/config"
)

type (
	// Option defines a functional option for customizing internal MongoDB client options.
	Option func(*Options)

	// Options holds internal driver configuration options.
	Options struct {
		// DriverOptions contains the raw options to merge into the MongoDB driver configuration.
		DriverOptions []*options.ClientOptions
	}
)

// NewOptions creates an Options struct by evaluating internal functional
// options.
func NewOptions(opts ...Option) *Options {
	result := &Options{}
	for _, opt := range opts {
		if opt != nil {
			opt(result)
		}
	}

	return result
}

// WithDriverOptions appends raw mongo-driver ClientOptions internally.
func WithDriverOptions(opts ...*options.ClientOptions) Option {
	return func(o *Options) {
		for _, opt := range opts {
			if opt != nil {
				o.DriverOptions = append(o.DriverOptions, opt)
			}
		}
	}
}

// BuildClientOptionsWithTLS creates official mongo-driver ClientOptions from
// Config with explicit TLS setting and merges any additional driver options.
func BuildClientOptionsWithTLS(
	cfg *config.Config,
	enableTLS bool,
	extraOpts ...*options.ClientOptions,
) *options.ClientOptions {
	resolved := resolveConfig(cfg)
	opts := options.Client().
		ApplyURI(resolved.BuildURI(enableTLS)).
		SetConnectTimeout(resolved.ConnectTimeout).
		SetServerSelectionTimeout(resolved.ServerSelectionTimeout).
		SetTimeout(resolved.SocketTimeout).
		SetMaxConnIdleTime(resolved.MaxConnIdleTime).
		SetMaxPoolSize(resolved.MaxPoolSize).
		SetMinPoolSize(resolved.MinPoolSize)

	applyFirestoreOptions(opts, resolved)
	applyAppOptions(opts, resolved)

	return applyExtraOptions(opts, extraOpts)
}

// BuildClientOptions creates official mongo-driver ClientOptions from Config
// with TLS disabled by default (or enabled if Firestore) and merges any additional driver options.
func BuildClientOptions(
	cfg *config.Config,
	extraOpts ...*options.ClientOptions,
) *options.ClientOptions {
	return BuildClientOptionsWithTLS(cfg, resolveDefaultTLS(cfg), extraOpts...)
}

// applyExtraOptions merges additional driver options if provided.
func applyExtraOptions(
	opts *options.ClientOptions,
	extraOpts []*options.ClientOptions,
) *options.ClientOptions {
	if len(extraOpts) == 0 {
		return opts
	}

	allOpts := append([]*options.ClientOptions{opts}, extraOpts...)

	return options.MergeClientOptions(allOpts...)
}

func applyFirestoreOptions(opts *options.ClientOptions, c *config.Config) {
	if c.IsFirestore() {
		opts.SetLoadBalanced(true).
			SetRetryWrites(false)
	}
}

func applyAppOptions(opts *options.ClientOptions, c *config.Config) {
	if c.AppName != "" {
		opts.SetAppName(c.AppName)
	}
}

func resolveConfig(cfg *config.Config) *config.Config {
	if cfg == nil {
		return config.DefaultConfig()
	}

	return cfg
}

func resolveDefaultTLS(cfg *config.Config) bool {
	return cfg != nil && cfg.IsFirestore()
}
