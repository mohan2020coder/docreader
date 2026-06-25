import logging
import uuid
from datetime import datetime
from fastapi import APIRouter, HTTPException, BackgroundTasks
from app.models import ProcessingJob, JobStatus
from app.redis_client import redis_client
from app.qdrant_client import qdrant
from app.minio_client import minio_client
from app.workers.document_processor import document_processor

logger = logging.getLogger(__name__)
router = APIRouter(prefix="/api/v1", tags=["Processing"])


@router.post("/process")
async def process_document(
    document_id: str,
    knowledge_base_id: str,
    file_path: str,
    org_id: str,
    project_id: str,
    user_id: str,
    background_tasks: BackgroundTasks,
):
    try:
        job_id = str(uuid.uuid4())
        job = ProcessingJob(
            job_id=job_id,
            document_id=document_id,
            knowledge_base_id=knowledge_base_id,
            file_path=file_path,
            org_id=org_id,
            project_id=project_id,
            user_id=user_id,
            status="queued",
        )

        await redis_client.set_job_status(job_id, "queued", progress=0.0)

        await redis_client.enqueue_job("document:processing", job.model_dump())

        logger.info(f"Queued processing job {job_id} for document {document_id}")
        return {
            "job_id": job_id,
            "status": "queued",
            "document_id": document_id,
        }

    except Exception as e:
        logger.error(f"Failed to queue processing job: {e}")
        raise HTTPException(status_code=500, detail=str(e))


@router.post("/reprocess")
async def reprocess_document(
    document_id: str,
    knowledge_base_id: str,
    file_path: str,
    org_id: str,
    project_id: str,
    user_id: str,
    background_tasks: BackgroundTasks,
):
    try:
        qdrant.delete_vectors(knowledge_base_id, document_id)
        logger.info(f"Deleted existing vectors for document {document_id}")

        job_id = str(uuid.uuid4())
        job = ProcessingJob(
            job_id=job_id,
            document_id=document_id,
            knowledge_base_id=knowledge_base_id,
            file_path=file_path,
            org_id=org_id,
            project_id=project_id,
            user_id=user_id,
            status="queued",
        )

        await redis_client.set_job_status(job_id, "queued", progress=0.0)
        await redis_client.enqueue_job("document:processing", job.model_dump())

        logger.info(f"Queued reprocess job {job_id} for document {document_id}")
        return {
            "job_id": job_id,
            "status": "queued",
            "document_id": document_id,
        }

    except Exception as e:
        logger.error(f"Failed to queue reprocess job: {e}")
        raise HTTPException(status_code=500, detail=str(e))


@router.get("/status/{job_id}", response_model=JobStatus)
async def get_job_status(job_id: str):
    try:
        data = await redis_client.get_job_status(job_id)
        if data is None:
            raise HTTPException(status_code=404, detail="Job not found")

        return JobStatus(
            job_id=job_id,
            status=data.get("status", "unknown"),
            progress=float(data.get("progress", 0)),
            error=data.get("error"),
            created_at=datetime.utcnow(),
            updated_at=datetime.utcnow(),
        )

    except HTTPException:
        raise
    except Exception as e:
        logger.error(f"Failed to get job status: {e}")
        raise HTTPException(status_code=500, detail=str(e))
