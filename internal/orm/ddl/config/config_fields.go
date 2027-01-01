// This is the text that must appear at the top of source files.

package config

type (
	// Config contains the core ORM configuration loaded from the environment.
	Config struct {
		Mode string `env:"OHM9996_ORM_DDL_MODE" envDefault:"none"`
	}
)
