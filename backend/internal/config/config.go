package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv       string
	Port         string
	ClientURL    string
	JWTSecret    string
	JWTExpiresIn string
	DatabaseURL  string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	return &Config{
		AppEnv:       getEnv("APP_ENV", "development"),
		Port:         getEnv("PORT", "8080"),
		ClientURL:    getEnv("CLIENT_URL", "http://localhost:3000"),
		JWTSecret:    getEnv("JWT_SECRET", "fallback_secret"),
		JWTExpiresIn: getEnv("JWT_EXPIRES_IN", "7d"),
		DatabaseURL:  getEnv("DATABASE_URL", ""),
	}
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}