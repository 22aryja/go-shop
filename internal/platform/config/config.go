package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseUrl string
	APIUrl      string
}

func Load() (Config, error) {
	godotenv.Load()

	cfg := Config{
		DatabaseUrl: os.Getenv("DATABASE_URL"),
		APIUrl:      os.Getenv("API_URL"),
	}

	if cfg.DatabaseUrl == "" {
		return Config{}, errors.New("database url is not defined")
	}

	if cfg.APIUrl == "" {
		return Config{}, errors.New("api url is not defined")
	}

	return cfg, nil
}
