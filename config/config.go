package config

import (
	"errors"
	"os"
)

const (
	Version = "0.0.1-SNAPSHOT"

	ApiUrl    = "https://api.groq.com/openai/v1/chat/completions"
	Model     = "llama-3.3-70b-versatile"
	MaxTokens = 1500
)

type Config struct {
	APIKey string
}

func Load() (*Config, error) {
	key := os.Getenv("GROQ_API_KEY")
	if key == "" {
		return nil, errors.New("missing required environment variable: GROQ_API_KEY")
	}

	return &Config{APIKey: key}, nil
}
