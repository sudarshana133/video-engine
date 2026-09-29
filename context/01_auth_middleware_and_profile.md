# Step 01: Authentication Middleware & Protected Profile Route

## 1. Overview & Objective

In the previous steps, we implemented user registration (`POST /v1/auth/register`) and login (`POST /v1/auth/login`). The login endpoint generates an HMAC-SHA256 JWT access token. 

However, the backend currently has **no mechanism to inspect, validate, or extract identity from incoming tokens**. Without middleware, every endpoint is either completely public or forced to manually parse headers inside handlers.

### Objectives
1. Build an **Authentication Middleware** (`internal/middleware/auth.go`) that intercepts HTTP requests, parses the `Authorization: Bearer <token>` header, verifies the JWT signature and expiration, and injects user identity into the request's `context.Context`.
2. Implement typed context helpers to safely retrieve authenticated user information without type assertion errors or key collisions.
3. Build a protected route **`GET /v1/users/me`** to return the authenticated user's profile and verify the full end-to-end authentication loop.

---

## 2. Architectural Design & Flow

### End-to-End Request Flow (`GET /v1/users/me`)

```mermaid
sequenceDiagram
    autonumber
    actor Client
    participant Mux as http.ServeMux<br/>(cmd/api/main.go)
    participant MW as AuthMiddleware<br/>(internal/middleware)
    participant Handler as UserHandler<br/>(internal/handlers)
    participant Service as UserService<br/>(internal/service)
    participant Repo as UserRepository<br/>(internal/repository/postgres)
    participant Postgres as PostgreSQL<br/>(Database)

    Client->>Mux: GET /v1/users/me (Header: Authorization: Bearer <token>)
    Mux->>MW: ServeHTTP(w, r)
    activate MW
    MW->>MW: Extract 'Bearer <token>' from Authorization header
    MW->>MW: jwt.Parse & verify signature with cfg.JwtSecret
    alt Token Missing / Invalid / Expired
        MW-->>Client: HTTP 401 Unauthorized {"error": "..."}
    else Token Valid
        MW->>MW: Extract claims (user_id, username)
        MW->>MW: ctx = context.WithValue(r.Context(), userContextKey, claims)
        MW->>Handler: ServeHTTP(w, r.WithContext(ctx))
        deactivate MW
        activate Handler
        Handler->>Handler: claims := middleware.UserFromContext(r.Context())
        Handler->>Service: GetUserProfile(ctx, claims.UserID)
        activate Service
        Service->>Repo: GetUserByID(ctx, claims.UserID)
        activate Repo
        Repo->>Postgres: SELECT id, username, email, created_at, updated_at FROM users WHERE id = $1
        activate Postgres
        Postgres-->>Repo: Row data
        deactivate Postgres
        Repo-->>Service: *types.User (Password omitted)
        deactivate Repo
        Service-->>Handler: *types.UserProfileResponse
        deactivate Service
        Handler-->>Client: HTTP 200 OK {"id": "...", "username": "...", "email": "..."}
        deactivate Handler
    end
```

---

## 3. Directory & File Plan

```text
video-engine/
├── cmd/
│   └── api/
│       └── main.go                         # Wire middleware to protected routes
├── internal/
│   ├── middleware/
│   │   └── auth.go                         # JWT authentication middleware & context helpers
│   ├── types/
│   │   ├── user.go                         # Add UserProfileResponse (exclude password)
│   │   └── context.go                      # Custom context key types
│   ├── repository/
│   │   ├── repository.go                   # Add GetUserByID to UserRepository interface
│   │   └── postgres/
│   │       └── user_repo.go                # Implement GetUserByID
│   ├── service/
│   │   └── user.go                         # (Or auth.go) Profile business logic
│   └── handlers/
│       └── user.go                         # Handler for GET /v1/users/me
```

---

## 4. Key Engineering Concepts & Design Decisions

### 1. Standard Go Middleware Pattern
A standard Go middleware wraps an `http.Handler` and returns an `http.Handler`:
```go
func AuthMiddleware(jwtSecret []byte) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // 1. Process before next handler
            // 2. Call next.ServeHTTP(w, r)
        })
    }
}
```
Or for `http.HandlerFunc` wrappers:
```go
func RequireAuth(jwtSecret []byte, next http.HandlerFunc) http.HandlerFunc
```

### 2. Context Safety & Custom Key Types
Never use raw strings as keys in `context.WithValue` (e.g. `ctx = context.WithValue(ctx, "user", user)`). This causes collisions when multiple packages use the same key name.
Define an unexported custom type:
```go
type contextKey string

const userContextKey contextKey = "authUser"
```
Provide typed getter and setter helper functions:
```go
func ContextWithUser(ctx context.Context, claims *types.JWTClaims) context.Context
func UserFromContext(ctx context.Context) (*types.JWTClaims, bool)
```

