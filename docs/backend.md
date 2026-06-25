# Backend Documentation

## Overview

The backend is a **Go 1.22** application using the **Fiber v2** HTTP framework. It serves as the API gateway for the DocReader platform, handling authentication, business logic, and coordination between the frontend and AI service.

**Module**: `github.com/docreader/backend`
**Total Go files**: 28
**Total lines**: ~4,500

---

## Entry Point: `cmd/main.go`

The application boots in this order:

1. **Load config** via `config.Load()` — reads 20+ environment variables
2. **Connect PostgreSQL** via `database.NewPool()` — pgxpool with 25 max connections, 5 retries
3. **Run migrations** via `database.RunMigrations()` — embeds and executes SQL files from `migrations/`
4. **Connect Redis** — pool of 20 connections, 30s read/write timeouts
5. **Initialize MinIO** via `storage.NewMinIODriver()` — auto-creates bucket
6. **Create job queue** via `queue.NewQueue()` — Redis-backed
7. **Build Fiber app** with global middleware chain
8. **Register route groups** for all domains
9. **Start HTTP server** on configured port (default 8080)
10. **Wait for shutdown signal** (SIGINT/SIGTERM) with 30s graceful timeout

### Global Middleware

```go
app.Use(requestid.New())           // X-Request-ID header
app.Use(recover.New())             // Panic recovery
app.Use(healthcheck.New())         // GET /health (auto)
app.Use(cors.New(cors.Config{...}))// Permissive CORS
app.Use(customLogger)              // Structured request logging
```

### Route Registration

All routes are registered under `/api/v1`:

```go
v1 := app.Group("/api/v1")
auth.RegisterRoutes(v1)
usersHandler.RegisterRoutes(v1)
orgHandler.RegisterRoutes(v1)
projectHandler.RegisterRoutes(v1)
docHandler.RegisterRoutes(v1)
kbHandler.RegisterRoutes(v1)
chatHandler.RegisterRoutes(v1)
dashHandler.RegisterRoutes(v1)  // /admin/stats
```

---

## Configuration: `internal/config/config.go`

Reads environment variables with sensible defaults into a `Config` struct.

### Key Config Structs

| Struct | Key Fields | Defaults |
|--------|------------|----------|
| `AppConfig` | Name, Env, Port, Debug | `docreader`, `development`, `8080`, `false` |
| `DatabaseConfig` | Host, Port, User, Password, Name | `localhost:5432`, `postgres` |
| `JWTConfig` | Secret, Expiration, RefreshExpiration | 15min access, 7-day refresh |
| `MinIOConfig` | Endpoint, AccessKey, SecretKey, Bucket | `localhost:9000`, `documents` |
| `QdrantConfig` | Host, Port, APIKey, UseTLS | `localhost`, `6334` |
| `RateLimitConfig` | Enabled, Limit, Window | `true`, `100`, `60s` |
| `Config` (root) | All above + AIServiceURL, UploadMaxSize, ProcessWorkers | AI: `http://localhost:8000`, Upload: 50MB |

---

## Database Layer: `internal/database/`

### Connection Pool

```go
func NewPool(cfg *DatabaseConfig) (*pgxpool.Pool, error)
```

- Max connections: 25
- Min connections: 5
- Max connection lifetime: 1 hour
- Max idle time: 30 minutes
- Health check interval: 5 minutes
- Retries: up to 5 with exponential backoff

### Migrations

SQL files are embedded into the binary using Go's `embed` package:

```go
//go:embed migrations/*.sql
var MigrationsFS embed.FS
```

The `RunMigrations` function executes each SQL file sequentially against the database.

**Migrations**:
- `001_initial_schema.sql` (184 lines) — Creates `docreader` schema, 10 tables, 13 indexes
- `002_add_chunk_count.sql` (1 line) — Adds `chunk_count` column to documents

---

## Authentication: `internal/auth/`

### Handler: `handler.go` (452 lines)

**Endpoints** (all under `/api/v1/auth`):

