package service

import (
	"context"
	"fmt"
	"time"

	"github.com/sudarshana133/video-engine/internal/middleware"
	"github.com/sudarshana133/video-engine/internal/queue"
	"github.com/sudarshana133/video-engine/internal/repository"
	"github.com/sudarshana133/video-engine/internal/storage"
	"github.com/sudarshana133/video-engine/internal/types"
)

type VideoService struct {
	videoRepo repository.VideoRepository
	storage   storage.StorageRepository
	queue     queue.Queue
}

func NewVideoService(videoRepo repository.VideoRepository, storage storage.StorageRepository, queue queue.Queue) *VideoService {
	return &VideoService{
		videoRepo: videoRepo,
		storage:   storage,
		queue:     queue,
	}
}

func (vs *VideoService) GetGenres(ctx context.Context) ([]*types.Genre, error) {
	genres, err := vs.videoRepo.GetGenres(ctx)
	if err != nil {
		return nil, err
	}
	return genres, nil
}

func (vs *VideoService) CreateGenre(ctx context.Context, newGenre *types.CreateGenre) (*types.Genre, error) {
	genre, err := vs.videoRepo.CreateGenre(ctx, newGenre)

	if err != nil {
		return nil, err
	}

	return genre, nil
}

func (vs *VideoService) CreateVideo(ctx context.Context, newVideo *types.CreateVideoRequest) (*types.VideoResponse, error) {
	video, err := vs.videoRepo.CreateVideo(ctx, newVideo)

	if err != nil {
		return nil, err
	}

	return video, nil
}

func (vs *VideoService) GetVideos(ctx context.Context) ([]*types.VideoResponse, error) {
	videos, err := vs.videoRepo.GetVideos(ctx)
	if err != nil {
		return nil, err
	}
	return videos, nil
}

func (vs *VideoService) GetVideoByID(ctx context.Context, id string) (*types.VideoResponse, error) {
	video, err := vs.videoRepo.GetVideoByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return video, nil
}

func (vs *VideoService) GetUploadUrl(ctx context.Context, videoId string) (string, error) {
	path, err := vs.videoRepo.GetUploadUrl(ctx, videoId)

	if err != nil {
		return "", err
	}

	url, err := vs.storage.GetPreSignedUrl(ctx, path, "video/mp4", time.Hour)

	if err != nil {
		return "", err
	}
	return url, nil
}

func (vs *VideoService) UpdateVideoStatus(ctx context.Context, videoId string) error {
	key := fmt.Sprintf("%s", videoId)
	exists, size, err := vs.storage.CheckObjectExists(ctx, key)

	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("video not found")
	}
	err = vs.videoRepo.UpdateVideoStatus(ctx, videoId, key, size)

	if err != nil {
		return err
	}
	// Send video id to queue
	err = vs.queue.SendMessage(ctx, videoId)

	if err != nil {
		return err
	}

	return nil
}

func (vs *VideoService) GetStreamInfo(ctx context.Context, videoId string) (*types.StreamResponse, error) {
	userId, ok := middleware.GetUserID(ctx)

	if !ok {
		return nil, fmt.Errorf("user id not found in context")
	}

	streamInfo, err := vs.videoRepo.GetStreamInfo(ctx, videoId, userId)
	if err != nil {
		return nil, err
	}

	return streamInfo, nil
}

func (vs *VideoService) UpdateVideoProgress(ctx context.Context, videoId string, progress_seconds int) error {
	userId, ok := middleware.GetUserID(ctx)

	if !ok {
		return fmt.Errorf("user id not found in context")
	}

	err := vs.videoRepo.UpdateVideoProgress(ctx, videoId, userId, progress_seconds)
	if err != nil {
		return err
	}

	return nil
}
