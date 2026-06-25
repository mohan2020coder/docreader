# API Reference

## Overview

The DocReader platform exposes **47 REST endpoints** and **1 WebSocket endpoint** across 8 domain groups. All REST endpoints return a standardized response envelope.

---

## Standard Response Format

### Success Response

```json
{
  "success": true,
  "data": { ... },
  "meta": {
    "total": 100,
    "page": 1,
    "limit": 20
  }
}
```

### Error Response

```json
{
  "success": false,
  "error": {
    "code": 400,
    "message": "Validation failed",
    "details": [
      { "field": "email", "message": "Email is required" }
    ]
  }
}
```

### HTTP Status Codes

| Code | Meaning |
|------|---------|
| 200 | Success |
| 201 | Created |
| 400 | Bad request / Validation error |
| 401 | Unauthorized (invalid/expired token) |
| 402 | Storage limit exceeded |
| 403 | Forbidden (insufficient role) |
| 404 | Not found |
| 409 | Conflict (e.g., duplicate email) |
| 429 | Rate limit exceeded |
| 500 | Internal server error |

---

## Authentication

All authenticated endpoints require a Bearer JWT token:

```
Authorization: Bearer <access_token>
```

### POST /api/v1/auth/register

Create a new account and organization. No auth required.

**Request**:
```json
{
  "email": "user@example.com",
  "password": "securepassword123",
  "first_name": "John",
  "last_name": "Doe",
  "org_name": "Acme Corp",
  "org_slug": "acme-corp"
}
```

**Response** (201):
```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "a1b2c3d4e5f6...",
  "expires_in": 900,
  "user": {
    "id": "uuid",
    "organization_id": "uuid",
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "role": "admin",
    "is_active": true,
    "email_verified": true,
    "last_login_at": "2026-06-25T12:00:00Z",
    "created_at": "2026-06-25T12:00:00Z",
    "updated_at": "2026-06-25T12:00:00Z"
  }
}
```

### POST /api/v1/auth/login

Sign in with email and password. No auth required.

**Request**:
```json
{
  "email": "user@example.com",
  "password": "securepassword123"
}
```

**Response** (200): Same format as register (tokens + user).

### POST /api/v1/auth/refresh

Exchange a refresh token for new access/refresh tokens. No auth required.

**Request**:
```json
{
  "refresh_token": "a1b2c3d4e5f6..."
}
```

**Response** (200): New tokens + user.

### POST /api/v1/auth/logout

Invalidate the current refresh token. No auth required.

**Request**:
```json
{
  "refresh_token": "a1b2c3d4e5f6..."
}
```

**Response** (200): `{ "message": "Logged out successfully" }`

### POST /api/v1/auth/forgot-password

Request a password reset email. No auth required. Always returns 200 (even if email not found) to prevent email enumeration.

**Request**:
```json
{
  "email": "user@example.com"
}
```

### POST /api/v1/auth/reset-password

Complete password reset with token from email. No auth required.

**Request**:
```json
{
  "token": "reset-token-from-redis",
  "new_password": "newsecurepassword456"
}
```

### GET /api/v1/auth/me

Get current authenticated user's profile.

**Headers**: `Authorization: Bearer <token>`

**Response** (200): User object.

---

## Users

### GET /api/v1/users

List users (paginated). Admin only.

**Query params**: `page`, `limit` (defaults: 1, 20)

### GET /api/v1/users/:id

Get single user. Any authenticated user (scoped to org).

### PUT /api/v1/users/:id

Update user profile. Own profile or admin.

**Request**:
```json
{
  "first_name": "Jane",
  "last_name": "Smith"
}
```

### DELETE /api/v1/users/:id

Soft-delete user. Scoped to organization.

### PUT /api/v1/users/:id/role

Update user role. Admin only.

**Request**:
```json
{
  "role": "member"
}
```

Roles: `admin`, `member`, `viewer`

---

## Organizations

### GET /api/v1/organizations

List organizations. Admin only.

### GET /api/v1/organizations/:id

Get organization details. Own org or admin.

### PUT /api/v1/organizations/:id

Update organization. Own org or admin.

**Request**:
```json
{
  "name": "New Name",
  "logo_url": "https://example.com/logo.png"
}
```

### GET /api/v1/organizations/:id/stats

Get organization usage statistics.

