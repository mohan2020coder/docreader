# Database Schema

## Overview

PostgreSQL database with a `docreader` schema containing **10 tables** and **13 indexes**. All primary keys use UUIDs generated via the `pgcrypto` extension (`gen_random_uuid()`). Most entities use soft deletion via `deleted_at` timestamps.

---

## Entity Relationship Diagram

```
organizations (1) ──→ (N) users
organizations (1) ──→ (N) projects
organizations (1) ──→ (N) knowledge_bases
organizations (1) ──→ (N) documents
organizations (1) ──→ (N) conversations
organizations (1) ──→ (N) api_keys
organizations (1) ──→ (N) audit_logs
organizations (1) ──→ (N) document_processing_jobs

users (1) ──→ (N) projects (created_by)
users (1) ──→ (N) knowledge_bases (created_by)
users (1) ──→ (N) documents (uploaded_by)
users (1) ──→ (N) document_versions (created_by)
users (1) ──→ (N) conversations
users (1) ──→ (N) api_keys

projects (1) ──→ (N) knowledge_bases
projects (1) ──→ (N) documents
projects (1) ──→ (N) conversations

knowledge_bases (1) ──→ (N) documents
knowledge_bases (1) ──→ (N) conversations

documents (1) ──→ (N) document_versions
documents (1) ──→ (N) document_processing_jobs

conversations (1) ──→ (N) messages
```

---

## Table: organizations

Stores organization/tenant information.

```sql
CREATE TABLE docreader.organizations (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(255) NOT NULL,
    slug            VARCHAR(100) NOT NULL UNIQUE,
    logo_url        TEXT,
    settings        JSONB DEFAULT '{}',
    storage_used    BIGINT DEFAULT 0,
    storage_limit   BIGINT DEFAULT 10737418240,  -- 10 GB
    is_active       BOOLEAN DEFAULT true,
    created_at      TIMESTAMPTZ DEFAULT NOW(),
    updated_at      TIMESTAMPTZ DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);
```

| Column | Type | Description |
|--------|------|-------------|
| `id` | UUID | Primary key |
| `name` | VARCHAR(255) | Organization display name |
| `slug` | VARCHAR(100) | URL-friendly identifier (unique) |
| `logo_url` | TEXT | Organization logo |
| `settings` | JSONB | Flexible settings storage |
| `storage_used` | BIGINT | Current storage usage in bytes |
| `storage_limit` | BIGINT | Max storage capacity (10 GB default) |
| `is_active` | BOOLEAN | Whether organization is active |
| `created_at` | TIMESTAMPTZ | Creation timestamp |
| `updated_at` | TIMESTAMPTZ | Last update timestamp |
| `deleted_at` | TIMESTAMPTZ | Soft deletion timestamp |

---

## Table: users

Stores user accounts. Each user belongs to one organization.

```sql
CREATE TABLE docreader.users (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id   UUID NOT NULL REFERENCES docreader.organizations(id),
    email             VARCHAR(255) NOT NULL UNIQUE,
    password_hash     VARCHAR(255) NOT NULL,
    first_name        VARCHAR(100) NOT NULL DEFAULT '',
    last_name         VARCHAR(100) NOT NULL DEFAULT '',
    role              VARCHAR(20) NOT NULL DEFAULT 'member'
                      CHECK (role IN ('admin', 'member', 'viewer')),
    avatar_url        TEXT,
    is_active         BOOLEAN DEFAULT true,
    email_verified_at TIMESTAMPTZ,
    last_login_at     TIMESTAMPTZ,
    created_at        TIMESTAMPTZ DEFAULT NOW(),
    updated_at        TIMESTAMPTZ DEFAULT NOW(),
    deleted_at        TIMESTAMPTZ
);
```

