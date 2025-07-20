package config

import (
	"github.com/joho/godotenv"
	"log"
	"os"
)

type Config struct {
	NotionAPIKey string
}

var cfg *Config

func init() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found")
	}

	cfg = &Config{
		NotionAPIKey: GetEnvOrFail("NOTION_INTEGRATION_KEY"),
	}
}

func GetEnvOrFail(key string) string {
	value := os.Getenv(key)
	if value == "" {
		log.Fatalf("Required environment variable %s is not set", key)
	}
	return value
}
