package config

import (
	"os"
)

type Config struct {
	ServerPort  string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	JWTSecret   string
	APIKey      string
}

func Load() *Config {
	return &Config{
		ServerPort: getEnv("SERVER_PORT", "8080"),
		DBHost:     getEnv("DB_HOST", "192.168.64.5"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "license_user"),
		DBPassword: getEnv("DB_PASSWORD", "licensepass"),
		DBName:     getEnv("DB_NAME", "license_generator"),
		JWTSecret:  getEnv("JWT_SECRET", "license-gen-secret-key-change-me"),
		APIKey:     getEnv("API_KEY", "siakad-api-key-change-me"),
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
