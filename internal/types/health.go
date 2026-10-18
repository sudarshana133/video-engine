package types

type HealthResponse struct {
	Status string `json:"status"`
	Db     string `json:"db"`
	Redis  string `json:"redis"`
}
