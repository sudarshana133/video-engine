package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/sudarshana133/video-engine/internal/config"
	"github.com/sudarshana133/video-engine/internal/db"
	"github.com/sudarshana133/video-engine/internal/media"
	"github.com/sudarshana133/video-engine/internal/queue/sqs"
	"github.com/sudarshana133/video-engine/internal/repository/postgres"
	"github.com/sudarshana133/video-engine/internal/storage/s3"
)

func main() {
	cfg := config.MustLoad()

	s3Client, err := s3.NewS3Client(context.Background(), cfg.Aws)
	if err != nil {
		log.Fatalf("Failed to create s3 client: %v", err)
	}
	storageRepo := s3.NewStorageRepository(s3Client, cfg.Aws.Bucket)
	mediaRepo := media.NewMedia(storageRepo)

	sqsClient, err := sqs.NewSQSClient(context.Background())
	if err != nil {
		log.Fatalf("Failed to create sqs client: %v", err)
	}
	sqsQueue := sqs.NewSQSQueue(sqsClient, cfg.Aws.QueueUrl)

	// Get DB
	dbConn, err := db.Connect(cfg.DbUrl)
	if err != nil {
		log.Fatalf("Failed to connect to db: %v", err)
	}
	videoRepo := postgres.NewVideoRepository(dbConn)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("shutdown signal received. Exiting worker...")
			return
		default:
			videoId, receiptHandle, err := sqsQueue.ReceiveMessage(ctx)

			if err != nil || videoId == "" {
				continue
			}

			log.Printf("started processing video %s", videoId)

			metadata, err := mediaRepo.ProcessVideo(ctx, videoId)

			if err != nil {
				log.Printf("Failed to process video: %v", err)
				continue
			}

			log.Printf("processing complete for %s! Duration: %f", videoId, metadata.Duration)

			thumnailUrl := fmt.Sprintf("hls/%s/thumbnail.jpg", videoId)
			streamUrl := fmt.Sprintf("hls/%s/master.m3u8", videoId)

			err = videoRepo.UpdateVideoPublished(ctx, videoId, int(metadata.Duration), thumnailUrl, streamUrl)

			if err != nil {
				log.Printf("Failed to update video published: %v", err)
				continue
			}

			log.Printf("video %s published successfully", videoId)

			if err := sqsQueue.DeleteMessage(ctx, receiptHandle); err != nil {
				log.Printf("Failed to delete message: %v", err)
			}
		}
	}
}
