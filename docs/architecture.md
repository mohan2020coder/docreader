# Architecture Overview

## System Architecture

DocReader follows a **microservices-style architecture** with three application services and five infrastructure services:

```
                      Internet
                         |
                   [Port 3000]
                +-------+--------+
                |   Frontend     |
                |  nginx:80      |
                |  (React SPA)   |
                +-------+--------+
                        |
             /api/ proxy + WebSocket
                        |
                +-------v--------+
                |   Backend      |  Port 8080
                |   Go/Fiber     |
                +---+-------+----+
                    |       |
        +-----------+  +----v---------+
        | AI Service |  |   ollama    |
        | FastAPI    |  |   LLM       |
        | Port 8000  |  |   Port 11434|
        +--+--+--+---+  +-------------+
           |  |  |
 +---------+  |  +----------+
 |            |             |
+----v---+  +----v---+   +-----v------+
| Redis  |  | Qdrant |   | PostgreSQL |
| Queue  |  | Vectors|   | Metadata   |
| Cache  |  | 6333   |   | 5432       |
+--------+  +--------+   +------------+

+-----------+
|  MinIO    |
| Objects   |
| 9000/9001 |
+-----------+
```

## Service Responsibilities

### Frontend (React/TypeScript)
- **Purpose**: Single-page application serving the user interface
- **Key role**: Routes all traffic through nginx; proxies `/api/` calls to the backend
- **State management**: Zustand for auth, React Query for server state
- **Streaming**: Native `fetch()` with `ReadableStream` for SSE chat responses

### Backend (Go/Fiber)
- **Purpose**: REST API gateway, authentication, business logic
- **Key role**: All client requests pass through the backend; it coordinates between the frontend and AI service
- **Authentication**: JWT access tokens + refresh tokens stored in Redis
- **Multi-tenancy**: Every query is scoped by `organization_id` extracted from the JWT

### AI Service (Python/FastAPI)
- **Purpose**: RAG pipeline — document processing, embedding, retrieval, LLM generation
- **Key role**: Operates both synchronously (chat requests) and asynchronously (background document processing)
- **LLM abstraction**: Supports OpenAI, Google Gemini, or local Ollama via a provider-agnostic interface
- **Embeddings**: Local Sentence Transformer model (`all-MiniLM-L6-v2`, 384 dimensions)

### PostgreSQL
- **Purpose**: Primary data store for all structured data
- **Data stored**: Users, organizations, projects, knowledge bases, documents, conversations, messages, API keys, audit logs
- **Schema**: `docreader` PostgreSQL schema with 10 tables + 13 indexes

### Redis
- **Purpose**: Caching, job queue, rate limiting, token storage
- **Key uses**:
  - Refresh token storage (with 7-day TTL)
  - Password reset tokens (with 1-hour TTL)
  - Job queue for document processing (`docreader:jobs:document_processing`)
  - Sliding-window rate limiter

### Qdrant
- **Purpose**: Vector database for semantic search
- **Data stored**: Document chunk embeddings with metadata payloads
- **Collection naming**: One collection per knowledge base (`kb_{knowledge_base_id}`)
- **Vector size**: 384 (matching `all-MiniLM-L6-v2`)
- **Distance metric**: COSINE
- **Payload**: Each vector stores `org_id`, `project_id`, `doc_id`, `chunk_id`, `source_file`, `page_number`, `text`

### MinIO
- **Purpose**: Object storage for uploaded documents
- **Bucket**: `documents`
- **Path pattern**: `{org_id}/{project_id}/{document_uuid}.{ext}`
- **Access**: Presigned URLs for downloads with 15-minute expiry

### Ollama
- **Purpose**: Local LLM inference (optional — can be replaced with OpenAI/Gemini)
- **Model**: `llama3.2` (default)
- **Connection**: HTTP API at port 11434

## Design Decisions

### Why Go/Fiber for the Backend?
- **Performance**: Fiber is a fast HTTP framework built on Fasthttp, well-suited for high-concurrency API workloads
- **Simplicity**: No external framework dependencies; clean middleware chain
- **Static binary**: Compiles to a single binary (~25MB) for easy deployment
- **pgx client**: Direct PostgreSQL driver without ORM overhead

