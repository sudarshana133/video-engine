package postgres

import (
	"context"
	"database/sql"

	"github.com/sudarshana133/video-engine/internal/types"
)

type TvRepository struct {
	db *sql.DB
}

func NewTvRepository(db *sql.DB) *TvRepository {
	return &TvRepository{
		db: db,
	}
}

func (tv *TvRepository) CreateTvSeries(ctx context.Context, newTvSeries *types.CreateSeriesRequest) (*types.CreateSeriesResponse, error) {
	query := `
		INSERT INTO series (name, description)
		VALUES ($1,$2)
		RETURNING id, name, description
	`

	var response types.CreateSeriesResponse
	err := tv.db.QueryRowContext(ctx, query, newTvSeries.Name, newTvSeries.Description).Scan(&response.Id, &response.Name, &response.Description)

	if err != nil {
		return nil, err
	}

	return &response, nil
}
