package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	ProjectName string
	DatabaseURL string
	AppHost     string
	AppPort     int
	LogLevel    string
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	return &Config{
		ProjectName: getEnv("PROJECT_NAME", "chi-app"),
		DatabaseURL: getEnv("DATABASE_URL", ""),
		AppHost:     getEnv("APP_HOST", "0.0.0.0"),
		AppPort:     getEnvInt("APP_PORT", 8000),
		LogLevel:    getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
