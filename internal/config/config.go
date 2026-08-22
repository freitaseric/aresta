package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	Environment string
	HTTP        HTTPConfig
	Database    DatabaseConfig
}

type HTTPConfig struct {
	Addr              string
	ReadHeaderTimeout time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
}

type DatabaseConfig struct {
	URL            string
	ConnectTimeout time.Duration
}

func Load() (Config, error) {
	readHeaderTimeout, err := durationEnv(
		"ARESTA_HTTP_READ_HEADER_TIMEOUT",
		5*time.Second,
	)
	if err != nil {
		return Config{}, err
	}

	idleTimeout, err := durationEnv(
		"ARESTA_HTTP_IDLE_TIMEOUT",
		60*time.Second,
	)
	if err != nil {
		return Config{}, err
	}

	shutdownTimeout, err := durationEnv(
		"ARESTA_SHUTDOWN_TIMEOUT",
		10*time.Second,
	)
	if err != nil {
		return Config{}, err
	}

	databaseConnectTimeout, err := durationEnv(
		"ARESTA_DATABASE_CONNECT_TIMEOUT",
		5*time.Second,
	)
	if err != nil {
		return Config{}, err
	}

	return Config{
		Environment: env(
			"ARESTA_ENV",
			"development",
		),

		HTTP: HTTPConfig{
			Addr: env(
				"ARESTA_HTTP_ADDR",
				"127.0.0.1:8080",
			),

			ReadHeaderTimeout: readHeaderTimeout,
			IdleTimeout:       idleTimeout,
			ShutdownTimeout:   shutdownTimeout,
		},

		Database: DatabaseConfig{
			URL: env(
				"ARESTA_DATABASE_URL",
				"postgres://aresta:aresta_dev@127.0.0.1:5432/aresta?sslmode=disable",
			),

			ConnectTimeout: databaseConnectTimeout,
		},
	}, nil
}

func env(key, fallback string) string {
	value, exists := os.LookupEnv(key)

	if !exists || value == "" {
		return fallback
	}

	return value
}

func durationEnv(key string, fallback time.Duration) (time.Duration, error) {
	value, exists := os.LookupEnv(key)

	if !exists || value == "" {
		return fallback, nil
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf(
			"invalid duration for %s: %w",
			key,
			err,
		)
	}

	return duration, nil
}
