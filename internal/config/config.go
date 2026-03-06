package config

import "os"

// Config holds all configuration values loaded from environment variables.
type Config struct {
	TableName           string
	GitHubWebhookSecret string
	ImageBucket         string
	Stage               string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() Config {
	return Config{
		TableName:           envOrDefault("TABLE_NAME", "EventStore-dev"),
		GitHubWebhookSecret: os.Getenv("GITHUB_WEBHOOK_SECRET"),
		ImageBucket:         os.Getenv("IMAGE_BUCKET"),
		Stage:               envOrDefault("STAGE", "dev"),
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
