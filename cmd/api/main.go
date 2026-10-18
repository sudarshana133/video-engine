package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/cors"
	"github.com/sudarshana133/video-engine/internal/cache/redis"
	"github.com/sudarshana133/video-engine/internal/config"
	"github.com/sudarshana133/video-engine/internal/db"
	"github.com/sudarshana133/video-engine/internal/handlers"
	"github.com/sudarshana133/video-engine/internal/middleware"
	"github.com/sudarshana133/video-engine/internal/queue/sqs"
	"github.com/sudarshana133/video-engine/internal/repository/postgres"
	"github.com/sudarshana133/video-engine/internal/service"
	"github.com/sudarshana133/video-engine/internal/storage/s3"
)

func main() {
	cfg := config.MustLoad()

	db, err := db.Connect(cfg.DbUrl)

	if err != nil {
		log.Fatalf("main.db.connect: %v", err)
	}
	defer db.Close()

	s3Client, err := s3.NewS3Client(context.Background(), cfg.Aws)
	if err != nil {
		log.Fatalf("Failed to create s3 client: %v", err)
	}
	storageRepo := s3.NewStorageRepository(s3Client, cfg.Aws.Bucket)

	sqsClient, err := sqs.NewSQSClient(context.Background())
	if err != nil {
		log.Fatalf("Failed to create sqs client: %v", err)
	}
	sqsQueue := sqs.NewSQSQueue(sqsClient, cfg.Aws.QueueUrl)

	// Create the queue
	if err := sqsQueue.CreateQueue(context.Background(), cfg.Aws.QueueUrl); err != nil {
		log.Fatalf("Failed to create queue: %v", err)
	}

	// Create the redis client
	redisClient := redis.CreateNewRedisClient(cfg.RedisUrl)
	defer redisClient.Close()

	status, err := redisClient.Ping(context.Background()).Result()
	if err != nil {
		log.Fatalf("Failed to ping redis: %v", err)
	}
	fmt.Printf("Redis connection created with status %s\n", status)

	redisCache := redis.NewRedisCache(redisClient)

	fmt.Println("Storage created")
	fmt.Println("Queue created")
	fmt.Println("DB connected")

	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
	})

	mux := http.NewServeMux()

	handler := c.Handler(mux)

	// Middlewares
	authMiddleware := middleware.NewAuthMiddleware(cfg.JwtSecret)

	// Health
	healthService := service.NewHealthService(db, redisClient)
	healthHandler := handlers.NewHealthHandler(healthService)
	healthHandler.RegisterRoutes(mux)

	// Authentication
	userRepo := postgres.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, cfg.JwtSecret)
	authHandler := handlers.NewAuthHandler(authService)
	authHandler.RegisterRoutes(mux, authMiddleware)

	// Videos
	videoRepo := postgres.NewVideoRepository(db)
	videoService := service.NewVideoService(videoRepo, storageRepo, sqsQueue, cfg.Aws.CdnBaseUrl, redisCache)
	videoHandler := handlers.NewVideoHandler(*videoService)
	videoHandler.RegisterRoutes(mux, authMiddleware)

	port := cfg.PORT
	fmt.Println("Server running on port " + port)

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 30,
		IdleTimeout:  time.Second * 60,
	}

	// channel for shutdown signals
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// start server in separate go routine
	go func() {
		log.Println("Server started on port " + port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error %v", err)
		}
	}()

	<-stop
	log.Println("Shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Sever shutdown error: %v", err)
	}

	log.Printf("Server stopped")
}
