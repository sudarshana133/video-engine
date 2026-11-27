CREATE TABLE series (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    name TEXT NOT NULL UNIQUE,
    description TEXT NOT NULL
);

-- Link season to series -> 1 series to many seasons
CREATE TABLE seasons (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid (),
    name TEXT NOT NULL,
    series_id UUID NOT NULL REFERENCES series (id) ON DELETE CASCADE,
    release_year INT NOT NULL,
    UNIQUE(series_id, name)
);

-- Add season_id in videos table to link with series and season_id can be null for movies
ALTER TABLE videos
ADD COLUMN season_id UUID REFERENCES seasons (id) ON DELETE CASCADE;