**Response**:
```json
{
  "total_users": 5,
  "total_documents": 42,
  "total_projects": 3,
  "total_knowledge_bases": 2,
  "storage_used": 104857600,
  "storage_limit": 10737418240,
  "storage_percent": 0.98
}
```

---

## Projects

### GET /api/v1/projects

List projects for the authenticated user's organization.

### POST /api/v1/projects

Create a project.

**Request**:
```json
{
  "name": "My Project",
  "description": "Project description"
}
```

### GET /api/v1/projects/:id

Get project details.

### PUT /api/v1/projects/:id

Update project.

### DELETE /api/v1/projects/:id

Soft-delete project.

---

## Documents

### POST /api/v1/documents/upload?project_id=xxx

Upload a document. Multipart form data.

**Query params**: `project_id` (required), `knowledge_base_id` (optional)

**Form data**: `file` (the file to upload)

**Supported types**: PDF, DOCX, TXT, CSV, XLSX, XLS, PNG, JPG, JPEG, GIF, TIFF, BMP

**Max file size**: 50 MB

**Response** (201):
```json
{
  "id": "uuid",
  "filename": "report.pdf",
  "file_size": 1048576,
  "file_type": "pdf",
  "status": "pending",
  "created_at": "2026-06-25T12:00:00Z"
}
```

### GET /api/v1/documents

List documents. Filterable by `project_id`, `knowledge_base_id`, `status`.

**Query params**: `page`, `limit`, `search`, `project_id`, `knowledge_base_id`, `status`, `sort_by`, `sort_order`

### GET /api/v1/documents/:id

Get document details.

**Response**:
```json
{
  "id": "uuid",
  "organization_id": "uuid",
  "project_id": "uuid",
  "knowledge_base_id": "uuid",
  "filename": "report.pdf",
  "file_size": 1048576,
  "file_type": "pdf",
  "mime_type": "application/pdf",
  "page_count": 15,
  "chunk_count": 42,
  "status": "indexed",
  "processing_error": null,
  "created_at": "2026-06-25T12:00:00Z"
}
```

### DELETE /api/v1/documents/:id

Soft-delete document and remove from storage.

### GET /api/v1/documents/:id/download

Get a presigned download URL (15-minute expiry).

**Response**:
```json
{
  "url": "https://minio:9000/documents/...?...",
  "filename": "report.pdf"
}
```

### GET /api/v1/documents/:id/versions

List version history for a document.

### POST /api/v1/documents/:id/reprocess

Reset document status to `pending` and re-enqueue processing job.

---

## Knowledge Bases

### GET /api/v1/knowledge-bases?project_id=xxx

List knowledge bases for a project (paginated).

### POST /api/v1/knowledge-bases

Create a knowledge base.

**Request**:
```json
{
  "project_id": "uuid",
  "name": "Product Documentation",
  "description": "All product docs",
  "config": {
    "chunk_size": 500,
    "chunk_overlap": 100
  }
}
```

### GET /api/v1/knowledge-bases/:id

Get KB details with document count and vector count.

### PUT /api/v1/knowledge-bases/:id

Update KB name, description, or config.

### DELETE /api/v1/knowledge-bases/:id

Soft-delete KB.

### POST /api/v1/knowledge-bases/:id/documents

Assign documents to the KB.

**Request**:
```json
{
  "document_ids": ["uuid1", "uuid2", "uuid3"]
}
```

### DELETE /api/v1/knowledge-bases/:id/documents/:docId

Remove a document from the KB.

### POST /api/v1/knowledge-bases/:id/rebuild

Trigger full embedding rebuild. Drops and recreates the Qdrant collection, then reprocesses all documents.

### GET /api/v1/knowledge-bases/:id/status

Get indexing status.

**Response**:
```json
{
  "is_indexed": true,
  "progress": "100% - 42 vectors indexed"
}
```

---

## Conversations (Chat)

### GET /api/v1/conversations

List conversations for the authenticated user.

**Query params**: `page`, `limit`, `search`

### POST /api/v1/conversations

Create a new conversation.

**Request**:
```json
{
  "project_id": "uuid",
  "knowledge_base_id": "uuid",
  "title": "Chat about Q4 Report"
}
```

### GET /api/v1/conversations/:id

Get conversation details.

### PUT /api/v1/conversations/:id

Update conversation (title, knowledge_base_id).

**Request**:
```json
{
  "title": "Updated Title",
  "knowledge_base_id": "uuid"
}
```

### DELETE /api/v1/conversations/:id

Soft-delete conversation.

