package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/sudarshana133/video-engine/internal/cache/redis"
	"github.com/sudarshana133/video-engine/internal/config"
	"github.com/sudarshana133/video-engine/internal/constants"
	"github.com/sudarshana133/video-engine/internal/db"
	"github.com/sudarshana133/video-engine/internal/logger"
	"github.com/sudarshana133/video-engine/internal/media"
	"github.com/sudarshana133/video-engine/internal/repository/postgres"
	"github.com/sudarshana133/video-engine/internal/storage/s3"
	"github.com/sudarshana133/video-engine/internal/types"
)

func run(ctx context.Context, mediaRepo *media.Media, jobRepo *postgres.JobRepository, redisCache *redis.RedisCache, logger *slog.Logger) {
	hostname, _ := os.Hostname()
	workerId := fmt.Sprintf("%s-%d", hostname, os.Getpid())

	job, err := jobRepo.ClaimNextJob(ctx, workerId)

	if err != nil {
		logger.Error("failed to get job", "error", err)
		return
	}

	if job == nil {
		logger.Info("No jobs to process")
		return
	}

	logger.Info("started processing", "job", job)

	videoId := job.VideoId

	metadata, err := mediaRepo.ProcessVideo(ctx, videoId)

	if err != nil {
		logger.Error("Failed to process video", "error", err)
		jobRepo.FailAttempt(ctx, job.ID, false, 0)
		return
	}

	logger.Info("processing complete", "videoId", videoId, "duration", metadata.Duration)

	thumbnailUrl := fmt.Sprintf("hls/%s/thumbnail.jpg", videoId)
	streamUrl := fmt.Sprintf("hls/%s/master.m3u8", videoId)

	seasonID, err := jobRepo.CompleteJob(ctx, &types.CompleteJobInput{
		JobId:           job.ID,
		DurationSeconds: int(metadata.Duration),
		ManifestKey:     streamUrl,
		ThumbnailKey:    thumbnailUrl,
	})

	if err != nil {
		logger.Error("Failed to update video published", "error", err)
		return
	}

	logger.Info("video published successfully", "videoId", videoId)

	// delete the cache also
	err = redisCache.Delete(ctx, string(constants.VideosCacheKey))
	if err != nil {
		logger.Error(fmt.Sprintf("videos cache clear error %v", err))
	}
	err = redisCache.Delete(ctx, constants.VideoKey(videoId))

	if err != nil {
		logger.Error(fmt.Sprintf("videos cache clear error %v", err))
	}

	if seasonID != nil {
		if err := redisCache.Delete(ctx, constants.SeasonKey(*seasonID)); err != nil {
			logger.Error("Failed to clear season cache", "seasonId", *seasonID, "error", err)
		}
	}

	logger.Info("cache cleared successfully")
}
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

	// Get DB
	dbConn, err := db.Connect(cfg.DbUrl)
	if err != nil {
		logger.Error("Failed to connect to db", "error", err)
		os.Exit(1)
	}
	defer dbConn.Close()

	jobRepo := postgres.NewJobRepository(dbConn)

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

	run(ctx, mediaRepo, jobRepo, redisCache, logger)
}
