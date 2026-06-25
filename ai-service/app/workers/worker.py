import asyncio
import json
import logging
import os
from typing import Optional
from tenacity import retry, stop_after_attempt, wait_exponential, retry_if_exception_type
from sqlalchemy import text
from app.config import settings
from app.database import engine
from app.redis_client import redis_client
from app.qdrant_client import qdrant
from app.workers.document_processor import document_processor

logger = logging.getLogger(__name__)

PROCESSING_QUEUE = "docreader:jobs:document_processing"
REBUILD_QUEUE = "docreader:jobs:kb_rebuild"
MAX_RETRIES = 3


class ProcessingWorker:
    _running: bool = False
    _task: Optional[asyncio.Task] = None

    async def start(self) -> None:
        if self._running:
            return
        self._running = True
        self._task = asyncio.create_task(self._run_loop())
        logger.info("Processing worker started")

    async def stop(self) -> None:
        self._running = False
        if self._task:
            self._task.cancel()
            try:
                await self._task
            except asyncio.CancelledError:
                pass
        logger.info("Processing worker stopped")

    async def _run_loop(self) -> None:
        while self._running:
            try:
                job_data = await redis_client.dequeue_job(PROCESSING_QUEUE, timeout=3)
                if job_data is None:
                    job_data = await redis_client.dequeue_job(REBUILD_QUEUE, timeout=3)
                if job_data is None:
                    await asyncio.sleep(0.1)
                    continue

                job_type = job_data.get("type", "process")
                if job_type == "rebuild_embeddings":
                    await self._process_rebuild_job(job_data)
                else:
                    await self._process_job_with_retry(job_data)

            except asyncio.CancelledError:
                break
            except Exception as e:
                logger.error(f"Worker loop error: {e}")
                await asyncio.sleep(1)

    async def _process_rebuild_job(self, job_data: dict) -> None:
        kb_id = job_data.get("knowledge_base_id", "")
        org_id = job_data.get("organization_id", "")
        job_id = job_data.get("id", "unknown")

        logger.info(f"Starting KB rebuild for {kb_id}")

        try:
            await redis_client.set_job_status(job_id, "processing", progress=0.1)

            documents = []
            with engine.begin() as conn:
                rows = conn.execute(
                    text("""
                        SELECT id, file_path, project_id
                        FROM docreader.documents
                        WHERE knowledge_base_id = :kb_id AND deleted_at IS NULL
                    """),
                    {"kb_id": kb_id},
                ).fetchall()
                documents = [{"id": r[0], "file_path": r[1], "project_id": r[2]} for r in rows]

            logger.info(f"Rebuild for KB {kb_id}: found {len(documents)} documents")

            if qdrant.collection_exists(kb_id):
                qdrant.delete_collection(kb_id)

            with engine.begin() as conn:
                conn.execute(
                    text("""
                        UPDATE docreader.knowledge_bases
                        SET vector_count = 0, updated_at = NOW()
                        WHERE id = :kb_id
                    """),
                    {"kb_id": kb_id},
                )

            total = len(documents)
            for idx, doc in enumerate(documents):
                logger.info(f"Rebuild {kb_id}: processing document {idx+1}/{total} ({doc['id']})")
                try:
                    await document_processor.process_document(
                        document_id=doc["id"],
                        knowledge_base_id=kb_id,
                        file_path=doc["file_path"],
                        org_id=org_id,
                        project_id=doc["project_id"],
                        user_id="",
                    )
                except Exception as e:
                    logger.error(f"Rebuild: failed to process document {doc['id']}: {e}")
                    with engine.begin() as conn:
                        conn.execute(
                            text("""
                                UPDATE docreader.documents
                                SET status = 'failed', processing_error = :error, updated_at = NOW()
                                WHERE id = :doc_id
                            """),
                            {"error": str(e), "doc_id": doc["id"]},
                        )

                progress = (idx + 1) / total if total > 0 else 1.0
                await redis_client.set_job_status(job_id, "processing", progress=progress)

            with engine.begin() as conn:
                conn.execute(
                    text("""
                        UPDATE docreader.knowledge_bases
                        SET status = 'active', updated_at = NOW()
                        WHERE id = :kb_id
                    """),
                    {"kb_id": kb_id},
                )

            await redis_client.set_job_status(job_id, "completed", progress=1.0)
            await redis_client.ack_job(REBUILD_QUEUE, job_id)
            logger.info(f"KB rebuild completed for {kb_id}: {total} documents processed")

        except Exception as e:
            logger.error(f"KB rebuild failed for {kb_id}: {e}")
            with engine.begin() as conn:
                conn.execute(
                    text("""
                        UPDATE docreader.knowledge_bases
                        SET status = 'error', updated_at = NOW()
                        WHERE id = :kb_id
                    """),
                    {"kb_id": kb_id},
                )
            await redis_client.set_job_status(job_id, "failed", error=str(e))
            raise

    @retry(
        stop=stop_after_attempt(MAX_RETRIES),
        wait=wait_exponential(multiplier=1, min=2, max=10),
        retry=retry_if_exception_type(Exception),
    )
    async def _process_job_with_retry(self, job_data: dict) -> None:
        job_id = job_data.get("job_id", "unknown")
        try:
            await redis_client.set_job_status(job_id, "processing", progress=0.1)

            result = await document_processor.process_document(
                document_id=job_data["document_id"],
                knowledge_base_id=job_data["knowledge_base_id"],
                file_path=job_data.get("file_url", job_data.get("file_path", "")),
                org_id=job_data.get("organization_id", job_data.get("org_id", "")),
                project_id=job_data.get("project_id", ""),
                user_id=job_data.get("user_id", ""),
            )

            await redis_client.set_job_status(
                job_id,
                "completed",
                progress=1.0,
            )
            await redis_client.ack_job(PROCESSING_QUEUE, job_id)
            logger.info(f"Job {job_id} completed successfully: {result}")

        except Exception as e:
            logger.error(f"Job {job_id} failed: {e}")
            await redis_client.set_job_status(
                job_id,
                "failed",
                error=str(e),
            )
            raise


worker = ProcessingWorker()
