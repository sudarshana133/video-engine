package config

import (
	"os"

	"github.com/joho/godotenv"
)

type DispatcherConfig struct {
	Env          string
	GcpEndpoint  string
	GcpProjectId string
	GcpRegion    string
	GcpJobName   string
}

func (c DispatcherConfig) IsLocal() bool {
	return c.Env == "development" || c.Env == "dev"
}

func MustLoadDispatcherConfig() DispatcherConfig {
	godotenv.Load()

	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	gcpEndpoint := os.Getenv("GCP_ENDPOINT")

	gcpProjectId := os.Getenv("GCP_PROJECT_ID")
	if gcpProjectId == "" {
		panic("GCP_PROJECT_ID is required")
	}

	gcpRegion := os.Getenv("GCP_REGION")
	if gcpRegion == "" {
		panic("GCP_REGION is required")
	}

	gcpJobName := os.Getenv("GCP_JOB_NAME")
	if gcpJobName == "" {
		panic("GCP_JOB_NAME is required")
	}

	isLocal := env == "development" || env == "dev"
	if isLocal && gcpEndpoint == "" {
		panic("GCP_ENDPOINT is required in development")
	}

	if !isLocal && gcpEndpoint != "" {
		panic("GCP_ENDPOINT must not be set outside development")
	}

	return DispatcherConfig{
		Env:          env,
		GcpEndpoint:  gcpEndpoint,
		GcpProjectId: gcpProjectId,
		GcpRegion:    gcpRegion,
		GcpJobName:   gcpJobName,
	}
}
