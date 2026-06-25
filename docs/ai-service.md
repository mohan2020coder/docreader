# AI Service Documentation

## Overview

The AI Service is a **Python FastAPI** application that powers the core **Retrieval-Augmented Generation (RAG)** pipeline. It handles document processing, text embedding, vector search, and AI-powered chat with streaming responses.

**Total Python files**: 30
**Total lines**: ~2,100

---

## Project Structure

```
ai-service/app/
  main.py                    -- FastAPI entry point with lifespan
  config.py                  -- Pydantic settings from .env
  database.py                -- SQLAlchemy engine + session
  models.py                  -- Pydantic DTOs
  redis_client.py            -- Async Redis singleton + job queue
  qdrant_client.py           -- Qdrant vector DB wrapper
  minio_client.py            -- MinIO S3 client wrapper
  models/
    __init__.py              -- Pydantic request/response models
    llm.py                   -- LLM abstraction (OpenAI/Gemini/Ollama)
  embeddings/
    embedder.py              -- SentenceTransformer embedding
  parsers/
    __init__.py              -- Parser registry (factory)
    pdf_parser.py            -- PyMuPDF PDF parser
    docx_parser.py           -- python-docx DOCX parser
    text_parser.py           -- Plain text parser
    csv_parser.py            -- pandas CSV parser
    excel_parser.py          -- openpyxl/pandas Excel parser
    image_parser.py          -- Tesseract OCR image parser
  prompts/
    templates.py             -- QA, condense, follow-up templates
  retrievers/
    retriever.py             -- Embed + Qdrant search + context builder
  routers/
    chat.py                  -- Chat (stream + non-stream) and search API
    processing.py            -- Document processing job API
  workers/
    worker.py                -- Background job worker loop
    document_processor.py    -- Core document processing pipeline
```

---

## Configuration: `config.py`

Uses `pydantic-settings` to read from environment variables:

| Setting | Default | Purpose |
|---------|---------|---------|
| `APP_NAME` | `DocReader AI Service` | Service identity |
| `APP_ENV` | `development` | Environment |
| `REDIS_HOST` / `REDIS_PORT` | `localhost:6379` | Redis connection |
| `QDRANT_HOST` / `QDRANT_PORT` | `localhost:6333` | Qdrant gRPC connection |
| `MINIO_ENDPOINT` / keys | `localhost:9000` | MinIO S3 storage |
| `DATABASE_URL` | (required) | PostgreSQL connection string |
| `OPENAI_API_KEY` / `OPENAI_MODEL` | `gpt-4o-mini` | OpenAI LLM config |
| `GEMINI_API_KEY` | None | Google Gemini API key |
| `OLLAMA_BASE_URL` / `OLLAMA_MODEL` | `localhost:11434` / `llama3.2` | Local Ollama config |
| `LLM_PROVIDER` | `ollama` | Active LLM: `openai`, `gemini`, `ollama` |
| `EMBEDDING_MODEL` | `all-MiniLM-L6-v2` | SentenceTransformer model |
| `CHUNK_SIZE` | `500` | Text chunk size in tokens |
| `CHUNK_OVERLAP` | `100` | Chunk overlap in tokens |
| `TOP_K` | `5` | Default retrieval count |

---

## Entry Point: `main.py`

```python
@asynccontextmanager
async def lifespan(app: FastAPI):
    # Startup
    await redis_client.connect()
    await qdrant.connect()
    worker_task = asyncio.create_task(worker.run())
    yield
    # Shutdown
    worker_task.cancel()
    await redis_client.disconnect()
```

- Creates FastAPI with lifespan handler for graceful startup/shutdown
- CORS middleware (all origins)
- Registers routers: `processing.router`, `chat.router`
- Endpoint: `GET /health` → `{"status": "healthy", "service", "environment"}`

---

## LLM Abstraction: `models/llm.py` (292 lines)

### Base Class: `BaseLLM`

