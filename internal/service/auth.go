package service

import (
	"context"

	"github.com/sudarshana133/video-engine/internal/repository"
	"github.com/sudarshana133/video-engine/internal/types"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo repository.UserRepository
}

func NewAuthService(userRepo repository.UserRepository) *AuthService {
	return &AuthService{
		userRepo: userRepo,
	}
}

func (s *AuthService) RegisterUser(ctx context.Context, user *types.User) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.Password = string(hashedPassword)

	err = s.userRepo.CreateUser(ctx, user)
	if err != nil {
		return err
	}
	return nil
}
