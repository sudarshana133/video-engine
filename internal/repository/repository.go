package repository

import (
	"context"

	"github.com/sudarshana133/video-engine/internal/types"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user *types.User) error
}
