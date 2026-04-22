package config

import (
	"os"
	"strconv"
)

type Config struct {
	AppPort        string
	AppBaseURL     string
	MySQLDSN       string
	RedisAddr      string
	RedisPassword  string
	RedisDB        int
	AccessTTLHours int
	RefreshTTLDays int
	UploadDir      string
}

func Load() Config {
	return Config{
		AppPort:        envOrDefault("APP_PORT", "8080"),
		AppBaseURL:     envOrDefault("APP_BASE_URL", "http://localhost:8080"),
		MySQLDSN:       envOrDefault("MYSQL_DSN", "vikings:vikings@tcp(127.0.0.1:3307)/vikings?charset=utf8mb4&parseTime=true&loc=Local"),
		RedisAddr:      envOrDefault("REDIS_ADDR", "127.0.0.1:6380"),
		RedisPassword:  envOrDefault("REDIS_PASSWORD", ""),
		RedisDB:        intEnvOrDefault("REDIS_DB", 0),
		AccessTTLHours: intEnvOrDefault("ACCESS_TTL_HOURS", 24),
		RefreshTTLDays: intEnvOrDefault("REFRESH_TTL_DAYS", 7),
		UploadDir:      envOrDefault("UPLOAD_DIR", "./uploads"),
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
