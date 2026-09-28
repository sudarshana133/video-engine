package postgres

import (
	"context"
	"database/sql"

	"github.com/sudarshana133/video-engine/internal/types"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{
		db: db,
	}
}

func (userRepo *UserRepository) CreateUser(ctx context.Context, user *types.User) error {
	query := `
		INSERT INTO users (username, email, password)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`

	err := userRepo.db.QueryRowContext(ctx, query, user.Username, user.Email, user.Password).Scan(&user.Id, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		return err
	}
	return nil
}
