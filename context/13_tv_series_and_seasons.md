# Step 13: TV Shows & Series Architecture, Endpoints & Code Reuse

## 1. Overview & Objective

The goal is to introduce **TV Shows (Series, Seasons, and Episodes)** to the streaming platform while maximizing reuse of the existing movie ingestion, processing, streaming, and watch-progress infrastructure.

In this architecture:

- An **Episode** is simply a `videos` row where `video_type = 'tv'` and `season_id` is populated.
- A **Movie** is a `videos` row where `video_type = 'movie'` and `season_id IS NULL`.
- All video transcode pipelines, multipart chunk uploads, S3 storage keys, CloudFront HLS streaming, and watch progress tracking work **identically** for episodes as they do for movies.

---

## 2. Data Model & Relationships

```
+--------------------+
|       series       |
+--------------------+
| id (UUID)          |
| name (TEXT)        |
| description (TEXT) |
+--------------------+
          |
          | 1 : N
          v
+-----------------------+
|        seasons        |
+-----------------------+
| id (UUID)             |
| series_id (UUID, FK)  |
| name (TEXT)           |
| release_year (INT)    |
+-----------------------+
          |
          | 1 : N
          v
+-------------------------------------------------------+
|                        videos                         |
|                   (Movies & Episodes)                 |
+-------------------------------------------------------+
| id (UUID)                                             |
| title (VARCHAR)                                       |
| description (TEXT)                                    |
| duration_seconds (INT)                                |
| video_type ('movie' | 'tv')                           |
| status ('draft' | 'queued' | 'published')             |
| season_id (UUID, FK, NULLABLE) <--- Links to seasons   |
| episode_number (INT, optional/recommended)            |
| ... stream_url, thumbnail_url, etc.                   |
+-------------------------------------------------------+
```

---

## 3. Required Endpoints Specification & Implementation Checklist

### Series Management (CRUD & Browsing)

#### 1. `POST /v1/series` (Protected, Admin)

- [x] Handler & route registration: `POST /v1/series`
- [x] Request body validation (`CreateSeriesRequest`)
- [x] Service layer & DB insert query in `series` table
- [x] Invalidate series list cache

Creates a new TV series.

- **Request Body**:
  ```json
  {
    "name": "Breaking Bad",
    "description": "A high school chemistry teacher turned methamphetamine manufacturer."
  }
  ```
- **Response `201 Created`**:
  ```json
  {
    "id": "uuid-series-1",
    "name": "Breaking Bad",
    "description": "A high school chemistry teacher turned methamphetamine manufacturer."
  }
  ```

#### 2. `GET /v1/series` (Public)

- [x] Handler & route registration: `GET /v1/series`
- [x] Repository query `SELECT id, name, description FROM series`
- [x] Redis caching layer (`catalog:series` key)

Lists all series (with optional search/pagination).

- **Response `200 OK`**:
  ```json
  [
    {
      "id": "uuid-series-1",
      "name": "Breaking Bad",
      "description": "..."
    }
  ]
  ```

#### 3. `GET /v1/series/{id}` (Public)

- [ ] Handler & route registration: `GET /v1/series/{id}`
- [ ] Repository query to fetch series by ID along with its list of seasons (without episodes)
- [ ] Format response structure (`SeriesDetailResponse` with season metadata)
- [ ] Redis caching layer (`catalog:series:{id}`)

Fetches series details including only its season summaries (IDs, names, release years). Episodes are loaded on-demand per season via `GET /v1/seasons/{id}`.

- **Response `200 OK`**:
  ```json
  {
    "id": "uuid-series-1",
    "name": "Breaking Bad",
    "description": "...",
    "seasons": [
      {
        "id": "uuid-season-1",
        "name": "Season 1",
        "release_year": 2008
      },
      {
        "id": "uuid-season-2",
        "name": "Season 2",
        "release_year": 2009
      }
    ]
  }
  ```

---

### Season Management

#### 4. `POST /v1/series/{id}/seasons` (Protected, Admin)

- [x] Handler & route registration: `POST /v1/series/{id}/seasons`
- [x] Request body validation (`CreateSeasonRequest`)
- [x] Validate parent series exists
- [x] Repository insert query into `seasons` table
- [x] Invalidate series cache (`catalog:series:{id}`)

Adds a new season under a given series.

- **Request Body**:
  ```json
  {
    "name": "Season 1",
    "release_year": 2008
  }
  ```
