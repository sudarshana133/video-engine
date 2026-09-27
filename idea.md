# Video Streaming Platform — Project Blueprint

## 1. Project Vision

Build a production-oriented, Netflix-like video streaming platform from scratch.

The primary purpose is **not merely to build a working streaming website**. The project is intended as a long-term engineering learning project focused on:

* Advanced backend engineering
* Go
* Distributed systems
* High-performance APIs
* Video streaming architecture
* Media processing
* AWS
* S3-compatible object storage
* Caching
* Queues and asynchronous processing
* CDN architecture
* Observability
* Load testing
* Performance optimization
* Scalability
* Event-driven architecture
* Eventually recommendation systems

The system should evolve gradually from a simple monolithic application into a production-style distributed architecture.

---

# 2. Core Technology Stack

## Frontend

* Next.js
* TypeScript
* React
* HLS-compatible video player

## Backend

* Go
* REST APIs initially
* PostgreSQL
* Redis
* Background workers
* FFmpeg

## Storage

Primary development storage:

* FloCI / S3-compatible object storage

The storage abstraction should be designed around the S3 API so that the system can later use:

* AWS S3
* FloCI
* Other S3-compatible storage

without major application changes.

## AWS

AWS will be introduced progressively rather than all at once.

Potential services:

* S3
* CloudFront
* RDS
* ElastiCache
* SQS
* ECS
* ECR
* Application Load Balancer
* CloudWatch
* IAM
* Secrets Manager
* Route 53
* VPC
* Auto Scaling
* EventBridge
* Lambda
* Step Functions
* potentially MediaConvert

Services should only be introduced when the project encounters a problem they solve.

## Media

* FFmpeg
* HLS
* Multiple video resolutions
* Adaptive bitrate streaming
* Video thumbnails
* Media metadata extraction

## Infrastructure

Initially:

* Local development
* Docker
* Docker Compose where useful

Later:

* AWS
* Containers
* ECS
* Load balancing
* Autoscaling
* CDN

---

# 3. Development Philosophy

The project is primarily a **learning project**, not a code-generation project.

The implementation should be written by the developer.

AI assistance should primarily be used for:

* Architecture review
* Design discussions
* Debugging
* Performance analysis
* Explaining concepts
* Reviewing proposed implementations
* Identifying failure modes
* Comparing architectural approaches
* AWS architecture guidance
* Database design review
* Security review
* Load-testing interpretation

The preferred workflow is:

```text
Design
   ↓
Implement
   ↓
Measure
   ↓
Break / Stress
   ↓
Investigate
   ↓
Optimize
   ↓
Measure again
```

Avoid receiving large completed implementations from AI unless a specific small implementation pattern is being studied.

---

# 4. Architectural Principle

Do not begin with microservices.

Start with a well-structured Go modular monolith.

Conceptually:

```text
Go Application
│
├── Auth
├── Users
├── Catalog
├── Videos
├── Uploads
├── Playback
├── Watch History
├── Media
└── Admin
```

The application should have clear internal boundaries.

Services should only be extracted later when there is a concrete architectural reason.

The goal is to understand:

> Why does a service need to exist?

rather than:

> Microservices are popular, therefore I should create microservices.

---

# 5. High-Level Architecture

Initial architecture:

```text
Next.js
    │
    │ HTTP
    ▼
Go API
    │
    ▼
PostgreSQL
```

Then:

```text
                    Next.js
                       │
                       ▼
                    Go API
                       │
              ┌────────┼────────┐
              ▼        ▼        ▼
          PostgreSQL  Redis   S3/FloCI
```

Then media processing:

```text
                 Go API
                    │
                    ▼
             Upload completed
                    │
                    ▼
                  Queue
                    │
                    ▼
              Media Worker
                    │
                  FFmpeg
                    │
                    ▼
                S3/FloCI
```

Eventually:

