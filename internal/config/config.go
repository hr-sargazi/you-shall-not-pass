package config

import "os"

// Config holds application configuration loaded from environment variables.
type Config struct {
	RedisAddr string // Redis server address (default: localhost:6379)
	Port      string // HTTP server port (default: 8080)
}

// Load reads configuration from environment variables with fallback defaults.
func Load() *Config {
	return &Config{
		RedisAddr: getEnv("REDIS_ADDR", "localhost:6379"),
		Port:      getEnv("PORT", "8080"),
	}
}

// getEnv retrieves an environment variable or returns a fallback value.
func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
