package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	PORT      string
	Env       string
	DbUrl     string
	JwtSecret string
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

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		panic("JWT_SECRET is required")
	}

	return Config{
		PORT:      port,
		Env:       env,
		DbUrl:     dbUrl,
		JwtSecret: jwtSecret,
	}
}