```python
class BaseLLM(ABC):
    async def generate(question, context, history) -> str
    async def generate_stream(question, context, history) -> AsyncIterator[str]
    async def condense_question(question, chat_history) -> str
    async def generate_follow_up(question, answer) -> list[str]
```

### Three Implementations

#### 1. OpenAILLM
- Uses `langchain_openai.ChatOpenAI` with `gpt-4o-mini` model
- Temperature: 0.1, Max tokens: 2048
- Streaming and non-streaming instances
- Requires `OPENAI_API_KEY`

#### 2. GeminiLLM
- Uses `langchain_google_genai.ChatGoogleGenerativeAI` with `gemini-pro`
- Falls back to OpenAI if library unavailable
- Requires `GEMINI_API_KEY`

#### 3. OllamaLLM
- Raw HTTP calls to `http://ollama:11434/api/chat`
- No external API keys required (local inference)
- Uses streaming via `aiter_lines()` for SSE parsing
- Default model: `llama3.2`

### Factory

```python
def get_llm() -> BaseLLM:
    provider = settings.LLM_PROVIDER  # 'openai', 'gemini', or 'ollama'
    # Returns appropriate implementation
```

---

## Embedding Generation: `embeddings/embedder.py`

```python
class Embedder:
    def load_model(self) -> SentenceTransformer:
        # Lazy-loads model (all-MiniLM-L6-v2, 384-dim)

    def embed(self, text: str) -> list[float]:
        # Single text → normalized vector

    def embed_batch(self, texts: list[str]) -> list[list[float]]:
        # Batch embedding for document processing

    def normalize(self, vector: np.ndarray) -> np.ndarray:
        # L2 normalization
```

- Singleton pattern
- Model: `sentence-transformers/all-MiniLM-L6-v2` (384 dimensions)
- L2 normalization applied to all vectors
- `embed_batch()` used during document processing for efficiency

---

## Prompt Templates: `prompts/templates.py`

### QA_PROMPT
```
You are a helpful assistant that answers questions based on the provided context.
Answer only using the information from the context. If you cannot find the answer,
say "I cannot find this information in the provided documents."

Context:
{context}

Question: {question}

Answer concisely and cite sources using [Source: filename, Page X] format.
```

### CONDENSE_PROMPT
Rephrases a follow-up question as a standalone question using conversation history.

### FOLLOW_UP_PROMPT
Generates 3-5 follow-up questions based on the original question and answer.

---

## Retrieval Pipeline: `retrievers/retriever.py`

```python
class Retriever:
    async def retrieve(
        self,
        query: str,
        knowledge_base_id: str,
        top_k: int = 5,
        filters: dict = None
    ) -> tuple[list[DocumentChunk], list[float]]:
        # 1. Embed query → vector
        # 2. Qdrant search → chunks + scores
        # 3. Return DocumentChunk objects

    def build_context(self, chunks: list[DocumentChunk]) -> str:
        # Format chunks with source citations:
        # --- chunk 1 [Source: file.pdf, Page 3] ---
        # chunk text...
        # --- chunk 2 [Source: file.pdf, Page 5] ---
        # chunk text...
```

**Retrieval steps**:
1. Embed user's question into a 384-dim vector
2. Search Qdrant for top-K nearest neighbors in the KB's collection
3. Apply optional payload filters (e.g., `org_id`, `doc_id`)
4. Return chunks with COSINE similarity scores
5. Build formatted context string with source citations

---

## RAG Pipeline (End-to-End)

