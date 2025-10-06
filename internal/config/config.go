package config

import (
	"log"
	"os"
)

type Config struct {
	Port        string
	DatabaseURL string
	JWTSecret   string
}

func Load() Config {
	c := Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://app:app@localhost:5432/taskdb?sslmode=disable"),
		JWTSecret:   getEnv("JWT_SECRET", "dev-secret-change"),
	}
	return c
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func Must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
