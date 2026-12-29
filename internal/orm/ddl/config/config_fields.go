package config

// Config contains the core ORM configuration loaded from the environment.
type Config struct {
	Mode string `env:"OHM9996_ORM_DDL_MODE" envDefault:"none"`
}
