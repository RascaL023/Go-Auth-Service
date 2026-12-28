package config

import "fmt"

func Load() (Config, error) {
	appPort, err := envIntOrDefault("APP_PORT", 8080)
	if err != nil {
		return Config{}, wrapError(err)
	}

	dbPort, err := envIntOrDefault("DB_POSTGRES_PORT", 5432)
	if err != nil {
		return Config{}, wrapError(err)
	}

	cfg := Config{
		Server: Server{
			Port: appPort,
		},

		Database: Database{
			Driver: envOrDefault("DB_DRIVER", ""),
			Postgres: Postgres{
				Host:     envOrDefault("DB_POSTGRES_HOST", "localhost"),
				Port:     dbPort,
				Database: envOrDefault("DB_POSTGRES_DATABASE", ""),
				User:     envOrDefault("DB_POSTGRES_USER", ""),
				Password: envOrDefault("DB_POSTGRES_PASSWORD", ""),
				SSLMode:  envOrDefault("DB_POSTGRES_SSLMODE", "disable"),
			},
			SQLite: SQLite{
				Path: envOrDefault("DB_SQLITE_PATH", ""),
			},
		},
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, wrapError(err)
	}

	return cfg, nil
}

func wrapError(err error) error {
	return fmt.Errorf(
		"load configuration: %w",
		err,
	)
}
