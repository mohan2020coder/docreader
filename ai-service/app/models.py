from pydantic import BaseModel, Field
from typing import Optional, Any
from datetime import datetime


class DocumentChunk(BaseModel):
    id: str
    text: str
    metadata: dict[str, Any] = Field(default_factory=dict)


class SearchQuery(BaseModel):
    query: str
    knowledge_base_id: str
    top_k: Optional[int] = None
    filters: Optional[dict[str, Any]] = None


class SearchResult(BaseModel):
    chunks: list[DocumentChunk]
    scores: list[float]


class ChatRequest(BaseModel):
    message: str
    conversation_id: Optional[str] = None
    knowledge_base_id: str
    stream: bool = False


class ChatResponse(BaseModel):
    answer: str
    citations: list[dict[str, Any]] = Field(default_factory=list)
    suggested_questions: list[str] = Field(default_factory=list)


class ProcessingJob(BaseModel):
    job_id: str
    document_id: str
    knowledge_base_id: str
    file_path: str
    org_id: str
    project_id: str
    user_id: str
    status: str = "pending"
    created_at: datetime = Field(default_factory=datetime.utcnow)
    updated_at: datetime = Field(default_factory=datetime.utcnow)
    error: Optional[str] = None


class JobStatus(BaseModel):
    job_id: str
    status: str
    progress: float = 0.0
    error: Optional[str] = None
    created_at: datetime
    updated_at: datetime
