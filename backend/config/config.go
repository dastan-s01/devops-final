package config

import (
	"os"
)

type Config struct {
	DBUrl string
	Port  string
}

func LoadConfig() Config {
	db := os.Getenv("DATABASE_URL")
	if db == "" {
		// default for local docker-compose
		db = "postgres://postgres:postgres@db:5432/todos?sslmode=disable"
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return Config{
		DBUrl: db,
		Port:  port,
	}
}