```text
                         Internet
                            │
                            ▼
                       CloudFront
                       /         \
                      /           \
                   API             Video
                    │                │
                    ▼                ▼
                   ALB               S3
                    │
             ┌──────┴──────┐
             ▼             ▼
          Go API         Go API
             │             │
             └──────┬──────┘
                    │
          ┌─────────┼──────────┐
          ▼         ▼          ▼
       RDS       Redis        SQS
                                │
                                ▼
                         Media Workers
                                │
                              FFmpeg
                                │
                                ▼
                               S3
```

---

# 6. Product Scope

The platform should eventually support:

## Users

* Registration
* Login
* Logout
* Sessions
* Profiles
* Preferences

## Content

* Movies
* TV shows
* Seasons
* Episodes
* Genres
* Categories
* Metadata
* Posters
* Backdrops
* Trailers

## User functionality

* Watch video
* Continue watching
* Watch history
* My List
* Search
* Browse by genre
* Playback progress
* Resume playback

## Admin functionality

* Upload video
* Upload poster
* Add metadata
* Create movie/show
* Create seasons
* Create episodes
* Monitor processing
* Publish/unpublish content

## Streaming

* HLS
* Multiple resolutions
* Adaptive bitrate
* Video segments
* Master playlists
* CDN delivery

Later:

* Recommendations
* Personalization
* Analytics
* Event pipelines

---

# 7. Database

Primary database:

**PostgreSQL**

Initial entities:

```text
users
videos
genres
video_genres
shows
seasons
episodes
watch_history
watch_progress
```

Later:

```text
profiles
playlists
user_lists
video_assets
media_jobs
video_renditions
events
recommendations
```

Database design should prioritize:

* Correctness
* Constraints
* Appropriate normalization
* Query patterns
* Indexing
* Transaction boundaries
* Referential integrity

Do not prematurely optimize the schema.

Optimization should be driven by actual query behavior.

Important tool:

```text
EXPLAIN ANALYZE
```

---

# 8. Video Upload Architecture

Do not initially send large video files through the Go server.

Preferred architecture:

```text
Browser
   │
   │ request upload authorization
   ▼
Go API
   │
   │ presigned URL
   ▼
Browser
   │
   │ direct upload
   ▼
S3/FloCI
```

Go should primarily handle:

* Authorization
* Upload metadata
* Presigned URLs
* Upload state
* Validation
* Database records

The object storage system should handle the actual large-file transfer.

This introduces the concept of:

**Data plane vs control plane**

Go handles the control plane.

S3-compatible storage handles the data plane.

---

# 9. Media Processing Pipeline

Original upload:

```text
movie.mp4
```

Processing:

```text
                 movie.mp4
                     │
                     ▼
                   FFmpeg
                     │
          ┌──────────┼──────────┐
          ▼          ▼          ▼
        360p       720p       1080p
          │          │          │
          └──────────┼──────────┘
                     ▼
                    HLS
                     │
                     ▼
                   S3
```

Potential generated assets:

```text
master.m3u8

360p/
    playlist.m3u8
    segment001
    segment002
    ...

720p/
    playlist.m3u8
    ...

1080p/
    playlist.m3u8
    ...

thumbnails/
    thumbnail-001.jpg
    thumbnail-002.jpg
```

Learn:

* codecs
* bitrate
* GOP
* keyframes
* segment duration
* HLS manifests
* adaptive bitrate streaming
* transcoding cost
* storage cost

---

# 10. Asynchronous Processing

Video processing should not happen synchronously inside an HTTP request.

Avoid:

```text
POST /videos
    │
    ├── upload
    ├── transcode
    ├── thumbnails
    ├── packaging
    └── response
```

Instead:

```text
Upload
   │
   ▼
Object Storage
   │
   ▼
Job/Event
   │
   ▼
Queue
   │
   ▼
Worker
   │
   ├── FFmpeg
   ├── thumbnails
   ├── HLS packaging
   └── metadata extraction
   │
   ▼
Object Storage
   │
   ▼
Database status
```

Start with a simple local job mechanism.

Later introduce:

**AWS SQS**

This will be used to learn:

* asynchronous processing
* retries
* dead-letter queues
* idempotency
* visibility timeouts
* worker concurrency
* backpressure
* failure recovery

---

# 11. Streaming Architecture

The application server should not serve large video files directly.

Bad:

```text
Browser
   │
   ▼
Go API
   │
   ▼
Video
```

Preferred:

```text
Browser
   │
   ▼
CDN
   │
   ▼
S3
```

Go should provide:

* Playback authorization
* Video metadata
* Playback configuration
* Entitlements
* User-specific information

CDN/object storage should deliver:

* HLS manifests
* Video segments
* Images
* Static media

---

# 12. CDN

Introduce CloudFront after direct storage-based streaming works.

Study:

* Edge caching
* Origin
* Cache-Control
* Cache invalidation
* Cache hit ratio
* Origin requests
* Bandwidth
* Latency
* Cost

Experiment with:

```text
S3 → Client
```

versus:

```text
S3 → CloudFront → Client
```

Measure the differences.

---

# 13. Redis

Redis should be introduced when there is a demonstrated caching/use-case requirement.

Potential uses:

* Catalog caching
* Trending videos
* Session data
* Rate limiting
* Temporary state
* Distributed locks where justified

Study:

* Cache-aside
* TTL
* Cache invalidation
* Hot keys
* Cache stampedes
* Stale data
* Memory limits

Do not cache everything.

Every cache should have a reason.

---

# 14. AWS Learning Strategy

AWS should be learned through the project.

## Stage 1

Learn:

* IAM
* S3
* CloudFront

## Stage 2

Learn:

* RDS
* ElastiCache
* SQS

## Stage 3

Learn:

* ECR
* ECS
* ALB
* CloudWatch

## Stage 4

Learn:

* VPC
* Security Groups
* IAM Roles
* Secrets Manager
* Route 53
* Auto Scaling

## Stage 5

Explore only when useful:

* Lambda
* EventBridge
* Step Functions
* MediaConvert

The rule:

> Never introduce an AWS service merely because it is available.

Understand the problem first, then select the service.

---

# 15. Performance Engineering

Performance optimization is a major objective of the project.

Optimization should always follow:

```text
Hypothesis
    ↓
Measurement
    ↓
Change
    ↓
Measurement
    ↓
Comparison
```

Never optimize purely based on intuition.

Important metrics:

* Throughput
* Latency
* p50
* p95
* p99
* Error rate
* CPU
* Memory
* Network
* Database connections
* Cache hit ratio
* Queue depth
* Worker throughput

---

# 16. Planned Optimization Experiments

## PostgreSQL

Study:

* Indexes
* Composite indexes
* Covering indexes
* Query plans
* Joins
* Pagination
* Connection pools

Use:

```text
EXPLAIN ANALYZE
```

---

## Pagination

Compare:

```text
OFFSET / LIMIT
```

with:

```text
Cursor-based pagination
```

Measure behavior at large offsets.

---

## Go concurrency

Build worker systems and compare:

```text
1 worker
4 workers
16 workers
```

Measure:

* Throughput
* CPU
* Memory
* Latency

Learn when concurrency helps and when it creates contention.

---

## Database connection pooling

Experiment with:

* Max open connections
* Max idle connections
* Connection lifetime

Understand:

```text
Too few connections
    → queueing

Too many connections
    → database contention
```

---

## Redis

Compare:

```text
PostgreSQL only
```

against:

```text
Redis + PostgreSQL
```

Measure:

* Latency
* Throughput
* Database load
* Cache hit rate

---

## CDN

Measure:

* Cache hit ratio
* Origin traffic
* Latency
* Bandwidth
* Cost implications

---

# 17. Observability

Observability should eventually become a first-class component.

Track:

```text
HTTP latency
Database latency
Redis latency
S3 latency
Queue latency
FFmpeg processing time
Worker throughput
Playback startup time
Error rate
```

Technologies to explore:

* OpenTelemetry
* Structured logging
* Metrics
* Distributed tracing
* CloudWatch

The objective is to answer:

> Where exactly is the latency coming from?

rather than simply observing that something is slow.

---

# 18. Load Testing

Eventually introduce a load-testing tool such as k6.

Test progressively:

```text
100 concurrent users
500 concurrent users
1,000 concurrent users
5,000 concurrent users
```

Measure:

```text
RPS
p50
p95
p99
error rate
CPU
memory
database CPU
database connections
Redis hit ratio
queue depth
```

Use load tests to discover bottlenecks.

---

# 19. Recommendation System

Recommendations are a later phase.

Initially use deterministic sections:

```text
Trending
Popular
Recently Added
Genre
Continue Watching
```

Later collect user events:

```text
view
play
pause
completion
skip
search
like
add_to_list
```

Then:

```text
User events
    │
    ▼
Event pipeline
    │
    ▼
Analytics
    │
    ▼
Features
    │
    ▼
Recommendation system
```

Potential future technologies:

* Python
* Data processing
* Feature engineering
* ML models
* Batch processing
* Event-driven architecture

Python may therefore be introduced later for a specific subsystem rather than replacing Go.

---

# 20. Language Strategy

Primary backend language:

**Go**

Frontend:

**TypeScript / Next.js**

Potential future ML/recommendation language:

**Python**

The project does not require every component to use the same language.

Use the appropriate language for the problem.

---

# 21. Project Phases

## Phase 0 — Engineering Foundation

Learn:

* Go modules
* HTTP server
* configuration
* logging
* error handling
* middleware
* context
* graceful shutdown
* testing

---

## Phase 1 — Catalog

Build:

* Videos
* Genres
* Search
* Filtering
* Pagination
* Details pages

Learn:

* REST
* PostgreSQL
* SQL
* indexes
* query plans

---

## Phase 2 — Authentication

Build:

* Register
* Login
* Logout
* Sessions
* User profile

Learn:

* Authentication
* Authorization
* Sessions
* Cookies
* Password hashing
* Security

---

## Phase 3 — Upload

Build:

* Video creation
* Direct S3-compatible upload
* Upload state
* Metadata

Learn:

* Object storage
* Presigned URLs
* Multipart uploads
* Data/control plane separation

---

## Phase 4 — Media Processing

Build:

* FFmpeg pipeline
* Transcoding
* Thumbnails
* HLS

Learn:

* Video codecs
* Bitrate
* GOP
* HLS
* Media processing

---

## Phase 5 — Asynchronous Processing

Build:

* Workers
* Job states
* Retries
* Queue

Learn:

* SQS
* Idempotency
* Failure handling
* Backpressure

---

## Phase 6 — Streaming

Build:

* HLS player
* Adaptive bitrate
* Playback tracking
* Resume playback

Learn:

* Streaming architecture
* Buffering
* CDN requirements

---

## Phase 7 — Caching

Build:

* Redis
* Catalog caching
* Sessions
* Rate limiting

Learn:

* Cache strategies
* TTL
* invalidation
* hot keys

---

## Phase 8 — CDN

Build:

* CloudFront
* CDN-based video delivery

Learn:

* Edge caching
* Origins
* Cache policies
* Performance/cost

---

## Phase 9 — AWS Deployment

Move components to AWS:

```text
Go → ECS
Postgres → RDS
Redis → ElastiCache
Queue → SQS
Storage → S3
CDN → CloudFront
Images/static assets → S3/CloudFront
```

---

## Phase 10 — Observability

Build:

* Metrics
* Logs
* Traces
* Dashboards

Learn:

* OpenTelemetry
* CloudWatch
* Distributed tracing

---

## Phase 11 — Performance Engineering

Perform controlled experiments involving:

* Database
* Redis
* Go concurrency
* Worker pools
* Networking
* CDN
* connection pools
* caching

---

## Phase 12 — Scaling

Introduce:

* Multiple API instances
* Load balancer
* Autoscaling
* Queue scaling
* Worker scaling
* Database optimization

---

## Phase 13 — Event-Driven Architecture

Introduce domain events such as:

```text
VideoUploaded
VideoProcessingStarted
VideoProcessingCompleted
VideoPublished
VideoPlayed
VideoCompleted
UserCreated
```

Use events to build asynchronous workflows.

---

## Phase 14 — Recommendations

Build a recommendation pipeline based on actual user behavior.

Potentially introduce Python and ML here.

---

# 22. Architecture Evolution

The system should evolve approximately like this:

```text
V1

Next.js
   │
   ▼
Go
   │
   ▼
PostgreSQL
```

Then:

```text
V2

Next.js
   │
   ▼
Go
 ┌─┴───────┐
 ▼         ▼
Postgres  S3
```

Then:

```text
V3

Go
 │
 ├── PostgreSQL
 ├── Redis
 └── S3

       +
    FFmpeg
```

Then:

```text
V4

Go API
  │
  ├── PostgreSQL
  ├── Redis
  ├── S3
  └── Queue
        │
        ▼
      Worker
```

Then:

```text
V5

CloudFront
    │
 ┌──┴──────────┐
 ▼             ▼
API            S3
│
├── RDS
├── Redis
└── SQS
      │
      ▼
    Workers
```

Then:

```text
V6

Multiple API instances
Multiple workers
Load balancing
Autoscaling
Observability
Event-driven workflows
```

---

# 23. Rules for the Project

1. Do not prematurely introduce microservices.
2. Do not prematurely optimize.
3. Measure before optimizing.
4. Understand every AWS service before introducing it.
5. Prefer simple architecture until complexity is justified.
6. Keep storage behind an abstraction so S3-compatible providers can be swapped.
7. Do not route large video data through the Go API unnecessarily.
8. Treat media processing as asynchronous work.
9. Make background jobs idempotent.
10. Design for failure, not just the happy path.
11. Load-test important components.
12. Track p95/p99 rather than relying only on average latency.
13. Document important architectural decisions.
14. Record performance experiments and their results.
15. Introduce microservices only when a concrete boundary or scaling problem justifies them.
16. Write the implementation yourself wherever possible.
17. Use AI primarily as an architecture/debugging/learning partner.

---

# 24. AI Collaboration Model

When working with the AI on this project, prefer requests such as:

> Review my architecture.

> Challenge this design.

> What failure modes am I missing?

> Explain why this approach becomes slow at scale.

> Help me reason about this database schema.

> Explain what AWS service would solve this problem and why.

> Here are my benchmark results. Help me interpret them.

> Here is my implementation. Don't rewrite it; help me find the issue.

> Give me questions I should answer before implementing this component.

Avoid defaulting to:

> Build this entire feature for me.

The objective is to develop engineering intuition, not merely produce code.

---

# 25. Definition of Success

The project is successful if, by the end, the developer can independently explain and reason about:

* HTTP
* REST API design
* Go concurrency
* PostgreSQL query optimization
* connection pooling
* Redis caching
* object storage
* presigned URLs
* multipart uploads
* FFmpeg
* HLS
* adaptive bitrate streaming
* CDN architecture
* asynchronous jobs
* queues
* retries
* idempotency
* backpressure
* load balancing
* horizontal scaling
* AWS networking
* IAM
* observability
* distributed tracing
* performance profiling
* load testing
* event-driven architecture
* system failure modes
* infrastructure cost/performance tradeoffs

The final product is secondary to the engineering understanding gained while building it.

---

# 26. Initial Starting Point

Do **not** start with:

* AWS
* Redis
* FFmpeg
* Kubernetes
* microservices
* recommendations
* queues

Start with:

```text
Next.js
   │
   ▼
Go API
   │
   ▼
PostgreSQL
```

Build the video catalog first.

Once that works, introduce the next architectural problem deliberately.

The project should grow because the system **needs** new capabilities, not because the technology stack looks impressive.