| Column | Type | Description |
|--------|------|-------------|
| `id` | UUID | Primary key |
| `organization_id` | UUID | Foreign key to organizations |
| `email` | VARCHAR(255) | Email address (unique) |
| `password_hash` | VARCHAR(255) | bcrypt password hash |
| `first_name` | VARCHAR(100) | First name |
| `last_name` | VARCHAR(100) | Last name |
| `role` | VARCHAR(20) | `admin`, `member`, or `viewer` |
| `avatar_url` | TEXT | Avatar image URL |
| `is_active` | BOOLEAN | Whether user is active |
| `email_verified_at` | TIMESTAMPTZ | When email was verified |
| `last_login_at` | TIMESTAMPTZ | Last login timestamp |
| `created_at` | TIMESTAMPTZ | Creation timestamp |
| `updated_at` | TIMESTAMPTZ | Last update timestamp |
| `deleted_at` | TIMESTAMPTZ | Soft deletion timestamp |

---

## Table: projects

Organizes work within an organization. Documents and knowledge bases belong to projects.

```sql
CREATE TABLE docreader.projects (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id   UUID NOT NULL REFERENCES docreader.organizations(id),
    name              VARCHAR(255) NOT NULL,
    description       TEXT,
    created_by        UUID REFERENCES docreader.users(id),
    is_active         BOOLEAN DEFAULT true,
    created_at        TIMESTAMPTZ DEFAULT NOW(),
    updated_at        TIMESTAMPTZ DEFAULT NOW(),
    deleted_at        TIMESTAMPTZ
);
```

---

## Table: knowledge_bases

Defines a collection of documents for RAG. Each KB has its own Qdrant collection.

```sql
CREATE TABLE docreader.knowledge_bases (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id   UUID NOT NULL REFERENCES docreader.organizations(id),
    project_id        UUID NOT NULL REFERENCES docreader.projects(id),
    name              VARCHAR(255) NOT NULL,
    description       TEXT,
    config            JSONB DEFAULT '{}',
    embedding_model   VARCHAR(100) DEFAULT 'all-MiniLM-L6-v2',
    chunk_size        INTEGER DEFAULT 500,
    chunk_overlap     INTEGER DEFAULT 100,
    status            VARCHAR(20) DEFAULT 'active'
                      CHECK (status IN ('active', 'indexing', 'error')),
    document_count    INTEGER DEFAULT 0,
    vector_count      INTEGER DEFAULT 0,
    created_by        UUID REFERENCES docreader.users(id),
    created_at        TIMESTAMPTZ DEFAULT NOW(),
    updated_at        TIMESTAMPTZ DEFAULT NOW(),
    deleted_at        TIMESTAMPTZ
);
```

| Column | Type | Description |
|--------|------|-------------|
| `embedding_model` | VARCHAR(100) | Model used for embeddings |
| `chunk_size` | INTEGER | Text chunk size in tokens (default: 500) |
| `chunk_overlap` | INTEGER | Chunk overlap in tokens (default: 100) |
| `status` | VARCHAR(20) | `active`, `indexing`, or `error` |
| `document_count` | INTEGER | Number of assigned documents |
| `vector_count` | INTEGER | Number of vectors in Qdrant |

---

## Table: documents

Stores uploaded document metadata. The actual file is in MinIO.

```sql
CREATE TABLE docreader.documents (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id     UUID NOT NULL REFERENCES docreader.organizations(id),
    project_id          UUID NOT NULL REFERENCES docreader.projects(id),
    knowledge_base_id   UUID REFERENCES docreader.knowledge_bases(id),
    filename            VARCHAR(500) NOT NULL,
    original_filename   VARCHAR(500) NOT NULL,
    file_path           TEXT NOT NULL,
    file_size           BIGINT NOT NULL,
    file_type           VARCHAR(50) NOT NULL,
    mime_type           VARCHAR(100),
    page_count          INTEGER DEFAULT 0,
    chunk_count         INTEGER DEFAULT 0,
    storage_driver      VARCHAR(20) DEFAULT 's3',
    checksum            VARCHAR(64),
    status              VARCHAR(20) DEFAULT 'pending'
                        CHECK (status IN ('pending', 'processing', 'indexed', 'failed')),
    processing_error    TEXT,
    metadata            JSONB DEFAULT '{}',
    uploaded_by         UUID REFERENCES docreader.users(id),
    created_at          TIMESTAMPTZ DEFAULT NOW(),
    updated_at          TIMESTAMPTZ DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ
);
```

