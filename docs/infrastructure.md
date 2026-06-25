# Infrastructure & Deployment

## Docker Compose Architecture

The entire platform runs as **8 Docker containers** orchestrated via `docker-compose.yml`:

| Container | Image | Port(s) | Health Check | Depends On |
|-----------|-------|---------|-------------|------------|
| `docreader-postgres` | `postgres:16-alpine` | 5432 | `pg_isready` (5s) | — |
| `docreader-redis` | `redis:7-alpine` | 6379 | `redis-cli ping` (5s) | — |
| `docreader-qdrant` | `qdrant/qdrant:latest` | 6333, 6334 | TCP 6333 (10s) | — |
| `docreader-minio` | `minio/minio:latest` | 9000, 9001 | `/minio/health/live` (30s) | — |
| `docreader-ollama` | `ollama/ollama:latest` | 11434 | `ollama list` (30s) | — |
| `docreader-backend` | Build: `backend/Dockerfile` | 8080 | `curl /api/v1/health` (30s) | postgres, redis, qdrant, minio (healthy) |
| `docreader-ai-service` | Build: `ai-service/Dockerfile` | 8000 | — | postgres, redis, qdrant, minio (healthy) |
| `docreader-frontend` | Build: `frontend/Dockerfile` | 3000:80 | — | backend |

### Network

All services communicate over the default Docker Compose bridge network using service names as hostnames:
- `http://postgres:5432`
- `http://redis:6379`
- `http://qdrant:6334` (gRPC), `http://qdrant:6333` (REST)
- `http://minio:9000`
- `http://ollama:11434`
- `http://backend:8080`
- `http://ai-service:8000`

### Volumes (5 named persistent volumes)

| Volume | Container Path | Data |
|--------|---------------|------|
| `postgres_data` | `/var/lib/postgresql/data` | Table data |
| `redis_data` | `/data` | Cache, queue, tokens |
| `qdrant_data` | `/qdrant/storage` | Vector collections |
| `minio_data` | `/data` | Uploaded documents |
| `ollama_data` | `/root/.ollama` | LLM models |

---

## Dockerfiles

### Backend (`backend/Dockerfile`)

**Multi-stage build** (Go 1.22):

1. **Builder stage** (`golang:1.22-alpine`):
   - Install git, ca-certificates, tzdata
   - `go mod download` (cached layer)
   - `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /build/docreader ./cmd/main.go`

2. **Runtime stage** (`alpine:3.19`):
   - Add ca-certificates, tzdata, curl (for health checks)
   - Create non-root `docreader` user
   - Copy binary + migrations folder
   - Expose 8080
   - Health check: `curl -f http://localhost:8080/api/v1/health`
   - `USER docreader`, `ENTRYPOINT ["./docreader"]`

**Final image size**: ~25 MB

### Frontend (`frontend/Dockerfile`)

**Multi-stage build** (Node 20 + nginx):

1. **Build stage** (`node:20-alpine`):
   - Accept build args: `VITE_API_URL`, `VITE_WS_URL`
   - `npm install` (cached layer)
   - `npm run build` → outputs to `dist/`

2. **Serve stage** (`nginx:alpine`):
   - Copy `dist/` to `/usr/share/nginx/html`
   - Copy custom `nginx.conf`
   - Expose 80

**Final image size**: ~25 MB

### AI Service (`ai-service/Dockerfile`)

**Single stage** (`python:3.11-slim`):

1. Install system deps: `tesseract-ocr`, `poppler-utils`, `libglib2.0-0`, `libgomp1`
2. Install heavy Python deps first (`requirements-heavy.txt`):
   - PyTorch (CPU-only from `download.pytorch.org/whl/cpu`)
   - sentence-transformers, transformers, numpy, scikit-learn, Pillow, pytesseract, pymupdf
3. Install core Python deps (`requirements.txt`):
   - fastapi, uvicorn, langchain, pandas, redis, qdrant-client, minio, httpx, tenacity
4. Copy `app/` directory
5. Create non-root `appuser` (UID 1001)
6. Expose 8000
7. `uvicorn app.main:app --host 0.0.0.0 --port 8000`

**Final image size**: ~2-3 GB (due to PyTorch + sentence-transformers)

---

## Environment Configuration

### `.env` / `.env.example` (58 lines each)

Two env files:
- `.env` — local development (hostnames: `localhost`)
- `.env.example` — production template (hostnames: Docker service names)

