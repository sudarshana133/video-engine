package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/sudarshana133/video-engine/internal/middleware"
	"github.com/sudarshana133/video-engine/internal/service"
	"github.com/sudarshana133/video-engine/internal/types"
	"github.com/sudarshana133/video-engine/internal/utils/response"
)

type TvHandler struct {
	tvService *service.TvService
}

func NewTvHandler(tvService *service.TvService) *TvHandler {
	return &TvHandler{
		tvService: tvService,
	}
}

func (tvh *TvHandler) RegisterRoutes(mux *http.ServeMux, authMiddleware *middleware.AuthMiddleware) {
	// Public routes
	mux.HandleFunc("GET /v1/series", tvh.GetTvShows)

	// Protected routes
	mux.HandleFunc("POST /v1/series", authMiddleware.RequireAuthFunc(tvh.CreateTvSeries))
}

func (tvh *TvHandler) CreateTvSeries(w http.ResponseWriter, r *http.Request) {
	var newTvShow types.CreateSeriesRequest

	err := json.NewDecoder(r.Body).Decode(&newTvShow)

	if errors.Is(err, io.EOF) {
		response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("empty body")))
		return
	}

	if err != nil {
		response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
		return
	}

	if err := validator.New().Struct(newTvShow); err != nil {
		validationErrs := err.(validator.ValidationErrors)
		response.WriteJson(w, http.StatusBadRequest, response.ValidationError(validationErrs))
		return
	}

	tvShow, err := tvh.tvService.CreateTvSeries(r.Context(), &newTvShow)

	// If cache invalidation fails, we log the error but do not return it to the client, as the genre creation was successful.
	if err != nil {
		response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
		return
	}

	response.WriteJson(w, http.StatusCreated, tvShow)
}

func (tvh *TvHandler) GetTvShows(w http.ResponseWriter, r *http.Request) {
	tvShows, err := tvh.tvService.GetTvShows(r.Context())
	if err != nil {
		response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
		return
	}
	response.WriteJson(w, http.StatusOK, tvShows)
}
