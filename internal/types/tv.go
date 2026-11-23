package types

type CreateSeriesRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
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
