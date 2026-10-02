package repository

import (
	"context"

	"github.com/sudarshana133/video-engine/internal/types"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *types.User) error
	GetUserByEmailOrUsername(ctx context.Context, identifier string) (*types.User, error)
	GetUserById(ctx context.Context, id string) (*types.UserReponse, error)
}

type VideoRepository interface {
	GetGenres(ctx context.Context) ([]*types.Genre, error)
	CreateGenre(ctx context.Context, newGenre *types.CreateGenre) (*types.Genre, error)
	CreateVideo(ctx context.Context, newVideo *types.CreateVideoRequest) (*types.VideoResponse, error)
	GetVideos(ctx context.Context) ([]*types.VideoResponse, error)
	GetVideoByID(ctx context.Context, id string) (*types.VideoResponse, error)
}
