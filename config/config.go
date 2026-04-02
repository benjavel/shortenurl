package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	RedisAddr   string
	BaseURL     string
	Port        string
}

func Load() Config {
	_ = godotenv.Load()

	user := getEnv("POSTGRES_USER", "shortener")
	pass := getEnv("POSTGRES_PASSWORD", "shortener")
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	dbname := getEnv("POSTGRES_DB", "shortener")

	// Format: postgres://user:password@host:port/dbname?sslmode=disable
	dbURL := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		user, pass, host, port, dbname)

	return Config{
		DatabaseURL: dbURL,
		RedisAddr:   fmt.Sprintf("%s:%s", getEnv("REDIS_HOST", "localhost"), getEnv("REDIS_PORT", "6379")),
		BaseURL:     getEnv("BASE_URL", "http://localhost:8080"),
		Port:        getEnv("APP_PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	val, ok := os.LookupEnv(key)

	if !ok {
		return fallback
	}

	return val
}