| Method | Path | Description | Auth |
|--------|------|-------------|------|
| POST | `/register` | Create account + org | No |
| POST | `/login` | Sign in | No |
| POST | `/refresh` | Refresh JWT | No |
| POST | `/logout` | Invalidate refresh token | No |
| POST | `/forgot-password` | Request password reset | No |
| POST | `/reset-password` | Complete password reset | No |
| GET | `/me` | Get current user | JWT |

### Registration Flow

```
1. Validate email, password (min 8), org_name, org_slug
2. Check email uniqueness
3. BEGIN transaction
   a. INSERT into organizations
   b. Hash password with bcrypt
   c. INSERT user (role: admin, email_verified_at: now)
4. COMMIT
5. Generate JWT access token (15min) + refresh token (7 days in Redis)
6. Return { access_token, refresh_token, expires_in, user }
```

### JWT Token

```json
{
  "sub": "user-uuid",
  "org": "org-uuid",
  "role": "admin",
  "email": "user@example.com",
  "type": "access",
  "iat": 1234567890,
  "exp": 1234568790
}
```

- Signed with HMAC-SHA256
- Refresh tokens: 32 random bytes, stored in Redis as `refresh_token:<hex>` with 7-day TTL

---

## Middleware: `internal/middleware/`

### Auth Middleware: `auth.go` (112 lines)

```go
func JWTProtected(cfg *config.JWTConfig) fiber.Handler
```

- Extracts `Authorization: Bearer <token>` header
- Parses JWT, validates signature and expiry
- Injects `user_id`, `organization_id`, `user_role`, `user_email` into `c.Locals()`
- Getter functions: `GetUserID(c)`, `GetOrganizationID(c)`, `GetUserRole(c)`, `GetUserEmail(c)`

### RBAC Middleware: `rbac.go` (47 lines)

```go
func RequireAdmin() fiber.Handler
func RequireAdminOrMember() fiber.Handler
func RequireRole(roles ...string) fiber.Handler
func RequireOwnerOrAdmin(ownerIDGetter func(*fiber.Ctx) string) fiber.Handler
```

### Rate Limiter: `ratelimit.go` (51 lines)

Redis-backed sliding window algorithm:
- Key: `ratelimit:<ip-or-user-id>:<window-seconds>`
- Uses Redis pipeline: remove expired entries, count current, add timestamp
- Returns 429 with `X-RateLimit-Limit` and `X-RateLimit-Remaining` headers when exceeded

---

## Domain Packages

### Users: `internal/users/handler.go` (248 lines)

| Method | Path | Handler | Role |
|--------|------|---------|------|
| GET | `/` | List | Admin |
| GET | `/:id` | Get | Any authenticated |
| PUT | `/:id` | Update | Own profile or admin |
| DELETE | `/:id` | Delete | Scoped to org |
| PUT | `/:id/role` | UpdateRole | Admin |

- Updates use `COALESCE(NULLIF(...))` pattern to skip unchanged fields

### Organizations: `internal/organizations/handler.go` (209 lines)

| Method | Path | Handler | Role |
|--------|------|---------|------|
| GET | `/` | List | Admin |
| GET | `/:id` | Get | Own org or admin |
| PUT | `/:id` | Update | Own org or admin |
| GET | `/:id/stats` | Stats | Own org or admin |

- **Stats** returns: total_users, total_documents, total_projects, total_knowledge_bases, storage_used, storage_limit, storage_percent

### Projects: `internal/projects/handler.go` (218 lines)

| Method | Path | Handler |
|--------|------|---------|
| GET | `/` | List |
| POST | `/` | Create |
| GET | `/:id` | Get |
| PUT | `/:id` | Update |
| DELETE | `/:id` | Delete |

All scoped to user's organization. Soft delete pattern.

### Documents: `internal/documents/`

**Handler** (`handler.go`, 345 lines):