- **Response `201 Created`**:
  ```json
  {
    "id": "uuid-season-1",
    "series_id": "uuid-series-1",
    "name": "Season 1",
    "release_year": 2008
  }
  ```

#### 5. `GET /v1/seasons/{id}` (Public)

- [x] Handler & route registration: `GET /v1/seasons/{id}`
- [x] Repository query to fetch season info and related episodes from `videos`
- [x] Return populated `SeasonWithEpisodes` response

Fetches a single season and its list of episode videos.

- **Response `200 OK`**:
  ```json
  {
    "id": "uuid-season-1",
    "series_id": "uuid-series-1",
    "name": "Season 1",
    "release_year": 2008,
    "episodes": [ ... ]
  }
  ```

---

### Episode Management (Reusing `videos` Table & Pipeline)

#### 6. `POST /v1/videos` (Protected, Admin - _Updated_)

- [x] Update `CreateVideoRequest` struct with `SeasonID *string`
- [x] Update `VideoResponse` struct with `SeasonID *string`
- [x] Update `INSERT INTO videos` query to store `season_id`
- [x] If `season_id` is provided, validate foreign key in `seasons` table and set `video_type = 'tv'`
- [x] Invalidate cache for parent season/series

When creating an episode, reuse `POST /v1/videos` by providing `video_type: "tv"` and `season_id`.

- **Request Body**:
  ```json
  {
    "title": "Pilot",
    "description": "Walter White discovers he has terminal lung cancer...",
    "release_year": 2008,
    "duration_seconds": 3480,
    "video_type": "tv",
    "season_id": "uuid-season-1",
    "status": "draft",
    "genre_ids": ["uuid-drama", "uuid-thriller"]
  }
  ```
- **Response `201 Created`**: Returns created episode video record.

---

## 4. Code Reuse vs. New Code Breakdown

| Component                            | What to Re-use (Zero Changes or Minimal Adjustments)                                                                                                                                                    | What New Code to Add                                                                                                                                                                 |
| :----------------------------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | :----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Video Uploads & SQS Worker**       | **100% Reused**<br>• `/v1/videos/{id}/upload/initiate`<br>• `/v1/videos/{id}/upload/part-urls`<br>• `/v1/videos/{id}/upload/complete`<br>• SQS worker transcode, FFmpeg HLS generation, S3 storage keys | None! An episode is processed identical to a movie.                                                                                                                                  |
| **Streaming & CDN**                  | **100% Reused**<br>• `/v1/videos/{id}/stream`<br>• CloudFront token/signed URL & HLS master playlist delivery                                                                                           | None. Episodes stream using their `video_id`.                                                                                                                                        |
| **Watch Progress**                   | **100% Reused**<br>• `/v1/videos/{id}/progress`<br>• Resume playback at timestamp                                                                                                                       | None. Progress is keyed by `(user_id, video_id)`. Optional: add `series_id` helper later for "continue watching next episode".                                                       |
| **Catalog Filtering (`/v1/videos`)** | **Extend existing** query with query params:<br>• `GET /v1/videos?video_type=movie`<br>• `GET /v1/videos?video_type=tv&season_id=xxx`                                                                   | Add optional filter `season_id` and `video_type` in `GetVideos` SQL query.                                                                                                           |
| **Types (`internal/types`)**         | `Video`, `CreateVideoRequest`, `VideoResponse`                                                                                                                                                          | Add `SeasonID *string` to `CreateVideoRequest` & `VideoResponse`.<br>Add new structs: `Series`, `Season`, `CreateSeriesRequest`, `CreateSeasonRequest`, `SeriesDetailResponse`.      |
| **Repository Layer**                 | `VideoRepository` handles video CRUD, stream info, progress                                                                                                                                             | New `SeriesRepository` (or expand `VideoRepository`) for:<br>• `CreateSeries`, `GetSeries`, `GetSeriesByID`<br>• `CreateSeason`, `GetSeasonsBySeriesID`<br>• `GetEpisodesBySeasonID` |
| **Service Layer**                    | `VideoService` handles validation, cache invalidation                                                                                                                                                   | Add `CreateSeries`, `GetSeriesList`, `GetSeriesDetail`, `CreateSeason` methods (with Redis caching similar to `GetVideos`).                                                          |
| **Handler Layer**                    | Existing `VideoHandler` for video upload, streaming, progress                                                                                                                                           | Add `SeriesHandler` (or methods on `VideoHandler`) for `/v1/series` and `/v1/seasons` routes.                                                                                        |