```
User Question
    |
    v
[API Router: /api/v1/chat or /api/v1/chat/stream]
    |
    v
[condense_question()] -- if conversation_id provided
    |  (rephrase follow-up as standalone question)
    v
[retriever.retrieve()]
    |  -> embedder.embed(query) → vector
    |  -> qdrant.search(kb_id, vector, top_k, filters) → chunks + scores
    v
[retriever.build_context(chunks)]
    |  → formatted context string
    v
[llm.generate() or generate_stream()]
    |  → QA_PROMPT(context, question) → answer tokens
    v
[llm.generate_follow_up()]
    |  → FOLLOW_UP_PROMPT(question, answer) → 3-5 suggestions
    v
[Response: ChatResponse or SSE stream]
    |  → answer + citations (deduped, max 10) + suggested_questions
```

---

## Document Parsers

### Parser Registry: `parsers/__init__.py`

```python
PARSER_REGISTRY = {
    '.pdf': PDFParser,
    '.docx': DOCXParser,
    '.doc': DOCXParser,
    '.xlsx': ExcelParser,
    '.xls': ExcelParser,
    '.csv': CSVParser,
    '.txt': TextParser,
    '.text': TextParser,
    '.md': TextParser,
    '.rst': TextParser,
    '.png': ImageParser,
    '.jpg': ImageParser,
    '.jpeg': ImageParser,
    '.tiff': ImageParser,
    '.tif': ImageParser,
    '.bmp': ImageParser,
}

def get_parser(extension: str) -> BaseParser:
    return PARSER_REGISTRY.get(extension, TextParser)()
```

All parsers return `list[dict]` with `{"text": str, "metadata": dict}`.

### PDFParser (`pdf_parser.py`, 79 lines)
- **Library**: PyMuPDF (`fitz`)
- **Strategy**: One chunk per page
- **Heading detection**: Font size > 12pt + bold flag (font flags & 2^4)
- **Metadata**: title, author, subject from PDF properties
- **Output**: `[{text, metadata: {page_number, headings, ...}}]`

### DOCXParser (`docx_parser.py`, 71 lines)
- **Library**: python-docx
- **Strategy**: Split by heading styles (Heading 1-6)
- **Table extraction**: Each table as separate chunk with `[Table N]` prefix
- **Metadata**: title, author, subject, created, modified

### TextParser (`text_parser.py`, 46 lines)
- **Library**: chardet (encoding detection)
- **Strategy**: Split on double newlines
- **Heading detection**: ALL-CAPS lines or short first lines

### CSVParser (`csv_parser.py`, 42 lines)
- **Library**: pandas + chardet
- **Strategy**: Single chunk — pipe-delimited columns and rows

### ExcelParser (`excel_parser.py`, 42 lines)
- **Library**: openpyxl (read-only) + pandas
- **Strategy**: One chunk per sheet with sheet name header

### ImageParser (`image_parser.py`, 50 lines)
- **Library**: Pillow + pytesseract (Tesseract OCR)
- **Preprocessing**: Grayscale → contrast enhance (2x) → sharpen → binary threshold (128)
- **OCR config**: `--oem 3 --psm 6`

---

## Document Processing Pipeline

### `workers/document_processor.py` (156 lines)

```python
class DocumentProcessor:
    async def process_document(
        self, job: ProcessingJob
    ) -> None:
        # 1. Download file from MinIO
        # 2. Determine parser from extension
        # 3. Parse file → list of text sections
        # 4. Chunk with RecursiveCharacterTextSplitter (500/100 tokens)
        # 5. Tag metadata (org_id, project_id, doc_id, chunk_id, etc.)
        # 6. Embed all chunks in batch
        # 7. Upsert vectors to Qdrant
        # 8. Update PostgreSQL (status='indexed', page_count, chunk_count)
        # 9. Cleanup temp file
```

### `workers/worker.py` (193 lines)

```python
class ProcessingWorker:
    async def _run_loop(self):
        while True:
            # 1. Dequeue from document_processing queue (3s timeout)
            # 2. If empty, try kb_rebuild queue
            # 3. Dispatch to _process_job_with_retry() or _process_rebuild_job()
            # 4. Update Redis job status throughout
```

