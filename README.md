# DocReader - AI-Powered Document Q&A Platform

A production-grade, multi-tenant document Q&A platform using Retrieval-Augmented Generation (RAG). Upload documents, create knowledge bases, and ask questions in natural language.

## Architecture

```
┌─────────────┐     ┌──────────────┐     ┌──────────────┐
│  Frontend   │────▶│   Backend    │────▶│  AI Service  │
│  React/TS   │◀────│  Go/Fiber    │◀────│  FastAPI     │
│  Vite       │     │  REST/WS     │     │  LangChain   │
├─────────────┤     ├──────────────┤     ├──────────────┤
│  ShadCN UI  │     │  JWT Auth    │     │  Embeddings  │
│  Tailwind   │     │  RBAC        │     │  Chunking    │
│  React Query│     │  Validator   │     │  RAG Pipeline│
└─────────────┘     └──────┬───────┘     └──────┬───────┘
                           │                     │
                    ┌──────▼───────┐     ┌──────▼───────┐
                    │  PostgreSQL  │     │    Qdrant    │
                    │  (Metadata)  │     │  (Vectors)   │
                    └──────┬───────┘     └──────────────┘
                           │
                    ┌──────▼───────┐     ┌──────────────┐
                    │    Redis     │     │    MinIO     │
                    │  (Queue)     │     │  (Objects)   │
                    └──────────────┘     └──────────────┘
```

## Tech Stack

| Layer | Technology |
|-------|-----------|
| Frontend | React 18, TypeScript, Vite, Tailwind CSS, ShadCN UI |
| Backend | Go 1.22, Fiber v2, pgx, JWT |
| AI Service | Python 3.11, FastAPI, LangChain, Sentence Transformers |
| Database | PostgreSQL 16 |
| Vector DB | Qdrant |
| Cache/Queue | Redis 7 |
| Object Storage | MinIO |
| Container | Docker Compose |

## Features

- **Multi-Tenant**: Organizations, users, projects, knowledge bases with full isolation
- **Document Management**: Upload PDF, DOCX, TXT, CSV, XLSX, images (OCR)
- **Knowledge Bases**: Create, assign documents, rebuild embeddings
- **RAG Chat**: Ask questions, streaming responses, source citations, follow-up suggestions
- **Search**: Semantic, keyword, and hybrid search
- **Admin**: User management, org management, usage monitoring
- **Security**: JWT auth, bcrypt, RBAC, rate limiting, audit logging

## Quick Start

### Prerequisites

- Docker & Docker Compose
- Node.js 20+ (for local frontend dev)
- Go 1.22+ (for local backend dev)
- Python 3.11+ (for local AI service dev)

### Running with Docker

```bash
# Clone and start all services
git clone <repo-url> docreader
cd docreader
docker-compose up -d

# Services:
# Frontend:  http://localhost:3000
# Backend:   http://localhost:8080
# AI Service: http://localhost:8000
# MinIO Console: http://localhost:9001
# Qdrant Dashboard: http://localhost:6333
```

### Local Development

```bash
# Backend
cd backend
go mod download
go run cmd/main.go

# AI Service
cd ai-service
pip install -r requirements.txt
uvicorn app.main:app --reload --port 8000

# Frontend
cd frontend
npm install
npm run dev
```

### Environment Variables

Copy `.env.example` to `.env` and configure:

```bash
cp .env.example .env
```

Key variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `JWT_SECRET` | JWT signing key | (change in production) |
| `OPENAI_API_KEY` | OpenAI API key | (required for LLM) |
| `EMBEDDING_MODEL` | Sentence transformer model | all-MiniLM-L6-v2 |
| `DATABASE_URL` | PostgreSQL connection string | postgresql://docreader:docreader@localhost:5432/docreader |

## API Overview

### Authentication
- `POST /api/v1/auth/register` - Register new user
- `POST /api/v1/auth/login` - Login
- `POST /api/v1/auth/refresh` - Refresh token
- `GET /api/v1/auth/me` - Current user

### Documents
- `POST /api/v1/documents/upload` - Upload document
- `GET /api/v1/documents` - List documents
- `GET /api/v1/documents/:id` - Get document
- `DELETE /api/v1/documents/:id` - Delete document
- `GET /api/v1/documents/:id/download` - Download document

### Knowledge Bases
- `GET /api/v1/knowledge-bases` - List KBs
- `POST /api/v1/knowledge-bases` - Create KB
- `POST /api/v1/knowledge-bases/:id/documents` - Assign documents
- `POST /api/v1/knowledge-bases/:id/rebuild` - Rebuild embeddings

### Chat
- `GET /api/v1/conversations` - List conversations
- `POST /api/v1/conversations` - Create conversation
- `POST /api/v1/conversations/:id/messages` - Send message
- `GET /ws/chat/:conversationId` - Streaming WebSocket

## Document Processing Pipeline

```
Upload → MinIO → Redis Queue → Python Worker → Extract Text
    → Chunk (500 tokens, 100 overlap) → Embed → Qdrant → Indexed
```

Supported parsers:
- **PDF**: PyMuPDF (page-aware, heading detection)
- **DOCX**: python-docx (paragraphs, headings, tables)
- **XLSX**: openpyxl + pandas (all sheets)
- **CSV**: pandas (encoding detection)
- **TXT**: Plain text
- **Images**: Tesseract OCR

## RAG Pipeline

```
Question → Embedding → Qdrant Search → Top-K Chunks
    → Context Builder → LLM → Answer with Citations
```

## Project Structure

```
├── backend/           # Go/Fiber API server
│   ├── cmd/           # Entry point
│   ├── internal/      # Application logic
│   │   ├── auth/      # Authentication & JWT
│   │   ├── chat/      # Chat & WebSocket
│   │   ├── documents/ # Document management
│   │   ├── knowledgebase/ # Knowledge bases
│   │   ├── middleware/ # Auth, RBAC, rate limiting
│   │   ├── queue/     # Redis job queue
│   │   ├── storage/   # MinIO/S3 storage
│   │   └── database/  # PostgreSQL & migrations
│   └── pkg/           # Shared utilities
├── ai-service/        # Python FastAPI AI service
│   └── app/
│       ├── parsers/   # Document parsers
│       ├── embeddings/ # Embedding generation
│       ├── retrievers/ # Qdrant retrieval
│       ├── prompts/   # LLM prompt templates
│       ├── models/    # LLM abstraction
│       ├── workers/   # Document processing
│       └── routers/   # API endpoints
├── frontend/          # React TypeScript app
│   └── src/
│       ├── components/ # UI components
│       ├── pages/     # Route pages
│       ├── services/  # API clients
│       ├── hooks/     # React hooks
│       └── layouts/   # App layouts
├── docker-compose.yml # Service orchestration
└── .env.example       # Environment template
```

## Production Deployment

1. Set strong `JWT_SECRET` and `ENCRYPTION_KEY`
2. Configure `OPENAI_API_KEY` or set up a local LLM
3. Set `APP_ENV=production` and `APP_DEBUG=false`
4. Use managed PostgreSQL, Redis, Qdrant for production
5. Enable SSL/TLS with a reverse proxy (Nginx/Caddy)
6. Set up monitoring (Prometheus, Grafana)
7. Configure regular backups for PostgreSQL and MinIO

## License

MIT
