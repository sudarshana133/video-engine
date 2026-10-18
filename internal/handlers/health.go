package handlers

import (
	"net/http"

	"github.com/sudarshana133/video-engine/internal/service"
	"github.com/sudarshana133/video-engine/internal/utils/response"
)

type HealthHandler struct {
	healthService *service.HealthService
}

func NewHealthHandler(healthService *service.HealthService) *HealthHandler {
	return &HealthHandler{
		healthService: healthService,
	}
}

func (h *HealthHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /health", h.Health)
}

func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	res := h.healthService.GetHealth(r.Context())
	var status int

	if res.Status == "down" {
		status = http.StatusServiceUnavailable
	} else {
		status = http.StatusOK
	}

	response.WriteJson(w, status, res)
}
