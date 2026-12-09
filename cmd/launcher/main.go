package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/cors"
	"github.com/sudarshana133/video-engine/internal/config"
	"github.com/sudarshana133/video-engine/internal/logger"
	"github.com/sudarshana133/video-engine/internal/utils/response"
)

func buildArgs(cfg *config.LauncherConfig) []string {
	var args []string

	args = append(args, "run")
	args = append(args, "--rm")
	args = append(args, "--network", cfg.LauncherWorkerNetwork)
	args = append(args, "--env-file", cfg.LauncherWorkerEnvFile)
	args = append(args, cfg.LauncherWorkerImage)

	return args
}

func main() {
	cfg := config.MustLoadLauncherConfig()
	logger := logger.NewLogger(cfg.Env)

	rootCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	sem := make(chan struct{}, cfg.LauncherMaxConcurrency)

	mux := http.NewServeMux()
	handler := c.Handler(mux)

	// Health endpoint
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		response.WriteJson(w, http.StatusOK, map[string]string{
			"status": "ok",
		})
	})

	// Launcher endpoint
	mux.HandleFunc("POST /internal/workers/launch", func(w http.ResponseWriter, r *http.Request) {
		// Auth check
		if authToken := r.Header.Get("Authorization"); authToken != "Bearer "+cfg.LauncherAuthToken {
			response.WriteJson(w, http.StatusUnauthorized, response.GeneralError(fmt.Errorf("failed to authorize")))
			return
		}

		args := buildArgs(&cfg)
		cmd := exec.CommandContext(rootCtx, "docker", args...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		select {
		case sem <- struct{}{}:
		default:
			response.WriteJson(w, http.StatusTooManyRequests, response.GeneralError(fmt.Errorf("max worker concurrency reached")))
			return
		}

		err := cmd.Start()
		if err != nil {
			<-sem
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		go func() {
			defer func() { <-sem }()
			if err := cmd.Wait(); err != nil {
				logger.Error("worker exited with error", "error", err)
				return
			}
			logger.Info("worker finished successfully")
		}()

		response.WriteJson(w, http.StatusAccepted, map[string]string{
			"status": "accepted",
		})
	})

	server := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	go func() {
		logger.Info("Server started", "port", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Server error", "error", err)
			os.Exit(1)
		}
	}()

	<-rootCtx.Done()

	logger.Info("Shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Server shutdown error", "error", err)
	}

	logger.Info("Server stopped")
}
