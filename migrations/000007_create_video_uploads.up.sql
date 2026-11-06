CREATE TYPE upload_session_status AS ENUM (
    'initiated',
    'queued',
    'completed',
    'aborted',
    'expired'
);

CREATE TABLE video_uploads (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    video_id UUID NOT NULL REFERENCES videos (id) ON DELETE CASCADE,
    upload_id VARCHAR(255) NOT NULL,
    status upload_session_status NOT NULL DEFAULT 'initiated',
    storage_key VARCHAR(255) NOT NULL,
    file_size_bytes BIGINT NOT NULL,
    part_size_bytes BIGINT NOT NULL,
    total_parts INT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT now()
);
