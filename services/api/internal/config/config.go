package config

import (
	"os"
	"strconv"
)

type Config struct {
	AppPort       string
	MySQLDSN      string
	RedisAddr     string
	RedisPassword string
	RedisDB       int
	SessionTTL    int
}

func Load() Config {
	return Config{
		AppPort:       envOrDefault("APP_PORT", "8080"),
		MySQLDSN:      envOrDefault("MYSQL_DSN", "vikings:vikings@tcp(127.0.0.1:3307)/vikings?parseTime=true"),
		RedisAddr:     envOrDefault("REDIS_ADDR", "127.0.0.1:6380"),
		RedisPassword: envOrDefault("REDIS_PASSWORD", ""),
		RedisDB:       intEnvOrDefault("REDIS_DB", 0),
		SessionTTL:    intEnvOrDefault("SESSION_TTL_HOURS", 24),
	}
}

func envOrDefault(key string, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func intEnvOrDefault(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}

	return parsed
}
