package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	PORT  string
	Env   string
	DbUrl string
}

func MustLoad() Config {
	godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		panic("PORT is required")
	}

	env := os.Getenv("ENV")
	if env == "" {
		panic("ENV is required")
	}

	dbUrl := os.Getenv("DB_URL")
	if dbUrl == "" {
		panic("DB_URL is required")
	}

	return Config{
		PORT:  port,
		Env:   env,
		DbUrl: dbUrl,
	}
}