| Column | Type | Description |
|--------|------|-------------|
| `filename` | VARCHAR(500) | Stored filename (UUID-based) |
| `original_filename` | VARCHAR(500) | Original uploaded filename |
| `file_path` | TEXT | MinIO path (`org/project/uuid.ext`) |
| `file_size` | BIGINT | File size in bytes |
| `file_type` | VARCHAR(50) | File extension without dot |
| `mime_type` | VARCHAR(100) | MIME content type |
| `storage_driver` | VARCHAR(20) | Storage backend (`s3`) |
| `checksum` | VARCHAR(64) | SHA-256 checksum |
| `status` | VARCHAR(20) | `pending`, `processing`, `indexed`, `failed` |
| `processing_error` | TEXT | Error message if failed |
| `chunk_count` | INTEGER | Number of chunks (added in migration 002) |

---

## Table: document_versions

Tracks document version history. Created when documents are updated/re-uploaded.

```sql
CREATE TABLE docreader.document_versions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id     UUID NOT NULL REFERENCES docreader.documents(id),
    version_number  INTEGER NOT NULL,
    file_path       TEXT NOT NULL,
    file_size       BIGINT NOT NULL,
    checksum        VARCHAR(64),
    change_notes    TEXT,
    created_by      UUID REFERENCES docreader.users(id),
    created_at      TIMESTAMPTZ DEFAULT NOW()
);
```

---

## Table: document_processing_jobs

Tracks the state of async document processing jobs.

```sql
CREATE TABLE docreader.document_processing_jobs (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id       UUID NOT NULL REFERENCES docreader.documents(id),
    organization_id   UUID NOT NULL REFERENCES docreader.organizations(id),
    job_type          VARCHAR(50) NOT NULL DEFAULT 'process',
    status            VARCHAR(20) DEFAULT 'queued'
                      CHECK (status IN ('queued', 'processing', 'completed', 'failed')),
    progress          INTEGER DEFAULT 0,
    error_message     TEXT,
    retry_count       INTEGER DEFAULT 0,
    max_retries       INTEGER DEFAULT 3,
    started_at        TIMESTAMPTZ,
    completed_at      TIMESTAMPTZ,
    created_at        TIMESTAMPTZ DEFAULT NOW(),
    updated_at        TIMESTAMPTZ DEFAULT NOW()
);
```

---

## Table: conversations

Stores chat conversations initiated by users.

```sql
CREATE TABLE docreader.conversations (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id   UUID NOT NULL REFERENCES docreader.organizations(id),
    project_id        UUID REFERENCES docreader.projects(id),
    knowledge_base_id UUID REFERENCES docreader.knowledge_bases(id),
    user_id           UUID NOT NULL REFERENCES docreader.users(id),
    title             VARCHAR(500) DEFAULT 'New Chat',
    message_count     INTEGER DEFAULT 0,
    is_active         BOOLEAN DEFAULT true,
    created_at        TIMESTAMPTZ DEFAULT NOW(),
    updated_at        TIMESTAMPTZ DEFAULT NOW(),
    deleted_at        TIMESTAMPTZ
);
```

---

## Table: messages

Individual messages within a conversation (both user and assistant).

```sql
CREATE TABLE docreader.messages (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    conversation_id     UUID NOT NULL REFERENCES docreader.conversations(id),
    role                VARCHAR(20) NOT NULL
                        CHECK (role IN ('user', 'assistant', 'system')),
    content             TEXT NOT NULL,
    metadata            JSONB DEFAULT '{}',
    tokens_used         INTEGER DEFAULT 0,
    citations           JSONB,           -- Array of citation objects
    suggested_questions JSONB,           -- Array of follow-up question strings
    created_at          TIMESTAMPTZ DEFAULT NOW()
);
```

| Column | Type | Description |
|--------|------|-------------|
| `role` | VARCHAR(20) | `user`, `assistant`, or `system` |
| `content` | TEXT | Message text content |
| `metadata` | JSONB | Flexible metadata |
| `tokens_used` | INTEGER | Token count for the message |
| `citations` | JSONB | Array of citation objects with document_id, source, page, excerpt, score |
| `suggested_questions` | JSONB | Array of follow-up question strings |

---

## Table: api_keys

API keys for programmatic access.

