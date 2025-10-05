package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Port            string
	Environment     string
	DatabaseURL     string
	AuthToken       string
	BoxOfficeURL    string
	BoxOfficeAPIKey string
}

func Load() *Config {
	// 加载.env文件（如果存在）
	_ = godotenv.Load()

	return &Config{
		Port:            getEnv("PORT", "8080"),
		Environment:     getEnv("ENVIRONMENT", "development"),
		DatabaseURL:     getEnv("DB_URL", "postgres://app:app@localhost:5432/movies_db?sslmode=disable"),
		AuthToken:       getEnv("AUTH_TOKEN", "test-token"),
		BoxOfficeURL:    getEnv("BOXOFFICE_URL", "https://mock.apifox.com/m1/4288164-0-default"),
		BoxOfficeAPIKey: getEnv("BOXOFFICE_API_KEY", "test-api-key"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}
