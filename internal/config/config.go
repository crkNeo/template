package config

import (
	"os"
	"strings"
)

type Config struct {
	Port           string
	Env            string
	DatabaseURL    string
	PostgRESTURL   string
	JWTSecret      string
	AllowedOrigins []string
}

func Load() (*Config, error) {
	return &Config{
		Port:           getEnv("PORT", "8080"),
		Env:            getEnv("ENV", "development"),
		DatabaseURL:    getEnv("DATABASE_URL", "postgres://postgres:secret@localhost:5432/myapp?sslmode=disable"),
		PostgRESTURL:   getEnv("POSTGREST_URL", "http://localhost:3000"),
		JWTSecret:      getEnv("JWT_SECRET", "your-secret-key-min-32-characters-long"),
		AllowedOrigins: strings.Split(getEnv("ALLOWED_ORIGINS", "*"), ","),
	}, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