### Why Python/FastAPI for the AI Service?
- **ML ecosystem**: Python is the standard language for AI/ML workloads
- **Async support**: FastAPI's native async handles streaming SSE efficiently
- **Library availability**: LangChain, Sentence Transformers, PyMuPDF, Tesseract all have mature Python bindings

### Why SSE over WebSocket for Streaming?
- The SSE streaming endpoint (`POST /conversations/:id/messages/stream`) uses Server-Sent Events rather than WebSocket
- **Advantage**: Simpler client implementation — standard `fetch()` with `ReadableStream`
- **Trade-off**: Unidirectional (server-to-client only). Bidirectional chat is handled by a separate WebSocket endpoint
- Both approaches are supported: SSE for REST clients, WebSocket for real-time bidirectional chat

### Multi-Tenancy
- All data is scoped by `organization_id`
- Users belong to exactly one organization (created during registration)
- Projects, knowledge bases, documents, and conversations are all organization-scoped
- JWT tokens embed `org` (organization_id) and `sub` (user_id)
- Middleware extracts and injects these into request context

### Soft Deletes
- All primary entities (users, organizations, projects, documents, knowledge bases, conversations) use soft deletion via `deleted_at` timestamps
- Queries universally filter `WHERE deleted_at IS NULL`

## Data Flow Diagrams

### Document Upload & Processing

```
User uploads PDF
       |
       v
Frontend -> POST /api/v1/documents/upload?project_id=xxx
       |
       v
Backend:
  1. Validate file type + size
  2. Check org storage limit
  3. Upload to MinIO (path: org/project/uuid.pdf)
  4. Insert DB record (status: 'pending')
  5. Enqueue Redis job {type: "process", document_id, ...}
  6. Update org storage_used
       |
       v
AI Service Worker (background):
  1. Dequeue job from Redis
  2. Download file from MinIO
  3. Parse with appropriate parser (PDF, DOCX, etc.)
  4. Chunk text (500 tokens, 100 overlap)
  5. Generate embeddings (384-dim vectors)
  6. Upsert vectors to Qdrant
  7. Update DB: status = 'indexed', page_count, chunk_count
```

### Chat Query (Streaming)

```
User asks "What does this document say about X?"
       |
       v
Frontend -> POST /api/v1/conversations/:id/messages/stream
(SSE with ReadableStream reader)
       |
       v
Backend:
  1. Insert user message in DB
  2. Forward to AI Service: POST /api/v1/chat/stream
       |
       v
AI Service:
  1. Embed the question (384-dim vector)
  2. Search Qdrant for top-5 relevant chunks
  3. Build context from retrieved chunks
  4. Call LLM with: QA_PROMPT(context, question)
  5. Stream answer tokens back via SSE
  6. Generate follow-up suggestions
       |
       v
Backend proxies SSE events:
  - "answer" tokens -> {"content": "..."}
  - "citations" -> forwarded as-is
  - "suggestions" -> forwarded as-is
  - On [DONE]: store full message in DB
       |
       v
Frontend:
  - Renders streaming text in MessageBubble
  - Shows citations as badges
  - Shows follow-up suggestions as buttons
```

## Chunking Strategy

| Parameter | Value |
|-----------|-------|
| Chunk size | 500 tokens |
| Chunk overlap | 100 tokens |
| Separators | `\n\n`, `\n`, `. `, ` `, `""` |
| Preserved metadata | page_number, headings, source_file, org_id, project_id, doc_id |

## Retrieval Pipeline

```
Question
  |-> Embedder (SentenceTransformer)
  |-> Qdrant search (top_k=5, COSINE distance)
  |-> Retrieved chunks + scores
  |-> Context builder (formatted with source citations)
  |-> LLM generation (QA_PROMPT)
  |-> Answer + Citations + Follow-up questions
```

## Security Design

- **Password hashing**: bcrypt (via `golang.org/x/crypto`)
- **JWT tokens**: HMAC-SHA256 signed, 15-minute access, 7-day refresh
- **Rate limiting**: Redis-backed sliding window (100 requests/60s per IP)
- **RBAC**: Three roles — `admin`, `member`, `viewer`
- **File validation**: Extension check + MIME type mapping for 12 file types
- **Upload limits**: 50 MB max file size
- **Audit logging**: All actions logged to `audit_logs` table
- **Tenant isolation**: All queries filter by `organization_id`
