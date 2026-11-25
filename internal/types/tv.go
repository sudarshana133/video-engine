package types

type CreateSeriesRequest struct {
	Name        string `json:"name" validate:"required"`
	Description string `json:"description" validate:"required"`
}

type CreateSeriesResponse struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type TvShow struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type CreateSeasonRequest struct {
	Name        string `json:"name" validate:"required"`
	ReleaseYear int    `json:"release_year" validate:"required"`
}

type CreateSeasonResponse struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	ReleaseYear int    `json:"release_year"`
	SeriesId    string `json:"series_id"`
}

type TvSeason struct {
	Id          string           `json:"id"`
	Name        string           `json:"name"`
	ReleaseYear int              `json:"release_year"`
	SeriesId    string           `json:"series_id"`
	Episodes    []*VideoResponse `json:"episodes"`
}

type Season struct {
	Id          string `json:"id"`
	Name        string `json:"name"`
	ReleaseYear int    `json:"release_year"`
}

type TvShowWithSeasons struct {
	Id          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Seasons     []*Season `json:"seasons"`
}