| Method | Path | Handler |
|--------|------|---------|
| POST | `/upload` | Upload |
| GET | `/` | List |
| GET | `/:id` | Get |
| DELETE | `/:id` | Delete |
| GET | `/:id/download` | Download |
| GET | `/:id/versions` | Versions |
| POST | `/:id/reprocess` | Reprocess |

**Upload flow**:
1. Accept multipart form with `project_id` query param
2. Validate file extension and size (50MB max)
3. Check org storage limit
4. Upload to MinIO (SHA-256 checksum, UUID filename)
5. Insert DB record with status `'pending'`
6. Enqueue processing job to Redis
7. Return document record with 201 status

**Service** (`service.go`, 230 lines):
- `Upload()` — Full upload pipeline
- `Delete()` — Soft delete + remove from storage
- `GetDownloadURL()` — Presigned MinIO URL, 15-minute expiry
- `CheckStorageLimit()` — Compares total used + new file size vs limit
- `CreateVersion()` — Auto-incrementing version numbers

**Supported file types**:

| Extension | Parser (AI Service) |
|-----------|-------------------|
| .pdf | PyMuPDF |
| .docx | python-docx |
| .txt | chardet + text split |
| .csv | pandas |
| .xlsx / .xls | openpyxl + pandas |
| .png / .jpg / .jpeg / .gif / .tiff / .bmp | Tesseract OCR |

### Knowledge Bases: `internal/knowledgebase/handler.go` (399 lines)

| Method | Path | Handler |
|--------|------|---------|
| GET | `/` | List |
| POST | `/` | Create |
| GET | `/:id` | Get |
| PUT | `/:id` | Update |
| DELETE | `/:id` | Delete |
| POST | `/:id/documents` | AssignDocuments |
| DELETE | `/:id/documents/:docId` | RemoveDocument |
| POST | `/:id/rebuild` | Rebuild |
| GET | `/:id/status` | Status |

- **Create defaults**: chunk_size=500, chunk_overlap=100, embedding_model='all-MiniLM-L6-v2'
- **Rebuild**: sets status to `'indexing'`, enqueues `kb_rebuild` job, resets Qdrant collection and reprocesses all documents
- **Status**: returns `is_indexed` flag and progress string

### Chat: `internal/chat/`

**Handler** (`handler.go`, 667 lines) — REST Chat:

| Method | Path | Handler |
|--------|------|---------|
| GET | `/` | List |
| POST | `/` | Create |
| GET | `/:id` | Get |
| PUT | `/:id` | Update |
| DELETE | `/:id` | Delete |
| POST | `/:id/messages` | SendMessage |
| POST | `/:id/messages/stream` | StreamMessage |
| GET | `/:id/messages` | ListMessages |

**Non-streaming SendMessage**:
1. Insert user message in PostgreSQL
2. Forward request to AI Service `POST /api/v1/chat`
3. Parse response: `{ answer, citations, suggested_questions }`
4. Insert assistant message with citation/suggestion data
5. Return complete response

**Streaming StreamMessage (SSE)**:
1. Same setup as non-streaming
2. Set headers: `Content-Type: text/event-stream`, `Cache-Control: no-cache`, `X-Accel-Buffering: no`
3. Forward to AI Service `POST /api/v1/chat/stream`
4. Read SSE `data:` lines, parse event types
5. **"answer" events**: forward as `{"content": "..."}`
6. **"citations" events**: forward as-is
7. **"suggestions" events**: forward as-is
8. **"[DONE]"**: store full message in DB
9. Http client timeout: 300s, WriteTimeout: 300s (to handle slow Ollama model loading)

**WebSocket** (`websocket.go`, 270 lines):

```
WS /api/v1/ws/chat/:conversationId?token=<jwt>
```

Protocol:
1. Client sends `{ "content": "..." }`
2. Server responds `{ "type": "start" }`
3. Server streams `{ "type": "token", "content": "...", "citations": [...], "suggestions": [...] }`
4. Server completes `{ "type": "done" }`