### POST /api/v1/conversations/:id/messages

Send a message (non-streaming response).

**Request**:
```json
{
  "content": "What does the document say about Q4 revenue?",
  "knowledge_base_id": "uuid"
}
```

**Response** (200):
```json
{
  "content": "According to the Q4 report, revenue grew by 15%...",
  "tokens_used": 142,
  "citations": [
    {
      "document_id": "uuid",
      "document_name": "Q4_Report.pdf",
      "source": "Q4_Report.pdf",
      "page_number": 3,
      "page": 3,
      "excerpt": "Revenue growth of 15% was driven by...",
      "score": 0.92
    }
  ],
  "suggested_questions": [
    "What drove the revenue growth?",
    "How does this compare to Q3?"
  ]
}
```

### POST /api/v1/conversations/:id/messages/stream

Send a message with SSE streaming response.

**Request**: Same as non-streaming.

**Response**: `text/event-stream`

```
data: {"type": "citations", "citations": [...]}

data: {"content": "According to the Q4 report, revenue grew by..."}
data: {"content": " 15% compared to the previous quarter..."}
data: {"type": "citations", "citations": [{"document_id": "uuid", ...}]}
data: {"type": "suggestions", "suggestions": ["What drove the revenue growth?"]}
data: [DONE]
```

### GET /api/v1/conversations/:id/messages

Get message history for a conversation (paginated, chronological).

**Query params**: `page`, `limit`

---

## WebSocket Chat

### WS /api/v1/ws/chat/:conversationId?token=<jwt>

Real-time bidirectional chat over WebSocket.

**Auth**: JWT token via `token` query parameter or `Sec-WebSocket-Protocol` header.

**Client → Server**:
```json
{ "content": "What is this document about?" }
```

**Server → Client**:
```json
{ "type": "start" }
{ "type": "token", "content": "This document discusses...", "citations": [...], "suggestions": [...] }
{ "type": "token", "content": " artificial intelligence..." }
{ "type": "done" }
```

---

## Search

### POST /api/v1/search

Semantic search without LLM generation. Returns raw chunks and scores.

**Request**:
```json
{
  "query": "artificial intelligence",
  "knowledge_base_id": "uuid",
  "top_k": 5,
  "filters": { "doc_id": "uuid" }
}
```

**Response**:
```json
{
  "chunks": [
    {
      "id": "uuid",
      "text": "Artificial intelligence is transforming...",
      "metadata": { "document_id": "uuid", "page_number": 3, "source_file": "ai.pdf" }
    }
  ],
  "scores": [0.95, 0.88, 0.76, 0.65, 0.54]
}
```

**This endpoint is on the AI Service directly** at `http://ai-service:8000/api/v1/search`.

---

## Admin

### GET /api/v1/admin/stats

System-wide statistics. Admin only.

**Response**:
```json
{
  "total_documents": 142,
  "total_knowledge_bases": 8,
  "total_users": 25,
  "total_organizations": 5,
  "total_storage_used": 524288000,
  "total_queries": 1234,
  "documents_by_status": {
    "pending": 3,
    "processing": 1,
    "indexed": 136,
    "failed": 2
  },
  "queries_over_time": [
    { "date": "2026-06-01", "count": 45 },
    { "date": "2026-06-02", "count": 52 }
  ]
}
```

---

## Health

### GET /api/v1/health

Health check endpoint (no auth required).

**Response**:
```json
{
  "status": "healthy",
  "timestamp": "2026-06-25T12:00:00Z",
  "version": "1.0.0"
}
```

---

## AI Service Health

### GET /health

AI service health check (port 8000, no auth).

**Response**:
```json
{
  "status": "healthy",
  "service": "DocReader AI Service",
  "environment": "production"
}
```

---

## Processing Jobs (AI Service)

These endpoints are on the AI Service directly at `http://ai-service:8000/api/v1`.

### POST /api/v1/process

Queue a document processing job.

**Query params**: `document_id`, `knowledge_base_id`, `file_path`, `org_id`, `project_id`, `user_id`

### POST /api/v1/reprocess

Delete existing vectors and re-queue processing.

**Query params**: Same as /process.

### GET /api/v1/status/{job_id}

Get job processing status.

**Response**:
```json
{
  "job_id": "uuid",
  "status": "processing",
  "progress": 45,
  "error": null,
  "created_at": "2026-06-25T12:00:00Z",
  "updated_at": "2026-06-25T12:00:30Z"
}
```
