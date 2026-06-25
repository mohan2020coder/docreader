# DocReader Documentation

Welcome to the DocReader documentation. DocReader is a production-grade **Document Q&A Platform** that uses Retrieval-Augmented Generation (RAG) to let users upload documents, build knowledge bases, and ask natural-language questions with AI-powered answers backed by source citations.

## Documentation Index

| Document | Description |
|----------|-------------|
| [Architecture Overview](architecture.md) | System architecture, tech stack, design decisions, data flow |
| [Backend](backend.md) | Go/Fiber backend — auth, REST API, database, storage, chat |
| [Frontend](frontend.md) | React/TypeScript frontend — components, hooks, routing, state |
| [AI Service](ai-service.md) | Python/FastAPI service — RAG pipeline, LLM, embeddings, parsers |
| [Infrastructure](infrastructure.md) | Docker Compose, networking, volumes, environment, deployment |
| [API Reference](api-reference.md) | Complete REST API endpoints, WebSocket, request/response schemas |
| [Database Schema](database-schema.md) | PostgreSQL schema, tables, relationships, indexes |
| [User Guide](user-guide.md) | How to use the platform — upload, chat, manage KBs |

## Quick Links

- **Running Application**: http://localhost:3000
- **Backend API**: http://localhost:8080/api/v1
- **AI Service**: http://localhost:8000/api/v1
- **API Health**: http://localhost:8080/api/v1/health
- **Qdrant Dashboard**: http://localhost:6333/dashboard
- **MinIO Console**: http://localhost:9001 (user: `docreader`, pass: `docreader-secret`)

## Project Structure

```
docreader/
  backend/                  # Go/Fiber API server
    cmd/main.go             # Entry point
    internal/               # Domain packages
      auth/                 # Authentication (register, login, JWT)
      chat/                 # Conversations, messages, streaming, WebSocket
      config/               # Environment config loader
      dashboard/            # Admin dashboard statistics
      database/             # PostgreSQL pool, migrations
      documents/            # Document upload, CRUD, storage
      knowledgebase/        # Knowledge base management
      middleware/           # JWT, RBAC, rate limiting
      organizations/        # Organization management
      projects/             # Project management
      queue/                # Redis job queue
      storage/              # MinIO/S3 storage driver
      users/                # User CRUD
    pkg/                    # Shared utilities
      logger/               # Structured logging
      responses/            # Standard API responses
      validation/           # Input validation
  frontend/                 # React/TypeScript SPA
    src/
      components/           # UI components (dashboard, chat, documents, KB, shadcn/ui)
      hooks/                # React Query hooks (useAuth, useDocuments, etc.)
      layouts/              # Auth, Dashboard, Admin layouts
      lib/                  # Axios client, utilities
      pages/                # Route pages (13 pages)
      services/             # API service functions
      stores/               # Zustand auth store
      types/                # TypeScript interfaces
  ai-service/               # Python/FastAPI AI service
    app/
      main.py               # FastAPI entry point
      config.py             # Pydantic settings
      embeddings/           # SentenceTransformer embedding
      models/               # LLM abstraction (OpenAI/Gemini/Ollama)
      parsers/              # Document parsers (PDF, DOCX, Excel, CSV, TXT, Image)
      prompts/              # QA, condense, follow-up prompt templates
      retrievers/           # Qdrant retrieval pipeline
      routers/              # Chat, search, processing API routes
      workers/              # Background job worker, document processor
  docker-compose.yml        # 8-service Docker Compose
  .env / .env.example       # Environment configuration
```

## Technology Stack

| Layer | Technology |
|-------|------------|
| Frontend | React 18, TypeScript, Vite, Tailwind CSS, ShadCN UI, React Query, Zustand |
| Backend | Go 1.22, Fiber v2, pgx v5, JWT, Redis |
| AI Service | Python 3.11, FastAPI, LangChain, Sentence Transformers |
| Database | PostgreSQL 16 (metadata), Qdrant (vectors) |
| Cache/Queue | Redis 7 |
| Object Storage | MinIO (S3-compatible) |
| Container Runtime | Docker Compose |
| LLM | Ollama (local, default: llama3.2) or OpenAI/Gemini |
