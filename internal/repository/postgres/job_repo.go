package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/sudarshana133/video-engine/internal/types"
)

type JobRepository struct {
	db *sql.DB
}

func NewJobRepository(db *sql.DB) *JobRepository {
	return &JobRepository{
		db: db,
	}
}

type rowScanner interface {
	Scan(dest ...any) error
}

const jobSelectColumns = `
	id, video_id, source_generation, source_object_key,
	status, attempt_count, max_attempts, next_retry_at,
	created_at, updated_at, worker_id, result_manifest_key,
	result_thumbnail_key, started_at, finished_at
`

func scanTranscodingJob(s rowScanner) (*types.TranscodingJob, error) {
	var job types.TranscodingJob
	err := s.Scan(
		&job.ID,
		&job.VideoId,
		&job.SourceGeneration,
		&job.SourceObjectKey,
		&job.Status,
		&job.AttemptCount,
		&job.MaxAttempts,
		&job.NextRetryAt,
		&job.CreatedAt,
		&job.UpdatedAt,
		&job.WorkerId,
		&job.ResultManifestKey,
		&job.ResultThumbnailKey,
		&job.StartedAt,
		&job.FinishedAt,
	)
	if err != nil {
		return nil, err
	}
	return &job, nil
}

func (jbr *JobRepository) CreateJob(ctx context.Context, input *types.CreateJobInput) (*types.TranscodingJob, bool, error) {
	maxAttempts := input.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = 3
	}

	insertQuery := `
		INSERT INTO transcoding_jobs (video_id, source_generation, source_object_key, max_attempts)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (video_id, source_generation) DO NOTHING
		RETURNING ` + jobSelectColumns

	job, err := scanTranscodingJob(
		jbr.db.QueryRowContext(ctx, insertQuery, input.VideoId, input.SourceGeneration, input.SourceObjectKey, maxAttempts),
	)
	if err == nil {
		return job, true, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, false, err
	}

	selectQuery := `
		SELECT ` + jobSelectColumns + `
		FROM transcoding_jobs
		WHERE video_id = $1 AND source_generation = $2
	`
	job, err = scanTranscodingJob(
		jbr.db.QueryRowContext(ctx, selectQuery, input.VideoId, input.SourceGeneration),
	)
	if err != nil {
		return nil, false, err
	}
	return job, false, nil
}

func (jbr *JobRepository) GetJob(ctx context.Context, jobId string) (*types.TranscodingJob, error) {
	query := ` SELECT ` + jobSelectColumns + ` FROM transcoding_jobs WHERE id=$1 `

	job, err := scanTranscodingJob(
		jbr.db.QueryRowContext(ctx, query, jobId),
	)
	if err != nil {
		return nil, err
	}
	return job, nil
}

func (jbr *JobRepository) ClaimNextJob(ctx context.Context, workerId string) (*types.TranscodingJob, error) {
	query := `
		WITH candidate AS (
			SELECT id
			FROM transcoding_jobs
			WHERE status IN ('PENDING','RETRY_PENDING')
			AND next_retry_at <= now()
			AND attempt_count < max_attempts
			ORDER BY next_retry_at, created_at, id
			FOR UPDATE SKIP LOCKED
			LIMIT 1
		)

		UPDATE transcoding_jobs AS j
		SET status = 'PROCESSING',
			attempt_count = j.attempt_count + 1,
			worker_id = $1,
			started_at = COALESCE(j.started_at, now()),
			updated_at = now()
		FROM candidate
		WHERE j.id = candidate.id
		RETURNING j.id, j.video_id, j.source_generation, j.source_object_key,
			j.status, j.attempt_count, j.max_attempts, j.next_retry_at,
			j.created_at, j.updated_at, j.worker_id, j.result_manifest_key,
			j.result_thumbnail_key, j.started_at, j.finished_at
	`

	job, err := scanTranscodingJob(
		jbr.db.QueryRowContext(ctx, query, workerId),
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return job, nil
}

func (jbr *JobRepository) CompleteJob(ctx context.Context, input *types.CompleteJobInput) (*string, error) {
	// Start trasaction
	tx, err := jbr.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	jobQuery := `
		UPDATE transcoding_jobs
		SET status = 'COMPLETED',
			result_manifest_key = $2,
		 	result_thumbnail_key = $3,
		  	finished_at = now(),
		   	updated_at = now(),
		    worker_id = NULL
	    WHERE id = $1 AND status = 'PROCESSING'
	    RETURNING video_id`

	var videoId string
	err = tx.QueryRowContext(ctx, jobQuery, input.JobId, input.ManifestKey, input.ThumbnailKey).Scan(&videoId)
	if err != nil {
		return nil, err
	}

	videoQuery := `
		UPDATE videos
		SET status='published', duration_seconds=$2, thumbnail_url=$3, stream_url=$4
		WHERE id=$1
		RETURNING season_id
	`

	var seasonId *string
	err = tx.QueryRowContext(ctx, videoQuery, videoId, input.DurationSeconds, input.ThumbnailKey, input.ManifestKey).Scan(&seasonId)

	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return seasonId, nil
}

func (jbr *JobRepository) FailAttempt(ctx context.Context, jobId string, retryable bool, retryDelay time.Duration) error {
	query := `
		UPDATE transcoding_jobs
		SET status = CASE
				WHEN $2::boolean AND attempt_count < max_attempts THEN 'RETRY_PENDING'
				ELSE 'FAILED'
			END,
			next_retry_at = CASE
				WHEN $2::boolean AND attempt_count < max_attempts THEN now() + ($3 * interval '1 second')
				ELSE next_retry_at
			END,
			finished_at = CASE
				WHEN $2::boolean AND attempt_count < max_attempts THEN NULL
				ELSE now()
			END,
			worker_id = NULL,
			updated_at = now()
		WHERE id = $1 AND status = 'PROCESSING'
	`

	res, err := jbr.db.ExecContext(ctx, query, jobId, retryable, retryDelay.Seconds())
	if err != nil {
		return err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return errors.New("job not found or not in processing state")
	}

	return nil
}
