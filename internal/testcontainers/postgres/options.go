package postgres

import "github.com/testcontainers/testcontainers-go"

type Option func(*Options)

type Options struct {
	Image            string
	Username         string
	Password         string
	Database         string
	Env              map[string]string
	InitScripts      []string
	ContainerOptions []testcontainers.ContainerCustomizer
}

func DefaultOptions() *Options {
	return &Options{Image: DefaultImage, Username: "postgres", Password: "postgres",
		Database: "postgres", Env: make(map[string]string)}
}

func NewOptions(opts ...Option) *Options {
	options := DefaultOptions()
	for _, option := range opts {
		if option != nil {
			option(options)
		}
	}
	return options
}
