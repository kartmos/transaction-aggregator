package config

import "os"

type Config struct {
	HTTP HTTPConfig
	PG   PostgresConfig
	JWT  JWTConfig
}

type HTTPConfig struct {
	Addr string
}

type PostgresConfig struct {
	DSN string
}

type JWTConfig struct {
	Secret string
	TTL    string
}

func MustLoad() Config {
	return Config{
		HTTP: HTTPConfig{
			Addr: getEnv("HTTP_ADDR", ":8080"),
		},
		PG: PostgresConfig{
			DSN: getEnv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/transactions?sslmode=disable"),
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "change-me-secret"),
			TTL:    getEnv("JWT_TTL", "24h"),
		},
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
