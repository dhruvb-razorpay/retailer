package config

import (
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// AppConfig holds application configuration values loaded from environment.
type AppConfig struct {
	Port          string
	DBHost        string
	DBPort        string
	DBUser        string
	DBPassword    string
	DBName        string
	RetailerToken string
}

var cfg AppConfig

// Load loads configuration from .env (if present) and environment variables.
func Load() AppConfig {
	// Load .env quietly if present
	_ = godotenv.Load()

	port := getEnvDefault("PORT", "8080")
	dbHost := getEnvDefault("DB_HOST", "127.0.0.1")
	dbPort := getEnvDefault("DB_PORT", "3306")
	dbUser := getEnvDefault("DB_USER", "root")
	dbPassword := getEnvDefault("DB_PASSWORD", "")
	dbName := getEnvDefault("DB_NAME", "retailer")
	retailerToken := getEnvDefault("RETAILER_TOKEN", "changeme-token")

	cfg = AppConfig{
		Port:          port,
		DBHost:        dbHost,
		DBPort:        dbPort,
		DBUser:        dbUser,
		DBPassword:    dbPassword,
		DBName:        dbName,
		RetailerToken: retailerToken,
	}
	return cfg
}

// Get returns the loaded application configuration.
func Get() AppConfig {
	if cfg.Port == "" {
		return Load()
	}
	return cfg
}

func getEnvDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// GetEnvInt reads an integer env var with default.
func GetEnvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		log.Printf("invalid int for %s: %v", key, err)
		return def
	}
	return i
}
