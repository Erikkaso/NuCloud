package configs

import (
	"errors"
	"os"
)

type Settings struct {
	SECRET_KEY            string
	DB_URL                string
	GITLAB_CLIENT_TOKEN   string
	GITLAB_PIPELINE_TOKEN string
	PROJECT_ID            string
}

func Load() (*Settings, error) {
	s := &Settings{
		SECRET_KEY:            os.Getenv("SECRET_KEY"),
		DB_URL:                os.Getenv("DB_URL"),
		GITLAB_CLIENT_TOKEN:   os.Getenv("GITLAB_CLIENT_TOKEN"),
		GITLAB_PIPELINE_TOKEN: os.Getenv("GITLAB_PIPELINE_TOKEN"),
		PROJECT_ID:            os.Getenv("PROJECT_ID"),
	}

	if s.DB_URL == "" {
		return nil, errors.New("DB_URL não definida")
	}
	if len(s.SECRET_KEY) < 32 {
		return nil, errors.New("SECRET_KEY precisa de pelo menos 32 bytes")
	}
	return s, nil
}
