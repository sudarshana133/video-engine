package service

import (
	"context"

	"github.com/sudarshana133/video-engine/internal/repository"
	"github.com/sudarshana133/video-engine/internal/types"
)

type VideoService struct {
	videoRepo repository.VideoRepository
}

func NewVideoService(videoRepo repository.VideoRepository) *VideoService {
	return &VideoService{
		videoRepo: videoRepo,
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
