package config

import (
    "fmt"
    "os"
    "strings"

    "github.com/joho/godotenv"
)

type Config struct {
    HTTPAddr    string
    DatabaseURL string
}

func Load() (Config, error) {
    // .env hanya untuk development lokal.
    // Environment variables dari server tetap menjadi sumber utama.
    _ = godotenv.Load()

    cfg := Config{
        HTTPAddr:    getEnv("HTTP_ADDR", ":8081"),
        DatabaseURL: strings.TrimSpace(os.Getenv("DATABASE_URL")),
    }

    if cfg.DatabaseURL == "" {
        return Config{}, fmt.Errorf("DATABASE_URL is required")
    }

    return cfg, nil
}

func getEnv(key, fallback string) string {
    value := strings.TrimSpace(os.Getenv(key))

    if value == "" {
        return fallback
    }

    return value
}