---

## 5. Detailed Code Modifications Guide

### 1. `internal/types/video.go`

Add `SeasonID` to existing video structs:

```go
type CreateVideoRequest struct {
    Title           string    `json:"title" validate:"required"`
    Description     string    `json:"description" validate:"required"`
    ReleaseYear     int       `json:"release_year" validate:"required"`
    DurationSeconds int       `json:"duration_seconds" validate:"required"`
    VideoType       VideoType `json:"video_type"`
    Status          Status    `json:"status" validate:"required"`
    Genre_IDs       []string  `json:"genre_ids" validate:"required"`
    SeasonID        *string   `json:"season_id,omitempty"` // <-- NEW (nullable for movies)
}

type VideoResponse struct {
    // ... existing fields ...
    SeasonID     *string   `json:"season_id,omitempty"` // <-- NEW
    Genres       []Genre   `json:"genres"`
}
```

Add Series & Season structs:

```go
type Series struct {
    ID          string    `json:"id"`
    Name        string    `json:"name"`
    Description string    `json:"description"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

type Season struct {
    ID          string    `json:"id"`
    SeriesID    string    `json:"series_id"`
    Name        string    `json:"name"`
    ReleaseYear int       `json:"release_year"`
    CreatedAt   time.Time `json:"created_at"`
    UpdatedAt   time.Time `json:"updated_at"`
}

type CreateSeriesRequest struct {
    Name        string `json:"name" validate:"required"`
    Description string `json:"description" validate:"required"`
}

type CreateSeasonRequest struct {
    Name        string `json:"name" validate:"required"`
    ReleaseYear int    `json:"release_year" validate:"required"`
}

type SeasonSummary struct {
    ID          string `json:"id"`
    Name        string `json:"name"`
    ReleaseYear int    `json:"release_year"`
}

type SeriesDetailResponse struct {
    Series
    Seasons []*SeasonSummary `json:"seasons"`
}
```

---

### 2. `internal/repository/postgres/video_repo.go`

Modify `CreateVideo` and `GetVideos` to support `season_id`:

- `INSERT INTO videos (... season_id) VALUES (... $X)`
- Modify `GetVideos(ctx, filter)` to support filtering by `video_type = 'movie'` or `season_id = $1`.

Implement TV Series database queries:

```sql
-- Create Series
INSERT INTO series (name, description) VALUES ($1, $2) RETURNING id, name, description;

-- Create Season
INSERT INTO seasons (name, series_id, release_year) VALUES ($1, $2, $3) RETURNING id, name, series_id, release_year;

-- Get Series Detail (fetch series, then join or query seasons + videos)
SELECT id, name, description FROM series WHERE id = $1;
SELECT id, name, series_id, release_year FROM seasons WHERE series_id = $1;
SELECT id, title, duration_seconds, status, thumbnail_url, season_id FROM videos WHERE season_id = ANY($1);
```

---

### 3. `internal/service/video.go`

Reuse existing Redis caching helper:

- Key `constants.SeriesCacheKey = "catalog:series"`
- Invalidate cache when new series or season is added.

---

### 4. `internal/handlers/video.go` (or `series.go`)

Register new routes in mux:

```go
mux.HandleFunc("GET /v1/series", h.GetSeriesList)
mux.HandleFunc("GET /v1/series/{id}", h.GetSeriesDetail)
mux.HandleFunc("POST /v1/series", authMiddleware.RequireAuthFunc(h.CreateSeries))
mux.HandleFunc("POST /v1/series/{id}/seasons", authMiddleware.RequireAuthFunc(h.CreateSeason))
```

---

## 6. Verification & End-to-End Flow

1. **Create Series**: `POST /v1/series` -> returns `series_id`.
2. **Create Season**: `POST /v1/series/{series_id}/seasons` -> returns `season_id`.
3. **Register Episode**: `POST /v1/videos` with `"video_type": "tv"` and `"season_id": "<season_id>"` -> returns `video_id`.
4. **Upload Episode File**: Call existing `/v1/videos/{video_id}/upload/initiate` -> upload S3 parts -> `/v1/videos/{video_id}/upload/complete`.
5. **Worker Processing**: Worker automatically transcodes and sets `status = 'published'`.
6. **Browse Series**: Call `GET /v1/series/{series_id}` -> see season hierarchy with episode listed.
7. **Stream Episode**: Call `GET /v1/videos/{video_id}/stream` -> plays HLS stream identical to movies.
