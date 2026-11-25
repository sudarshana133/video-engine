package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sudarshana133/video-engine/internal/cache/redis"
	"github.com/sudarshana133/video-engine/internal/config"
	"github.com/sudarshana133/video-engine/internal/constants"
	"github.com/sudarshana133/video-engine/internal/db"
	"github.com/sudarshana133/video-engine/internal/logger"
	"github.com/sudarshana133/video-engine/internal/media"
	"github.com/sudarshana133/video-engine/internal/queue/sqs"
	"github.com/sudarshana133/video-engine/internal/repository/postgres"
	"github.com/sudarshana133/video-engine/internal/storage/s3"
)

func main() {
	cfg := config.MustLoad()
	logger := logger.NewLogger(cfg.Env)
	slog.SetDefault(logger)

	s3Client, err := s3.NewS3Client(context.Background(), cfg.Aws)
	if err != nil {
		logger.Error("Failed to create s3 client", "error", err)
		os.Exit(1)
	}
	storageRepo := s3.NewStorageRepository(s3Client, cfg.Aws.Bucket)
	mediaRepo := media.NewMedia(storageRepo)

	sqsClient, err := sqs.NewSQSClient(context.Background(), cfg.Aws.DefaultRegion, cfg.Env)
	if err != nil {
		logger.Error("Failed to create sqs client", "error", err)
		os.Exit(1)
	}
	sqsQueue := sqs.NewSQSQueue(sqsClient, cfg.Aws.QueueUrl)

	// Get DB
	dbConn, err := db.Connect(cfg.DbUrl)
	if err != nil {
		logger.Error("Failed to connect to db", "error", err)
	}
	videoRepo := postgres.NewVideoRepository(dbConn)

	// Cache
	redisClient, err := redis.CreateNewRedisClient(cfg.RedisUrl)
	if err != nil {
		logger.Error("Failed to connec to redis", "error", err)
		return
	}
	defer redisClient.Close()

	status, err := redisClient.Ping(context.Background()).Result()
	if err != nil {
		logger.Error("Failed to ping redis", "error", err)
		os.Exit(1)
	}
	logger.Info("Redis connection created", "status", status)
	redisCache := redis.NewRedisCache(redisClient)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info("shutdown signal received. Exiting worker...")
			return
		default:
			videoId, receiptHandle, err := sqsQueue.ReceiveMessage(ctx)

			if err != nil || videoId == "" {
				continue
			}

			curTime := time.Now()
			logger.Info("started processing", "videoId", videoId)

			metadata, err := mediaRepo.ProcessVideo(ctx, videoId)

			if err != nil {
				logger.Error("Failed to process video", "error", err)
				continue
			}

			logger.Info("processing complete", "videoId", videoId, "duration", metadata.Duration)

			thumnailUrl := fmt.Sprintf("hls/%s/thumbnail.jpg", videoId)
			streamUrl := fmt.Sprintf("hls/%s/master.m3u8", videoId)

			logger.Info(fmt.Sprintf("stream info generated in %s", time.Since(curTime)))

			seasonID, err := videoRepo.UpdateVideoPublished(ctx, videoId, int(metadata.Duration), thumnailUrl, streamUrl)

			if err != nil {
				logger.Error("Failed to update video published", "error", err)
				continue
			}

			logger.Info("video published successfully", "videoId", videoId)

			// delete the cache also
			err = redisCache.Delete(ctx, string(constants.VideosCacheKey))
			if err != nil {
				logger.Error(fmt.Sprintf("videos cache clear error %v", err))
				continue
			}
			err = redisCache.Delete(ctx, constants.VideoKey(videoId))

			if err != nil {
				logger.Error(fmt.Sprintf("videos cache clear error %v", err))
				continue
			}

			if seasonID != nil {
				if err := redisCache.Delete(ctx, constants.SeasonKey(*seasonID)); err != nil {
					logger.Error("Failed to clear season cache", "seasonId", *seasonID, "error", err)
				}
			}

			logger.Info("cache cleared successfully")

			if err := sqsQueue.DeleteMessage(ctx, receiptHandle); err != nil {
				logger.Error("Failed to delete message", "error", err)
			}
		}
	}
}
