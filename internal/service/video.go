package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/sudarshana133/video-engine/internal/cache"
	"github.com/sudarshana133/video-engine/internal/constants"
	"github.com/sudarshana133/video-engine/internal/middleware"
	"github.com/sudarshana133/video-engine/internal/queue"
	"github.com/sudarshana133/video-engine/internal/repository"
	"github.com/sudarshana133/video-engine/internal/storage"
	"github.com/sudarshana133/video-engine/internal/types"
)

type VideoService struct {
	videoRepo  repository.VideoRepository
	storage    storage.StorageRepository
	queue      queue.Queue
	cdnBaseUrl string
	cache      cache.Cache
}

func NewVideoService(videoRepo repository.VideoRepository, storage storage.StorageRepository, queue queue.Queue, cdnBaseUrl string, cache cache.Cache) *VideoService {
	return &VideoService{
		videoRepo:  videoRepo,
		storage:    storage,
		queue:      queue,
		cdnBaseUrl: cdnBaseUrl,
		cache:      cache,
	}
}

func (vs *VideoService) GetGenres(ctx context.Context) ([]*types.Genre, error) {
	key := string(constants.GenresCacheKey)
	return cache.GetOrSet(ctx, vs.cache, key, time.Hour*24, func(ctx context.Context) ([]*types.Genre, error) {
		return vs.videoRepo.GetGenres(ctx)
	})
}

func (vs *VideoService) CreateGenre(ctx context.Context, newGenre *types.CreateGenre) (*types.Genre, error) {
	genre, err := vs.videoRepo.CreateGenre(ctx, newGenre)

	if err != nil {
		return nil, err
	}

	// Invalidate the cache
	err = vs.cache.Delete(ctx, string(constants.GenresCacheKey))

	// If cache invalidation fails, we log the error but do not return it to the client, as the genre creation was successful.
	if err != nil {
		slog.Error("Failed to invalidate genres cache", "err", err)
	}

	return genre, nil
}

func (vs *VideoService) CreateVideo(ctx context.Context, newVideo *types.CreateVideoRequest) (*types.VideoResponse, error) {
	video, err := vs.videoRepo.CreateVideo(ctx, newVideo)

	if err != nil {
		return nil, err
	}

	// Invalidate the cache
	err = vs.cache.Delete(ctx, string(constants.VideosCacheKey))

	// If cache invalidation fails, we log the error but do not return it to the client, as the video creation was successful.
	if err != nil {
		slog.Error("Failed to invalidate videos cache", "error", err)
	}
	return video, nil
}

func (vs *VideoService) GetVideos(ctx context.Context) ([]*types.VideoResponse, error) {
	key := string(constants.VideosCacheKey)
	return cache.GetOrSet(ctx, vs.cache, key, time.Hour*24, func(ctx context.Context) ([]*types.VideoResponse, error) {
		videos, err := vs.videoRepo.GetVideos(ctx)
		if err != nil {
			return nil, err
		}
		for _, video := range videos {
			if video.ThumbnailUrl != "" {
				video.ThumbnailUrl = fmt.Sprintf("%s/%s", vs.cdnBaseUrl, video.ThumbnailUrl)
			}
		}
		return videos, err
	})
}

func (vs *VideoService) GetVideoByID(ctx context.Context, id string) (*types.VideoResponse, error) {
	key := constants.VideoKey(id)
	return cache.GetOrSet(ctx, vs.cache, key, time.Hour, func(ctx context.Context) (*types.VideoResponse, error) {
		// Prepend with cdn url from config
		video, error := vs.videoRepo.GetVideoByID(ctx, id)
		if error != nil {
			return nil, error
		}
		if video.ThumbnailUrl != "" {
			video.ThumbnailUrl = fmt.Sprintf("%s/%s", vs.cdnBaseUrl, video.ThumbnailUrl)
		}

		return video, nil
	})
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
	// Prepend stream url and thumbnail with cdn
	streamInfo.ThumbnailUrl = fmt.Sprintf("%s/%s", vs.cdnBaseUrl, streamInfo.ThumbnailUrl)
	streamInfo.StreamUrl = fmt.Sprintf("%s/%s", vs.cdnBaseUrl, streamInfo.StreamUrl)

	return streamInfo, nil
}

func (vs *VideoService) UpdateVideoProgress(ctx context.Context, videoId string, progress_seconds int) (*types.UpdateProgressResponse, error) {
	userId, ok := middleware.GetUserID(ctx)

	if !ok {
		return nil, fmt.Errorf("user id not found in context")
	}

	res, err := vs.videoRepo.UpdateVideoProgress(ctx, videoId, userId, progress_seconds)
	if err != nil {
		return nil, err
	}

	return res, nil
}
