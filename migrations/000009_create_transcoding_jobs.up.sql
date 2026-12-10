CREATE TABLE transcoding_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    video_id UUID NOT NULL REFERENCES videos (id) ON DELETE CASCADE,
    source_generation TEXT NOT NULL, -- This contains the video upload id
    source_object_key TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'PENDING' CHECK (
        status IN (
            'PENDING',
            'PROCESSING',
            'RETRY_PENDING',
            'COMPLETED',
            'FAILED'
        )
    ),
    execution_token UUID,
    attempt_count INT NOT NULL DEFAULT 0 CHECK (attempt_count >= 0),
    max_attempts INT NOT NULL DEFAULT 3 CHECK (max_attempts > 0),
    worker_id TEXT,
    next_retry_at TIMESTAMP NOT NULL DEFAULT now(),
    result_manifest_key TEXT,
    result_thumbnail_key TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT now(),
    updated_at TIMESTAMP NOT NULL DEFAULT now(),
    started_at TIMESTAMP,
    finished_at TIMESTAMP,
    lease_expires_at TIMESTAMP,
    heartbeat_at TIMESTAMP,
    last_error TEXT,
    UNIQUE (video_id, source_generation),
    CHECK (attempt_count <= max_attempts),
    CHECK (
        CASE
            WHEN status = 'PROCESSING' THEN execution_token IS NOT NULL
            AND lease_expires_at IS NOT NULL
            ELSE TRUE
        END
    )
);