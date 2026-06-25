Build a production-grade AI-powered Document Q&A Platform using React, TypeScript, Go, Python, PostgreSQL, Qdrant, Redis, and MinIO.

# Objective

Users should be able to upload documents, create knowledge bases, and ask questions in natural language. The system should use Retrieval-Augmented Generation (RAG) to answer questions based only on uploaded documents and provide source citations.

# Architecture

Frontend:

* React
* TypeScript
* Vite
* Tailwind CSS
* ShadCN UI
* React Query
* React Router

Backend:

* Golang
* Fiber framework
* JWT Authentication
* REST APIs
* WebSocket support for streaming responses

AI Service:

* Python FastAPI
* LangChain
* PyMuPDF
* Sentence Transformers
* OpenAI/Gemini compatible provider abstraction

Infrastructure:

* PostgreSQL
* Redis
* Qdrant Vector Database
* MinIO Object Storage
* Docker Compose

# Multi-Tenant Design

Support:

* Organizations
* Users
* Projects
* Knowledge Bases

Each organization should have isolated data.

# Core Features

1. Authentication

* Register
* Login
* Logout
* Refresh token
* Forgot password
* Role-based access

2. Dashboard

* Overview statistics
* Recent uploads
* Recent chats
* Storage usage

3. Document Management

* Upload PDF
* Upload DOCX
* Upload TXT
* Upload CSV
* Upload XLSX
* Delete document
* Download document
* Document metadata
* Document versioning

4. Knowledge Base

* Create knowledge base
* Assign documents
* Remove documents
* Rebuild embeddings
* View indexing status

5. AI Chat

* Chat with selected knowledge base
* Streaming responses
* Conversation history
* Citations and references
* Suggested follow-up questions

6. Search

* Semantic search
* Keyword search
* Hybrid search

7. Admin

* User management
* Organization management
* System settings
* Usage monitoring

# Document Processing Pipeline

When a document is uploaded:

1. Store original file in MinIO
2. Create processing job
3. Push job to Redis queue
4. Python worker processes file
5. Extract text
6. Chunk content
7. Generate embeddings
8. Store vectors in Qdrant
9. Mark document as indexed

# Chunking Strategy

* Chunk size: 500 tokens
* Overlap: 100 tokens
* Preserve page information
* Preserve section headings
* Preserve document metadata

# Supported Parsers

PDF:

* PyMuPDF

DOCX:

* python-docx

Excel:

* openpyxl
* pandas

CSV:

* pandas

Images:

* OCR support using Tesseract

# Vector Database

Use Qdrant.

Each vector must store:

* organization_id
* project_id
* document_id
* page_number
* chunk_id
* source_file
* text

# Retrieval Pipeline

Question
→ Embedding
→ Qdrant Search
→ Top K Chunks
→ Context Builder
→ LLM
→ Answer with Citations

# Database Schema

Create PostgreSQL schemas and migrations for:

users
organizations
projects
knowledge_bases
documents
document_versions
document_processing_jobs
conversations
messages
api_keys
audit_logs

# Backend Folder Structure

/backend
/cmd
/internal
/auth
/users
/organizations
/documents
/chat
/knowledgebase
/storage
/queue
/database
/middleware
/config
/pkg

Follow Clean Architecture principles.

# Frontend Folder Structure

/frontend
/src
/components
/pages
/features
/services
/hooks
/layouts
/types
/utils

Use feature-based architecture.

# AI Service Structure

/ai-service
/api
/workers
/embeddings
/parsers
/retrievers
/prompts
/models

# API Requirements

Generate:

* OpenAPI documentation
* Request validation
* Error handling
* Structured logging
* Rate limiting
* Health checks

# Security

* JWT Authentication
* Password hashing using bcrypt
* RBAC
* Input validation
* File type validation
* Upload size limits
* Audit logging

# Docker Setup

Create:

* docker-compose.yml
* Dockerfiles
* Development environment
* Production environment

Services:

* frontend
* backend
* ai-service
* postgres
* redis
* qdrant
* minio

# Deliverables

Generate:

1. Complete project architecture
2. Database schema
3. API specifications
4. Backend implementation
5. Frontend implementation
6. AI service implementation
7. Docker deployment
8. README
9. Environment configuration
10. Production deployment guide

Follow production-grade coding standards, modular architecture, scalability, maintainability, and enterprise-level best practices.