```sql
CREATE TABLE docreader.api_keys (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id   UUID NOT NULL REFERENCES docreader.organizations(id),
    user_id           UUID NOT NULL REFERENCES docreader.users(id),
    name              VARCHAR(255) NOT NULL,
    key_hash          VARCHAR(255) NOT NULL,
    key_prefix        VARCHAR(10) NOT NULL,
    permissions       JSONB DEFAULT '["read"]',
    last_used_at      TIMESTAMPTZ,
    expires_at        TIMESTAMPTZ,
    is_active         BOOLEAN DEFAULT true,
    created_at        TIMESTAMPTZ DEFAULT NOW(),
    updated_at        TIMESTAMPTZ DEFAULT NOW()
);
```

---

## Table: audit_logs

Records all important actions for security and compliance.

```sql
CREATE TABLE docreader.audit_logs (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id   UUID NOT NULL REFERENCES docreader.organizations(id),
    user_id           UUID REFERENCES docreader.users(id),
    action            VARCHAR(100) NOT NULL,
    resource_type     VARCHAR(50) NOT NULL,
    resource_id       VARCHAR(100),
    details           JSONB DEFAULT '{}',
    ip_address        VARCHAR(45),
    user_agent        TEXT,
    created_at        TIMESTAMPTZ DEFAULT NOW()
);
```

---

## Indexes

```sql
-- organizations
CREATE INDEX idx_organizations_slug ON docreader.organizations(slug);

-- users
CREATE INDEX idx_users_organization_id ON docreader.users(organization_id);
CREATE INDEX idx_users_email ON docreader.users(email);

-- projects
CREATE INDEX idx_projects_organization_id ON docreader.projects(organization_id);

-- knowledge_bases
CREATE INDEX idx_knowledge_bases_organization_id ON docreader.knowledge_bases(organization_id);
CREATE INDEX idx_knowledge_bases_project_id ON docreader.knowledge_bases(project_id);

-- documents
CREATE INDEX idx_documents_organization_id ON docreader.documents(organization_id);
CREATE INDEX idx_documents_project_id ON docreader.documents(project_id);
CREATE INDEX idx_documents_knowledge_base_id ON docreader.documents(knowledge_base_id);
CREATE INDEX idx_documents_status ON docreader.documents(status);

-- conversations
CREATE INDEX idx_conversations_organization_id ON docreader.conversations(organization_id);
CREATE INDEX idx_conversations_user_id ON docreader.conversations(user_id);

-- messages
CREATE INDEX idx_messages_conversation_id ON docreader.messages(conversation_id);

-- audit_logs
CREATE INDEX idx_audit_logs_organization_id ON docreader.audit_logs(organization_id);
CREATE INDEX idx_audit_logs_created_at ON docreader.audit_logs(created_at);
```

---

## Qdrant Vector Schema

Not in PostgreSQL — each knowledge base gets its own Qdrant collection.

**Collection name**: `kb_{knowledge_base_id}`

**Vector configuration**:
- Size: 384 (matching `all-MiniLM-L6-v2`)
- Distance: COSINE

**Payload fields** (stored with each vector):

| Field | Type | Description |
|-------|------|-------------|
| `org_id` | Keyword | Organization UUID |
| `project_id` | Keyword | Project UUID |
| `doc_id` | Keyword | Document UUID |
| `chunk_id` | Keyword | Chunk UUID |
| `source_file` | Keyword | Original filename |
| `page_number` | Integer | Source page number |
| `text` | Text | Chunk text content |
| `metadata` | JSON | Additional metadata (headings, etc.) |

**Payload indexes**: `org_id`, `project_id`, `doc_id` (Keyword index for filtering)

---

## Data Migration Flow

```
Migration 001 (184 lines)
  ├── Create schema: docreader
  ├── Enable extension: pgcrypto (for gen_random_uuid)
  ├── Create all 10 tables
  ├── Add CHECK constraints
  ├── Add FOREIGN KEY constraints
  └── Create 13 indexes

Migration 002 (1 line)
  └── ALTER TABLE documents ADD COLUMN chunk_count INTEGER DEFAULT 0
```

Migrations are executed automatically on backend startup via `database.RunMigrations()`.
