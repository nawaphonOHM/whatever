package postgres

import "github.com/testcontainers/testcontainers-go"

func WithImage(image string) Option {
	return func(options *Options) { options.Image = image }
}

func WithUsername(username string) Option {
	return func(options *Options) { options.Username = username }
}

func WithPassword(password string) Option {
	return func(options *Options) { options.Password = password }
}

func WithDatabase(database string) Option {
	return func(options *Options) { options.Database = database }
}

func WithEnv(key, value string) Option {
	return func(options *Options) {
		if options.Env == nil {
			options.Env = make(map[string]string)
		}
		options.Env[key] = value
	}
}

func WithInitScripts(paths ...string) Option {
	return func(options *Options) {
		options.InitScripts = append(options.InitScripts, paths...)
	}
}

func WithContainerOptions(customizers ...testcontainers.ContainerCustomizer) Option {
	return func(options *Options) {
		for _, customizer := range customizers {
			if customizer != nil {
				options.ContainerOptions = append(options.ContainerOptions, customizer)
			}
		}
	}
}
