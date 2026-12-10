package types

import "time"

type JobStatus string

const (
	JobPending      JobStatus = "PENDING"
	JobProcessing   JobStatus = "PROCESSING"
	JobRetryPending JobStatus = "RETRY_PENDING"
	JobComplete     JobStatus = "COMPLETED"
	JobFailed       JobStatus = "FAILED"
)

type TranscodingJob struct {
	ID                 string     `json:"id"`
	VideoId            string     `json:"video_id"`
	SourceGeneration   string     `json:"source_generation"`
	SourceObjectKey    string     `json:"source_object_key"`
	Status             JobStatus  `json:"status"`
	AttemptCount       int16      `json:"attempt_count"`
	MaxAttempts        int16      `json:"max_attempts"`
	NextRetryAt        time.Time  `json:"next_retry_at"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	WorkerId           *string    `json:"worker_id"`
	ResultManifestKey  *string    `json:"result_manifest_key"`
	ResultThumbnailKey *string    `json:"result_thumbnail_key"`
	StartedAt          *time.Time `json:"started_at"`
	FinishedAt         *time.Time `json:"finished_at"`
	ExecutionToken     *string    `json:"execution_token"`
	LeaseExpiresAt     *time.Time `json:"lease_expires_at"`
	HeartBeatAt        *time.Time `json:"heart_beat_at"`
	LastError          *string    `json:"last_error"`
}

type CreateJobInput struct {
	VideoId          string `json:"video_id" validate:"required"`
	SourceGeneration string `json:"source_generation" validate:"required"`
	SourceObjectKey  string `json:"source_object_key" validate:"required"`
	MaxAttempts      int16  `json:"max_attempts"`
}

type CompleteJobInput struct {
	JobId           string
	DurationSeconds int
	ManifestKey     string
	ThumbnailKey    string
	ExecutionToken  string
}

type RenewJobInput struct {
	JobId          string
	ExecutionToken string
	LeaseDuration  time.Duration
}
