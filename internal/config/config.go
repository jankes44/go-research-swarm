package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	OpenAIAPIKey      string
	AnthropicAPIKey   string
	DefaultProvider   string
	WebSearchProvider string
}

func Load() (*Config, error) {
	// Try to load from .env file
	_ = godotenv.Load()

	cfg := &Config{
		OpenAIAPIKey:      os.Getenv("OPENAI_API_KEY"),
		AnthropicAPIKey:   os.Getenv("ANTHROPIC_API_KEY"),
		DefaultProvider:   getEnv("LLM_PROVIDER", "openai"),
		WebSearchProvider: getEnv("WEB_SEARCH_PROVIDER", "duckduckgo"),
	}

	// Validate required keys based on provider
	if cfg.DefaultProvider == "openai" && cfg.OpenAIAPIKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY not set")
	}
	if cfg.DefaultProvider == "anthropic" && cfg.AnthropicAPIKey == "" {
		return nil, fmt.Errorf("ANTHROPIC_API_KEY not set")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
