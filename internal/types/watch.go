package types

import "time"

type WatchProgress struct {
	VideoId         string    `json:"video_id"`
	ProgressSeconds int       `json:"progress_seconds"`
	Completed       bool      `json:"completed"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type UpdateProgressRequest struct {
	ProgressSeconds int `json:"progress_seconds" validate:"min=0"`
}

type UpdateProgressResponse struct {
	VideoId         string `json:"video_id"`
	ProgressSeconds int    `json:"progress_seconds"`
	Completed       bool   `json:"completed"`
}
