package configs

import (
    "errors"
    "os"
)

type Settings struct {
    SecretKey   string
    DatabaseURL string
}

func Load() (*Settings, error) {
    s := &Settings{
        SecretKey:   os.Getenv("SECRET_KEY"),
        DatabaseURL: os.Getenv("DB_URL"),
    }

    if s.DatabaseURL == "" { return nil, errors.New("DB_URL não definida") }
    if len(s.SecretKey) < 32 { return nil, errors.New("SECRET_KEY precisa de pelo menos 32 bytes") }
    return s, nil
}