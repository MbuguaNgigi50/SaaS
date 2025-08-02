// internal/config/config.go
package config

import (
	"fmt"
	"os"
	"time"
)

type Config struct {
	Environment   string
	Port          string
	DatabaseURL   string
	RedisURL      string
	JWTSecret     string
	JWTExpiry     time.Duration
	RefreshExpiry time.Duration
}

func Load() *Config {
	return &Config{
		Environment:   os.Getenv("ENVIRONMENT"),
		Port:          os.Getenv("PORT"),
		DatabaseURL:   buildDatabaseURL(),
		RedisURL:      buildRedisURL(),
		JWTSecret:     os.Getenv("JWT_SECRET"),
		JWTExpiry:     time.Hour * 24,
		RefreshExpiry: time.Hour * 24 * 7,
	}
}

// buildDatabaseURL constructs the PostgreSQL connection URL from environment variables
func buildDatabaseURL() string {
	// Check if DATABASE_URL is directly provided (for production/Heroku style)
	if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
		return dbURL
	}

	// Build from individual components - all must be provided via .env
	host := os.Getenv("POSTGRES_HOST")
	port := os.Getenv("POSTGRES_EXTERNAL_PORT")
	user := os.Getenv("POSTGRES_USER")
	password := os.Getenv("POSTGRES_PASSWORD")
	dbname := os.Getenv("POSTGRES_DB")
	sslmode := os.Getenv("POSTGRES_SSL_MODE")

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		user, password, host, port, dbname, sslmode)
}

// buildRedisURL constructs the Redis connection URL from environment variables
func buildRedisURL() string {
	// Check if REDIS_URL is directly provided
	if redisURL := os.Getenv("REDIS_URL"); redisURL != "" {
		return redisURL
	}

	// Build from individual components - all from .env
	host := os.Getenv("REDIS_HOST")
	port := os.Getenv("REDIS_EXTERNAL_PORT")
	password := os.Getenv("REDIS_PASSWORD")

	if password != "" {
		return fmt.Sprintf("redis://:%s@%s:%s", password, host, port)
	}
	return fmt.Sprintf("redis://%s:%s", host, port)
}

// getEnv helper function removed - using os.Getenv directly
