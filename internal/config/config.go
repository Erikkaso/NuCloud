package config

import (
	"errors"
	"os"
)

type Config struct {
	HTTPAddr            string
	SecretKey           string
	DatabaseURL         string
	GitLabPipelineToken string
	GitLabProjectID     string
}

func Load() (*Config, error) {
	httpAddr := os.Getenv("HTTP_ADDR")
	if httpAddr == "" {
		httpAddr = ":8080"
	}

	cfg := &Config{
		HTTPAddr:            httpAddr,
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
