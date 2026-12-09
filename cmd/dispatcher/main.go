package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/sudarshana133/video-engine/internal/config"
	"github.com/sudarshana133/video-engine/internal/logger"
)

type WakeEvent struct {
	DispatchId string `json:"dispatch_id"`
}

func main() {
	cfg := config.MustLoadDispatcherConfig()
	logger := logger.NewLogger(cfg.Env)

	handleRequest := func(ctx context.Context, event WakeEvent) error {
		req, err := http.NewRequestWithContext(ctx, "POST", cfg.LaunchUrl, nil)
		if err != nil {
			return err
		}

		req.Header.Set("Authorization", "Bearer "+cfg.LaunchAuthToken)
		req.Header.Set("Content-Type", "application/json")

		client := http.Client{
			Timeout: 5 * time.Second,
		}
		res, err := client.Do(req)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		logger.Info("dispatched", "status code", res.StatusCode)

		if res.StatusCode >= 400 {
			return fmt.Errorf("launcher returned status %d", res.StatusCode)
		}
		return nil
	}

	lambda.Start(handleRequest)
}
