package config

import (
	"errors"
	"os"
)

type Config struct {
	SecretKey           string
	DatabaseURL         string
	GitLabPipelineToken string
	GitLabProjectID     string
}

func Load() (*Config, error) {
	cfg := &Config{
		SecretKey:           os.Getenv("SECRET_KEY"),
		DatabaseURL:         os.Getenv("DB_URL"),
		GitLabPipelineToken: os.Getenv("GITLAB_PIPELINE_TOKEN"),
		GitLabProjectID:     os.Getenv("PROJECT_ID"),
	}

	if cfg.DatabaseURL == "" {
		return nil, errors.New("DB_URL não definida")
	}

	if len(cfg.SecretKey) < 32 {
		return nil, errors.New("SECRET_KEY precisa de pelo menos 32 bytes")
	}

	return cfg, nil
}