### 3. Data Plane vs. Control Plane in Claims
- JWTs carry identity (`id`, `username`).
- Do **not** store sensitive or rapidly changing data inside the JWT payload (e.g. full profile, passwords, permissions).
- When the user asks for `/v1/users/me`, use the `id` from the verified token claim to query PostgreSQL for current profile data.

---

## 5. Step-by-Step Implementation Guide

### Task 1: Define Context Key & Claims Models
- File: [`internal/types/context.go`](file:///Users/sudarshanavsharma/Downloads/coding/video-engine/internal/types) & [`internal/types/user.go`](file:///Users/sudarshanavsharma/Downloads/coding/video-engine/internal/types/user.go)
- Create a dedicated claims struct (or reuse standard claims) containing `UserID` and `Username`.
- Add `UserProfileResponse` to return sanitized user fields (`id`, `username`, `email`, `created_at`, `updated_at`) with no password field.

### Task 2: Implement Auth Middleware
- File: `internal/middleware/auth.go`
- Read the `Authorization` header.
- Validate format: must start with `Bearer ` and contain a non-empty token string.
- Parse and validate the JWT using `jwt.Parse` with `jwt.SigningMethodHS256`.
- If invalid or expired, return `401 Unauthorized` using standard JSON error helpers.
- If valid, inject claims into `r.Context()` and call `next.ServeHTTP(w, r.WithContext(ctx))`.

### Task 3: Extend UserRepository for ID Lookup
- File: [`internal/repository/repository.go`](file:///Users/sudarshanavsharma/Downloads/coding/video-engine/internal/repository/repository.go)
  ```go
  GetUserByID(ctx context.Context, id string) (*types.User, error)
  ```
- File: `internal/repository/postgres/user_repo.go`
  - Implement query:
    ```sql
    SELECT id, username, email, created_at, updated_at
    FROM users
    WHERE id = $1
    ```

### Task 4: Implement Profile Handler
- File: `internal/handlers/user.go` (or extend `internal/handlers/auth.go`)
- Method: `GetMe(w http.ResponseWriter, r *http.Request)`
- Extract claims from `r.Context()`.
- Fetch user from service layer.
- Return HTTP 200 with sanitized JSON profile.

### Task 5: Mount Route in `cmd/api/main.go`
- Register `mux.HandleFunc("GET /v1/users/me", middleware.RequireAuth(cfg.JwtSecret, userHandler.GetMe))`.

---

## 6. Failure Modes to Guard Against

| Scenario | Expected Behavior | HTTP Status |
| :--- | :--- | :--- |
| Missing `Authorization` header | Return descriptive error: `"missing authorization header"` | `401 Unauthorized` |
| Malformed header (e.g. `Token xyz` instead of `Bearer xyz`) | Return descriptive error: `"invalid authorization format"` | `401 Unauthorized` |
| Expired JWT token | Return token expired message | `401 Unauthorized` |
| Tampered token signature | Return signature verification failure | `401 Unauthorized` |
| Valid token, but user deleted from DB | Handle `sql.ErrNoRows` gracefully | `404 Not Found` or `401 Unauthorized` |

---

## 7. Verification & Testing

### 1. Register & Login
```bash
# Register
curl -i -X POST http://localhost:8080/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username": "johndoe", "email": "john@example.com", "password": "password123"}'

# Login to get token
TOKEN=$(curl -s -X POST http://localhost:8080/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"identifier": "john@example.com", "password": "password123"}' | jq -r .accessToken)

echo "Token: $TOKEN"
```

### 2. Test Without Token (Should Fail with 401)
```bash
curl -i http://localhost:8080/v1/users/me
```

### 3. Test With Invalid Token (Should Fail with 401)
```bash
curl -i http://localhost:8080/v1/users/me \
  -H "Authorization: Bearer invalid_token_here"
```

### 4. Test With Valid Token (Should Return 200 OK)
```bash
curl -i http://localhost:8080/v1/users/me \
  -H "Authorization: Bearer $TOKEN"
```

---

## 8. What Comes Next?

Once Step 01 is implemented and verified:
- **Step 02: Phase 1 — Video Catalog Schema & Migrations** (`context/02_video_catalog_schema.md`): Setting up `videos`, `genres`, and `video_genres` tables.
- **Step 03: Video Catalog APIs & Pagination Benchmark**: Implementing `GET /v1/videos` and testing `OFFSET/LIMIT` vs. Cursor-based pagination with `EXPLAIN ANALYZE`.