| Section | Variables | Dev Default | Notes |
|---------|-----------|-------------|-------|
| App | `APP_ENV`, `APP_DEBUG`, `APP_PORT` | `development`, `true`, `8080` | — |
| DB | `DATABASE_URL`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` | `localhost:5432` | `DATABASE_URL` is the Go/pgx DSN |
| Redis | `REDIS_URL`, `REDIS_HOST`, `REDIS_PORT` | `localhost:6379` | — |
| JWT | `JWT_SECRET`, `JWT_EXPIRATION`, `JWT_REFRESH_EXPIRATION` | 1h / 7d | **Change secret in production** |
| MinIO | `MINIO_ENDPOINT`, keys, bucket | `localhost:9000` | — |
| Qdrant | `QDRANT_HOST`, `QDRANT_PORT` | `localhost:6333` | REST API port |
| AI | `OPENAI_API_KEY`, `EMBEDDING_MODEL` | `all-MiniLM-L6-v2` | `OPENAI_API_KEY` optional (use Ollama) |
| Chunking | `CHUNK_SIZE=500`, `CHUNK_OVERLAP=100` | — | — |
| CORS | `CORS_ORIGINS` | `localhost:5173,localhost:3000` | — |
| Rate Limit | `RATE_LIMIT_REQUESTS=100`, `RATE_LIMIT_DURATION=60` | — | — |
| Storage | `STORAGE_DRIVER=s3`, `UPLOAD_MAX_SIZE=52428800` | 50 MB | — |
| Encryption | `ENCRYPTION_KEY` | dev placeholder | **Change in production** |

---

## Nginx Configuration

The frontend's `nginx.conf` (32 lines) serves the SPA and proxies API requests:

```nginx
server {
    listen 80;
    server_name localhost;
    root /usr/share/nginx/html;

    # SPA fallback
    location / {
        try_files $uri $uri/ /index.html;
    }

    # API proxy to backend
    location /api/ {
        proxy_pass http://backend:8080;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection 'upgrade';
        proxy_set_header Host $host;
        proxy_cache_bypass $http_upgrade;
    }

    # Static assets with long-term caching
    location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg)$ {
        expires max;
        log_not_found off;
    }
}
```

Key features:
- **SPA fallback**: All non-asset routes serve `index.html` (required for React Router)
- **WebSocket support**: `Upgrade` and `Connection` headers for WS streaming
- **Asset caching**: JS/CSS/images get `expires max`

---

## Deployment

### Quick Start (Local Development)

```bash
# Clone and configure
git clone <repo>
cd docreader
cp .env.example .env
# Edit .env with your settings

# Start all services
docker compose up -d

# Check status
docker compose ps

# Check logs
docker compose logs -f backend ai-service
```

### Rebuilding Individual Services

```bash
# Rebuild a single service
docker compose build backend
docker compose up -d --no-deps backend

# Rebuild and restart without dependencies
docker compose build frontend
docker compose up -d --no-deps frontend
```

### Production Deployment Checklist

1. **Change all default secrets**:
   - `JWT_SECRET` — strong random string (64+ chars)
   - `ENCRYPTION_KEY` — strong random string
   - MinIO access/secret keys
   - PostgreSQL password

2. **Add TLS/SSL**:
   - Add a reverse proxy (Caddy, Nginx, or Traefik) in front of the frontend
   - Configure Let's Encrypt for automatic cert renewal

3. **Restrict infrastructure ports**:
   - PostgreSQL (5432), Redis (6379), Qdrant (6333/6334), MinIO (9000/9001) should NOT be exposed to the host
   - Remove `ports:` from infrastructure services or bind only to `127.0.0.1`

4. **Set up logging**:
   - Configure Docker logging driver (json-file with rotation, or fluentd, etc.)
   - Set up log aggregation (Loki, ELK, Datadog, etc.)

5. **Resource limits**:
   - Add `deploy.resources.limits` to docker-compose for production
   - AI service needs at least 4GB RAM (for PyTorch + sentence-transformers)
   - Ollama needs at least 8GB RAM (for llama3.2)
   - PostgreSQL should have enough memory for `shared_buffers`

6. **Database backups**:
   - Set up periodic `pg_dump` backups
   - Back up MinIO data (document files)
   - Qdrant data can be re-generated (embeddings), but backup recommended

7. **Monitoring**:
   - Add health check endpoints (already present on backend `/api/v1/health`)
   - Set up uptime monitoring
   - Configure alerts for failed health checks

8. **Scaling**:
   - For higher throughput: increase `PROCESS_WORKERS` (document processing)
   - For lower latency: use OpenAI/Gemini instead of local Ollama
   - For larger knowledge bases: increase Qdrant resources

---

## Service Communication

```
Frontend (nginx:80)
    |  /api/* proxy
    v
Backend (Go/Fiber:8080)
    |  HTTP POST /api/v1/chat, /api/v1/chat/stream
    v
AI Service (FastAPI:8000)
    |  Download files, update status
    v
MinIO (9000) + PostgreSQL (5432) + Redis (6379) + Qdrant (6333/6334)

Ollama (11434)
    ^
    |  HTTP POST /api/chat (local LLM inference)
    |
AI Service calls Ollama directly
```
