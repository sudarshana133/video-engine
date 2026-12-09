package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type LauncherConfig struct {
	Env                    string
	Port                   string
	LauncherAuthToken      string
	LauncherWorkerImage    string
	LauncherWorkerEnvFile  string
	LauncherMaxConcurrency int
	LauncherWorkerNetwork  string
}

func MustLoadLauncherConfig() LauncherConfig {
	godotenv.Load()

	env := os.Getenv("ENV")
	if env == "" {
		env = "development"
	}

	port := os.Getenv("LAUNCHER_PORT")
	if port == "" {
		port = "8090"
	}

	launchAuthToken := os.Getenv("LAUNCH_AUTH_TOKEN")
	if launchAuthToken == "" {
		panic("LAUNCH_AUTH_TOKEN is required")
	}

	launchWorkerImage := os.Getenv("LAUNCH_WORKER_IMAGE")
	if launchWorkerImage == "" {
		launchWorkerImage = "video-engine-worker"
	}

	launchWorkerEnvFile := os.Getenv("LAUNCH_WORKER_ENV_FILE")
	if launchWorkerEnvFile == "" {
		launchWorkerEnvFile = ".env.worker"
	}

	launchMaxConc, err := strconv.Atoi(os.Getenv("LAUNCH_MAX_CONCURRENCY"))
	if err != nil || launchMaxConc <= 0 {
		launchMaxConc = 1
	}

	launcherWorkerNetwork := os.Getenv("LAUNCHER_WORKER_NETWORK")
	if launcherWorkerNetwork == "" {
		launcherWorkerNetwork = "video-engine_default"
	}

	return LauncherConfig{
		Env:                    env,
		Port:                   port,
		LauncherAuthToken:      launchAuthToken,
		LauncherWorkerImage:    launchWorkerImage,
		LauncherWorkerEnvFile:  launchWorkerEnvFile,
		LauncherWorkerNetwork:  launcherWorkerNetwork,
		LauncherMaxConcurrency: launchMaxConc,
	}
}