- **Retry**: 3 attempts via `tenacity` with exponential backoff
- **Rebuild**:
  1. Fetch all non-deleted documents for the KB
  2. Drop and recreate Qdrant collection
  3. Reset `vector_count` to 0
  4. Reprocess each document
  5. Update KB status to `active`

---

## API Routes

### Chat Router (`routers/chat.py`, 198 lines)

| Method | Route | Description |
|--------|-------|-------------|
| POST | `/api/v1/chat` | Non-streaming chat → `ChatResponse` |
| POST | `/api/v1/chat/stream` | SSE streaming chat |
| POST | `/api/v1/search` | Semantic search → chunks + scores |

**Streaming SSE events**:
```
data: {"type": "citations", "citations": [...]}
data: {"type": "answer", "content": "The document states that..."}
data: {"type": "answer", "content": " artificial intelligence"}
data: {"type": "answer", "content": " is transforming..."}
: keepalive  (every 10s during LLM delay)
data: {"type": "suggestions", "suggestions": ["What is X?", "How does Y work?"]}
data: [DONE]
```

### Processing Router (`routers/processing.py`, 115 lines)

| Method | Route | Description |
|--------|-------|-------------|
| POST | `/api/v1/process` | Queue document processing job |
| POST | `/api/v1/reprocess` | Delete vectors + re-queue |
| GET | `/api/v1/status/{job_id}` | Get job status |

---

## Infrastructure Clients

### Qdrant Client (`qdrant_client.py`, 186 lines)

```python
class QdrantClientWrapper:
    async def create_collection(kb_id)       # Create collection + payload indexes
    async def delete_collection(kb_id)       # Drop collection
    async def upsert_vectors(kb_id, points)  # Batch upsert (max 100/batch)
    async def search(kb_id, vector, top_k, filters)  # Semantic search
    async def delete_vectors(kb_id, doc_id)  # Delete by document
    async def get_collection_stats(kb_id)    # Vector count + status
```

- Collection name: `kb_{knowledge_base_id}`
- Vector size: 384
- Distance: COSINE
- Payload indexes on `org_id`, `project_id`, `doc_id`

### Redis Client (`redis_client.py`, 84 lines)

```python
class RedisClient:
    async def enqueue_job(queue, data)         # LPUSH
    async def dequeue_job(queue, timeout=3)    # BRPOP
    async def set_job_status(job_id, status, progress, error?)
    async def get_job_status(job_id)
    async def ack_job(queue, job_id)
    async def get_queue_length(queue)
```

- Job status stored in Redis hash: `job:{job_id}`

### MinIO Client (`minio_client.py`, 74 lines)

```python
class MinioClientWrapper:
    async def download_file(object_path) -> str     # Returns local file path
    async def get_file_stream(object_path) -> BinaryIO
    async def delete_file(object_path)
```

- Auto-creates bucket on connect
- Downloads to system temp directory
- Returns local path for parser to read

### Database (`database.py`, 35 lines)

```python
engine = create_async_engine(DATABASE_URL, pool_size=10, max_overflow=20)
SessionLocal = sessionmaker(engine)
```

- Used by worker to update document/KB status after processing
- Raw SQL queries via `sqlalchemy.text()`
- Only writes to `documents` and `knowledge_bases` tables

---

## Key Design Patterns

| Pattern | Usage |
|---------|-------|
| **Singleton** | All client wrappers (Redis, Qdrant, MinIO, Embedder, Retriever, Processor, Worker) |
| **Factory** | `get_parser(ext)` → parser instance, `get_llm()` → LLM implementation |
| **Async Worker** | Background loop with polling + tenacity retries |
| **SSE Streaming** | Chat responses via Server-Sent Events with keepalive |
| **Lazy Loading** | SentenceTransformer model loaded on first use (not at import) |
| **Multi-Tenant** | Qdrant payload includes `org_id` for tenant isolation |
| **Deduplication** | Citations deduplicated by `(document_id, page)` composite key |