### Dashboard: `internal/dashboard/handler.go` (103 lines)

| Method | Path | Role |
|--------|------|------|
| GET | `/admin/stats` | Admin |

Returns system-wide stats:
- Total documents, KBs, users, organizations
- Total storage used
- Total queries (user messages)
- Documents grouped by status
- Query count per day (last 30 days)

---

## Storage: `internal/storage/`

### Driver Interface: `storage.go`

```go
type Driver interface {
    Upload(ctx, path, reader, size, contentType) error
    Download(ctx, path) (io.ReadCloser, error)
    Delete(ctx, path) error
    GetURL(ctx, path, expiry) (string, error)
    Exists(ctx, path) (bool, error)
}
```

### MinIO Implementation: `minio.go` (111 lines)

- Creates bucket on init if not exists
- Sets public read policy for GetObject
- Uses presigned URLs for download

---

## Queue: `internal/queue/queue.go` (144 lines)

Redis-backed job queue using lists:

```go
type Queue struct {
    client *redis.Client
    prefix string  // "docreader:jobs"
}
```

| Method | Description |
|--------|-------------|
| `Enqueue(ctx, queueName, payload)` | LPUSH to list |
| `Dequeue(ctx, queueName, timeout)` | BRPOP blocking pop |
| `Acknowledge(ctx, queueName, jobID)` | No-op (at-most-once) |
| `Requeue(ctx, queueName, payload, delay)` | Push to dead-letter queue |
| `Stats(ctx, queueName)` | Pending + DLQ lengths |

Queue names:
- `docreader:jobs:document_processing` — main processing
- `docreader:jobs:kb_rebuild` — knowledge base rebuild

---

## Shared Packages: `pkg/`

### Logger (`logger.go`, 112 lines)

Wraps `go.uber.org/zap`:
- Production mode: JSON encoder with ISO8601 timestamps
- Development mode: colored console output
- Helper functions: `Info()`, `Debug()`, `Warn()`, `Error()`, `Fatal()`, `With()`

### Responses (`response.go`, 99 lines)

Standard API response format:

```json
{
  "success": true,
  "data": { ... },
  "error": { "code": 400, "message": "...", "details": [...] },
  "meta": { "total": 100, "page": 1, "limit": 20 }
}
```

Helper functions: `Success()`, `Created()`, `Error()`, `NotFound()`, `InternalError()`, `Paginated()`, etc.

### Validation (`validator.go`, 138 lines)

Wraps `go-playground/validator/v10`:
- Custom validators: `uuid`, `filetype`, `slug`, `role`
- `Validate(s)` — struct validation with field-level error details
- `ValidateFileHeader(header)` — checks non-empty + supported extension
- `ValidatePagination(page, limit)` — clamps to 1-100 range

---

## Complete Route Table (47 endpoints)

