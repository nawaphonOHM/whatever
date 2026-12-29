package postgres

import (
	"github.com/testcontainers/testcontainers-go"

	internal "github.com/nawaphonOHM/whatever/v3/internal/testcontainers/postgres"
)

func DefaultOptions() *Options { return internal.DefaultOptions() }

func NewOptions(opts ...Option) *Options { return internal.NewOptions(opts...) }

func WithImage(image string) Option { return internal.WithImage(image) }

func WithUsername(username string) Option { return internal.WithUsername(username) }

func WithPassword(password string) Option { return internal.WithPassword(password) }

func WithDatabase(database string) Option { return internal.WithDatabase(database) }

func WithEnv(key, value string) Option { return internal.WithEnv(key, value) }

func WithInitScripts(paths ...string) Option { return internal.WithInitScripts(paths...) }

func WithContainerOptions(opts ...testcontainers.ContainerCustomizer) Option {
	return internal.WithContainerOptions(opts...)
}
