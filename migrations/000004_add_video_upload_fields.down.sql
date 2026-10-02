ALTER TABLE videos
DROP COLUMN IF EXISTS raw_file_key,
DROP COLUMN IF EXISTS file_size_bytes;