| Prefix | Method | Path | Auth | RBAC |
|--------|--------|------|------|------|
| `/api/v1` | GET | `/health` | No | — |
| `/api/v1/auth` | POST | `/register` | No | — |
| `/api/v1/auth` | POST | `/login` | No | — |
| `/api/v1/auth` | POST | `/refresh` | No | — |
| `/api/v1/auth` | POST | `/logout` | No | — |
| `/api/v1/auth` | POST | `/forgot-password` | No | — |
| `/api/v1/auth` | POST | `/reset-password` | No | — |
| `/api/v1/auth` | GET | `/me` | JWT | — |
| `/api/v1/users` | GET | `/` | JWT | Admin |
| `/api/v1/users` | GET | `/:id` | JWT | — |
| `/api/v1/users` | PUT | `/:id` | JWT | Own/admin |
| `/api/v1/users` | DELETE | `/:id` | JWT | Org-scoped |
| `/api/v1/users` | PUT | `/:id/role` | JWT | Admin |
| `/api/v1/organizations` | GET | `/` | JWT | Admin |
| `/api/v1/organizations` | GET | `/:id` | JWT | Own/admin |
| `/api/v1/organizations` | PUT | `/:id` | JWT | Own/admin |
| `/api/v1/organizations` | GET | `/:id/stats` | JWT | Own/admin |
| `/api/v1/projects` | GET | `/` | JWT | — |
| `/api/v1/projects` | POST | `/` | JWT | — |
| `/api/v1/projects` | GET | `/:id` | JWT | — |
| `/api/v1/projects` | PUT | `/:id` | JWT | — |
| `/api/v1/projects` | DELETE | `/:id` | JWT | — |
| `/api/v1/documents` | POST | `/upload` | JWT | — |
| `/api/v1/documents` | GET | `/` | JWT | — |
| `/api/v1/documents` | GET | `/:id` | JWT | — |
| `/api/v1/documents` | DELETE | `/:id` | JWT | — |
| `/api/v1/documents` | GET | `/:id/download` | JWT | — |
| `/api/v1/documents` | GET | `/:id/versions` | JWT | — |
| `/api/v1/documents` | POST | `/:id/reprocess` | JWT | — |
| `/api/v1/knowledge-bases` | GET | `/` | JWT | — |
| `/api/v1/knowledge-bases` | POST | `/` | JWT | — |
| `/api/v1/knowledge-bases` | GET | `/:id` | JWT | — |
| `/api/v1/knowledge-bases` | PUT | `/:id` | JWT | — |
| `/api/v1/knowledge-bases` | DELETE | `/:id` | JWT | — |
| `/api/v1/knowledge-bases` | POST | `/:id/documents` | JWT | — |
| `/api/v1/knowledge-bases` | DELETE | `/:id/documents/:docId` | JWT | — |
| `/api/v1/knowledge-bases` | POST | `/:id/rebuild` | JWT | — |
| `/api/v1/knowledge-bases` | GET | `/:id/status` | JWT | — |
| `/api/v1/conversations` | GET | `/` | JWT | — |
| `/api/v1/conversations` | POST | `/` | JWT | — |
| `/api/v1/conversations` | GET | `/:id` | JWT | — |
| `/api/v1/conversations` | PUT | `/:id` | JWT | — |
| `/api/v1/conversations` | DELETE | `/:id` | JWT | — |
| `/api/v1/conversations` | POST | `/:id/messages` | JWT | — |
| `/api/v1/conversations` | POST | `/:id/messages/stream` | JWT | — |
| `/api/v1/conversations` | GET | `/:id/messages` | JWT | — |
| `/api/v1` | WS | `/ws/chat/:conversationId` | JWT (query) | — |
| `/api/v1` | GET | `/admin/stats` | JWT | Admin |

---

## Key Code Patterns

### Handler Structure

Every domain follows this pattern:

```go
type Handler struct {
    db  *pgxpool.Pool
    cfg *config.Config
    rdb *redis.Client  // optional
}

func NewHandler(db *pgxpool.Pool, cfg *config.Config, rdb *redis.Client) *Handler {
    return &Handler{db: db, cfg: cfg, rdb: rdb}
}

func (h *Handler) RegisterRoutes(router fiber.Router) {
    r := router.Group("/resource", middleware.JWTProtected(h.cfg.JWT))
    r.Get("/", h.List)
    r.Post("/", h.Create)
    r.Get("/:id", h.Get)
    r.Put("/:id", h.Update)
    r.Delete("/:id", h.Delete)
}
```

### Dependency Injection

All dependencies are passed via constructors:
- `db *pgxpool.Pool` — for all database operations
- `cfg *config.Config` — for configuration
- `rdb *redis.Client` — for Redis (cache, tokens, rate limiting)
- `queue *queue.Queue` — for job enqueuing
- `storage.Driver` — for file storage

### Error Handling

All handlers use the `responses` package:
```go
return responses.Success(c, data)
return responses.NotFound(c, "Resource not found")
return responses.InternalError(c, "Something went wrong")
return responses.Error(c, fiber.StatusBadRequest, "Invalid input")
```
