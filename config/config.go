package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	RedisURL  string
	SentryDSN string
	Secret    string
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	redisURL := buildRedisURL()

	cfg := &Config{
		RedisURL:  redisURL,
		SentryDSN: os.Getenv("SENTRY_DSN"),
		Secret:    os.Getenv("API_SECRET"),
	}

	if cfg.RedisURL == "" {
		return nil, fmt.Errorf("null  REDIS_URL")
	}
	return cfg, nil
}

func buildRedisURL() string {
	host := os.Getenv("REDIS_HOST")
	if host == "" {
		return ""
	}
	port := os.Getenv("REDIS_PORT")
	if port == "" {
		port = "6379"
	}
	user := os.Getenv("REDIS_USERNAME")
	pass := os.Getenv("REDIS_PASSWORD")

	if user != "" && pass != "" {
		// redis://user:pass@host:port/0
		return fmt.Sprintf("redis://%s:%s@%s:%s/0", user, pass, host, port)
	}
	if pass != "" {
		// redis://:pass@host:port/0
		return fmt.Sprintf("redis://:%s@%s:%s/0", pass, host, port)
	}
	// redis://host:port/0
	return fmt.Sprintf("redis://%s:%s/0", host, port)
}
