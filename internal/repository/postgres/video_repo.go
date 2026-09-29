package postgres

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sudarshana133/video-engine/internal/types"
)

type VideoRepository struct {
	db *sql.DB
}

func NewVideoRepository(db *sql.DB) *VideoRepository {
	return &VideoRepository{db: db}
}

func (vh *VideoRepository) GetGenres(ctx context.Context) ([]*types.Genre, error) {
	query := `
		SELECT id, name, slug, created_at FROM genres
	`
	rows, err := vh.db.QueryContext(ctx, query)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var genres []*types.Genre

	for rows.Next() {
		var genre types.Genre

		if err := rows.Scan(&genre.ID, &genre.Name, &genre.Slug, &genre.CreatedAt); err != nil {
			return nil, err
		}
		genres = append(genres, &genre)
	}

	return genres, nil
}

func (vh *VideoRepository) CreateGenre(ctx context.Context, newGenre *types.CreateGenre) (*types.Genre, error) {
	query := `
		INSERT INTO genres (name, slug)
		VALUES ($1, $2)
		RETURNING id, name, slug, created_at, updated_at
		`

	var genre types.Genre
	err := vh.db.QueryRowContext(ctx, query, &newGenre.Name, &newGenre.Slug).Scan(&genre.ID, &genre.Name, &genre.Slug, &genre.CreatedAt, &genre.UpdatedAt)

	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			switch pgErr.ConstraintName {
			case "genres_name_key":
				{
					return nil, types.ErrDuplicateName
				}
			case "genres_slug_key":
				{
					return nil, types.ErrDuplicateSlug
				}
			}
			return nil, pgErr
		}
		return nil, err
	}

	return &genre, nil
}
