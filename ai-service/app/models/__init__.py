import uuid
from datetime import datetime
from typing import Optional, Any
from pydantic import BaseModel, Field


class ProcessingJob(BaseModel):
    job_id: str = Field(default_factory=lambda: str(uuid.uuid4()))
    document_id: str
    knowledge_base_id: str
    file_path: str
    org_id: str
    project_id: str
    user_id: str
    status: str = "queued"


class JobStatus(BaseModel):
    job_id: str
    status: str
    progress: float = 0.0
    error: Optional[str] = None
    created_at: datetime
    updated_at: datetime


class DocumentChunk(BaseModel):
    id: str
    text: str
    metadata: dict[str, Any] = Field(default_factory=dict)


class ChatRequest(BaseModel):
    message: str
    knowledge_base_id: str
    conversation_id: Optional[str] = None


class ChatResponse(BaseModel):
    answer: str
    citations: list[dict[str, Any]] = Field(default_factory=list)
    suggested_questions: list[str] = Field(default_factory=list)


class SearchQuery(BaseModel):
    query: str
    knowledge_base_id: str
    top_k: Optional[int] = None
    filters: Optional[dict[str, Any]] = None


class SearchResult(BaseModel):
    chunks: list[DocumentChunk]
    scores: list[float]
