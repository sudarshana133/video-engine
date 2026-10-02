# Step 05: Media Processing Pipeline & HLS Transcoding (FFmpeg)

## 1. Overview & Objective

You now have a **production-ready direct media upload service**:

- Control plane (Go API) and data plane (FloCI / S3) are completely decoupled.
- Multi-gigabyte videos stream straight to object storage without touching your Go server's RAM or CPU.
- Uploads are cryptographically authorized and verified with `HeadObject`.

Now we enter **Phase 5— Media Processing Pipeline** from [`idea.md`](file:///Users/sudarshanavsharma/Downloads/coding/video-engine/idea.md#L444-L508).

---

### Why Can't We Just Stream the Raw `.mp4`?

A raw `.mp4` file is **not how Netflix or YouTube streams video**:

1. **No Bandwidth Adaptation**: A user on a subway with a weak 4G connection will buffer constantly trying to download a 4GB 1080p file.
2. **Buffering Latency**: Standard MP4 requires downloading the entire file header (`moov` atom) before playback can even start.
3. **No Dynamic Switching**: If network conditions drop from WiFi to 3G, MP4 cannot switch to a lower bitrate on the fly.

### The Solution: Apple HLS (HTTP Live Streaming) & ABR

We transcode the single raw `.mp4` file into **Adaptive Bitrate (ABR)** streams packaged with **HLS**:

- The video is cut into tiny **6-second segments** (`segment_000.ts`, `segment_001.ts`, etc.).
- Multiple resolutions are generated: **360p**, **720p**, and **1080p**.
- A **`master.m3u8`** playlist directs the video player to dynamically switch resolutions depending on the user's current internet speed.

---

## 2. Storage Hierarchy in FloCI / S3

After processing, each video in your S3 bucket will have this clean layout:

```text
videos (Bucket)
│
├── raw/
│   └── {video_id}.mp4                   <-- Original raw upload
│
└── hls/{video_id}/
    ├── master.m3u8                      <-- Master playlist (links 360p, 720p, 1080p)
    ├── thumbnails/
    │   └── thumbnail.jpg                <-- Video preview image
    ├── 360p/
    │   ├── playlist.m3u8                <-- 360p resolution playlist
    │   ├── segment_000.ts               <-- 6-second video chunks
    │   ├── segment_001.ts
    │   └── ...
    ├── 720p/
    │   ├── playlist.m3u8
    │   └── segment_000.ts ...
    └── 1080p/
        ├── playlist.m3u8
        └── segment_000.ts ...
```

---

## 3. End-to-End Media Processing Flow

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant API as Go API<br/>(internal/service)
    participant Worker as Media Processor<br/>(internal/media)
    participant FloCI as FloCI S3<br/>(Object Storage)
    participant DB as PostgreSQL<br/>(Database)

    Client->>API: POST /v1/videos/{id}/upload-complete
    activate API
    API->>FloCI: HeadObject(raw_key)
    FloCI-->>API: 200 OK (File Exists)
    API->>DB: UPDATE videos SET status = 'processing'
    API-->>Client: 200 OK {"message": "upload confirmed, processing started"}
    deactivate API

    Note over Worker,FloCI: Processing starts (initially in-process goroutine)
    activate Worker
    Worker->>DB: UPDATE status = 'processing'
    Worker->>FloCI: Download raw/{video_id}.mp4 to temp directory
    FloCI-->>Worker: Raw MP4 bytes

    Worker->>Worker: 1. ffprobe: extract duration, resolution, codecs
    Worker->>Worker: 2. ffmpeg: generate thumbnail at 00:00:05
    Worker->>Worker: 3. ffmpeg: transcode & segment into 360p, 720p, 1080p HLS
    Worker->>Worker: 4. Generate master.m3u8 manifest

    Worker->>FloCI: Upload all HLS files & thumbnails to hls/{video_id}/...
    FloCI-->>Worker: Uploads complete

    Worker->>DB: UPDATE videos SET status = 'published', duration_seconds = D, thumbnail_url = T
    Worker->>Worker: Cleanup local temp directory (os.RemoveAll)
    deactivate Worker
```

---

## 4. Key Media Engineering Concepts to Learn

### 1. Codecs (H.264 & AAC)

- **Video Codec**: `libx264` (H.264). Universally supported on all browsers, mobile devices, Smart TVs, and Safari/Chrome.
- **Audio Codec**: `aac`. Standard high-fidelity stereo compression.

### 2. Group of Pictures (GOP) & Keyframes

In adaptive streaming, switching between 360p and 720p must be seamless without screen tearing. To do this, **every rendition must have keyframes at the exact same second** (e.g. keyframe every 2 seconds: `-g 48 -keyint_min 48` for 24fps).

### 3. Segment Duration (`-hls_time 6`)

Each chunk is 6 seconds. Small chunks allow fast quality switching, while avoiding too many HTTP requests.

---

## 5. Local Setup: Installing FFmpeg

Verify that `ffmpeg` and `ffprobe` are available on your system:

```bash
# On macOS:
brew install ffmpeg

# Verify:
ffmpeg -version
ffprobe -version
```

---

## 6. Target Directory & File Plan

```text
internal/
├── media/
│   ├── ffmpeg.go           # Executes ffmpeg commands via exec.CommandContext
│   ├── probe.go            # Uses ffprobe to read metadata (duration, width, height)
│   └── hls.go              # Transcoding profiles (360p, 720p, 1080p) & manifest builder
├── storage/
│   └── storage.go          # Add DownloadObject & UploadDirectory helpers to StorageService
└── service/
    └── media.go            # Orchestrates: Download -> Probe -> Transcode -> Upload -> DB Update
```

---

## 7. Developer Implementation Checklist

1. [ ] Install `ffmpeg` via Homebrew (`brew install ffmpeg`).
2. [ ] Add `DownloadObject(ctx, key, localPath)` to `StorageRepository` in `internal/storage/s3/s3.go`.
3. [ ] Add `UploadDirectory(ctx, localDir, s3Prefix)` to `StorageRepository` to recursively upload the generated HLS files to FloCI.
4. [ ] Build `ffprobe` wrapper in `internal/media/probe.go` to extract video duration.
5. [ ] Build `ffmpeg` HLS transcoding command in `internal/media/hls.go`.
6. [ ] Wire the processor into `POST /v1/videos/{id}/upload-complete` (triggering as a background goroutine for now, before we introduce SQS/Queues in Phase 5).
7. [ ] Verify HLS playback in browser or VLC!

---

## 8. What Comes After This?

- **Step 06: Playback & Streaming APIs (`GET /v1/videos/{id}/stream`)**:
  - Exposing the `master.m3u8` URL.
  - Playing the stream inside a Next.js / Video.js web player with adaptive quality switching.
