package config

import (
	"os"

	"github.com/joho/godotenv"
)

type DispatcherConfig struct {
	Env             string
	LaunchUrl       string
	LaunchAuthToken string
}

func MustLoadDispatcherConfig() DispatcherConfig {
	godotenv.Load()

	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	launchUrl := os.Getenv("LAUNCH_URL")
	if launchUrl == "" {
		panic("LAUNCH_URL is required")
	}

	launchAuthToken := os.Getenv("LAUNCH_AUTH_TOKEN")
	if launchAuthToken == "" {
		panic("LAUNCH_AUTH_TOKEN is required")
	}

	return DispatcherConfig{
		Env:             env,
		LaunchUrl:       launchUrl,
		LaunchAuthToken: launchAuthToken,
	}
}
