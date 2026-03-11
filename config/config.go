package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MPAccessToken string
	MPPublicKey   string
	MPBaseURL     string
}

func LoadConfig() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, fmt.Errorf("Error al cargar el .env: %v", err)
	}

	return &Config{
		MPAccessToken: os.Getenv("MP_ACCESS_TOKEN"),
		MPPublicKey:   os.Getenv("MP_PUBLIC_KEY"),
		MPBaseURL:     os.Getenv("MP_BASE_URL"),
	}, nil
}
