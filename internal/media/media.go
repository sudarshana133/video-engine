package media

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/sudarshana133/video-engine/internal/storage"
)

type Media struct {
	storage storage.StorageRepository
}

func NewMedia(storage storage.StorageRepository) *Media {
	return &Media{
		storage: storage,
	}
}

func (m *Media) ProcessVideo(ctx context.Context, videoId string) (*VideoMetadata, error) {
	jobDir, err := os.MkdirTemp("", "job-"+videoId)

	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(jobDir)

	rawPath := filepath.Join(jobDir, "raw.mp4")

	currentTime := time.Now()
	if err := m.storage.DownloadObject(ctx, videoId, rawPath); err != nil {
		return nil, fmt.Errorf("failed to downlaod raw video: %w", err)
	}
	slog.Info(fmt.Sprintf("time taken to download object %s", time.Since(currentTime)))
	// Get video metadata
	metadata, err := Probe(ctx, rawPath)
	if err != nil {
		return nil, fmt.Errorf("failed to probe video: %w", err)
	}

	outputDir := filepath.Join(jobDir, "hls")
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return nil, err
	}

	thumPath := filepath.Join(outputDir, "thumbnail.jpg")
	if err := ExtractThumbnail(ctx, rawPath, thumPath); err != nil {
		return nil, fmt.Errorf("failed to extract thumbnail: %w", err)
	}

	if err := TranscodeHLS(ctx, rawPath, outputDir, metadata); err != nil {
		return nil, fmt.Errorf("failed to transcode hls: %w", err)
	}

	s3Prefix := fmt.Sprintf("hls/%s", videoId)
	if err := m.storage.UploadDirectory(ctx, outputDir, s3Prefix); err != nil {
		return nil, fmt.Errorf("failed to upload hls: %w", err)
	}

	// Delete the original file from storage
	err = m.storage.DeleteObject(ctx, videoId)
	if err != nil {
		slog.Error("failed to delete original video", "error", err)
	}
	slog.Info("Delete the original video", "video id ", videoId)

	return metadata, nil
}

func (s *Media) GetVideoMetadata(ctx context.Context, videoId string) (*VideoMetadata, error) {
	localPath := filepath.Join(os.TempDir(), videoId+".mp4")

	err := s.storage.DownloadObject(ctx, videoId, localPath)

	if err != nil {
		return nil, err
	}

	metadata, err := Probe(ctx, localPath)

	if err != nil {
		return nil, err
	}
	return metadata, nil
}

func (s *Media) GetVideoThumbnail(ctx context.Context, videoId string) error {
	localPath := filepath.Join(os.TempDir(), videoId+".mp4")

	err := s.storage.DownloadObject(ctx, videoId, localPath)

	if err != nil {
		return err
	}

	thumbnailPath := filepath.Join(os.TempDir(), videoId+".jpg")

	err = ExtractThumbnail(ctx, localPath, thumbnailPath)

	if err != nil {
		return err
	}

	return nil
}

func (s *Media) TranscodeHLS(ctx context.Context, videoId string, metadata *VideoMetadata) error {
	localPath := filepath.Join(os.TempDir(), videoId+".mp4")

	err := s.storage.DownloadObject(ctx, videoId, localPath)

	if err != nil {
		return err
	}

	hlsPath := filepath.Join(os.TempDir(), videoId+".m3u8")

	err = TranscodeHLS(ctx, localPath, hlsPath, metadata)

	if err != nil {
		return err
	}

	return nil
}
